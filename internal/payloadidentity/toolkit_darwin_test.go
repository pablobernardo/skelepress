//go:build arm64 && !ios

package payloadidentity

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/pablobernardo/skelepress/internal/renderplan"
)

var pdfToolkitFixture = []member{
	{"templates/default.tex", tar.TypeReg, "\x00template\xff"},
	{"filters/inline-code-breaks.lua", tar.TypeReg, "inline\r\n"},
	{"filters/heading-page-break.lua", tar.TypeReg, ""},
}

func toolkitArchive(t *testing.T, extra ...member) []byte {
	t.Helper()
	return compressed(t, plain(t, append(append([]member{version}, pdfToolkitFixture...), extra...)...))
}

func toolkitTestRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	var volume unix.Statfs_t
	if err := unix.Statfs(root, &volume); err != nil {
		t.Fatal(err)
	}
	if volume.Flags&unix.MNT_LOCAL == 0 || volume.Fstypename != [16]byte{'a', 'p', 'f', 's'} {
		t.Fatal("requires a temporary directory on local APFS")
	}
	for _, dir := range []string{"templates", "filters"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func requireToolkitReject(t *testing.T, parent string, archive []byte, digest [32]byte, want error) {
	t.Helper()
	view, release, err := QualifyToolkitResources(parent, archive, digest)
	root, rootErr := view.Root()
	if !errors.Is(err, want) || release != nil || root != "" || !errors.Is(rootErr, errToolkitExpired) {
		t.Fatalf("rejection: root=%q, release=%t, errors=%v, %v; want %v", root, release != nil, err, rootErr, want)
	}
}

func toolkitDirs(t *testing.T, root string) []os.FileInfo {
	t.Helper()
	var dirs []os.FileInfo
	for _, rel := range []string{".", "templates", "filters"} {
		st, err := os.Lstat(filepath.Join(root, rel))
		if err != nil || st.Mode() != fs.ModeDir|0700 {
			t.Fatalf("directory %s: %v, %v", rel, st, err)
		}
		dirs = append(dirs, st)
	}
	return dirs
}

func requireEmptyToolkit(t *testing.T, root string, before []os.FileInfo, unchanged bool) {
	t.Helper()
	for i, st := range toolkitDirs(t, root) {
		if !os.SameFile(before[i], st) || unchanged && !before[i].ModTime().Equal(st.ModTime()) {
			t.Errorf("borrowed directory %s was replaced or unexpectedly modified", st.Name())
		}
	}
	for _, rel := range []string{".", "templates", "filters"} {
		entries, err := os.ReadDir(filepath.Join(root, rel))
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		var want []string
		if rel == "." {
			want = []string{"filters", "templates"}
		}
		if err != nil || !slices.Equal(names, want) {
			t.Errorf("borrowed directory %s: %v, %v; want %v", rel, names, err, want)
		}
	}
}

func TestToolkitValidationBeforeWrites(t *testing.T) {
	parent := toolkitTestRoot(t)
	good := toolkitArchive(t)
	wrong := sha256.Sum256(good)
	wrong[0] ^= 1
	lateGzip := append(append([]byte(nil), good...), 0)
	type rejection struct {
		name    string
		archive []byte
		digest  [32]byte
		want    error
	}
	cases := []rejection{
		{"wrong digest", good, wrong, mismatch},
		{"zero digest", good, [32]byte{}, mismatch},
		{"late gzip data", lateGzip, sha256.Sum256(lateGzip), invalid},
	}
	for _, tc := range []struct {
		name  string
		extra member
		want  error
	}{
		{"duplicate resource", pdfToolkitFixture[1], invalid},
		{"late invalid path", member{"other/../file", tar.TypeReg, ""}, invalid},
		{"late size limit", member{"unused", tar.TypeReg, strings.Repeat("x", maxEntryBytes+1)}, limit},
	} {
		data := toolkitArchive(t, tc.extra)
		cases = append(cases, rejection{tc.name, data, sha256.Sum256(data), tc.want})
	}
	for i, m := range pdfToolkitFixture {
		entries := append(append([]member{version}, pdfToolkitFixture[:i]...), pdfToolkitFixture[i+1:]...)
		dir, leaf := filepath.Split(m.name)
		for _, replacement := range []member{{}, {m.name + "/", tar.TypeDir, ""}, {dir + strings.ToUpper(leaf), tar.TypeReg, "alias"}} {
			with := entries
			if replacement.name != "" {
				with = append(with, replacement)
			}
			data := compressed(t, plain(t, with...))
			digest := sha256.Sum256(data)
			if _, err := Inspect(data, digest); err != nil {
				t.Fatalf("Inspect must not require the minimal PDF operands: %v", err)
			}
			cases = append(cases, rejection{"invalid or missing " + m.name + " (" + replacement.name + ")", data, digest, invalid})
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := toolkitDirs(t, parent)
			requireToolkitReject(t, parent, tc.archive, tc.digest, tc.want)
			requireEmptyToolkit(t, parent, before, true)
		})
	}
}

func TestToolkitBorrowedAdmission(t *testing.T) {
	archive := toolkitArchive(t)
	for _, name := range []string{
		"root mode", "directory mode", "special mode", "root symlink", "ancestor symlink",
		"relative root", "unclean root", "missing directory", "wrong spelling",
		"directory symlink", "root ACL", "descendant ACL", "root collision", "file collision", "file symlink",
	} {
		t.Run(name, func(t *testing.T) {
			parent := toolkitTestRoot(t)
			templates := filepath.Join(parent, "templates")
			request := parent
			var path string
			var prepareErr error
			switch name {
			case "root mode":
				prepareErr = os.Chmod(parent, 0755)
			case "directory mode":
				prepareErr = os.Chmod(templates, 0755)
			case "special mode":
				prepareErr = os.Chmod(templates, fs.ModeSticky|0700)
			case "root symlink", "ancestor symlink":
				target := parent
				if name == "ancestor symlink" {
					target = filepath.Dir(parent)
				}
				base, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				request = filepath.Join(base, "alias")
				prepareErr = os.Symlink(target, request)
				if name == "ancestor symlink" {
					request = filepath.Join(request, filepath.Base(parent))
				}
			case "relative root":
				t.Chdir(filepath.Dir(parent))
				request = filepath.Base(parent)
			case "unclean root":
				request += "/."
			case "missing directory", "wrong spelling", "directory symlink":
				moved := parent + "-moved"
				if err := os.Rename(templates, moved); err != nil {
					t.Fatal(err)
				}
				if name == "wrong spelling" {
					prepareErr = os.Rename(moved, filepath.Join(parent, "Templates"))
				}
				if name == "directory symlink" {
					path = templates
					prepareErr = os.Symlink(moved, path)
				}
			case "root ACL", "descendant ACL":
				if testing.Short() {
					t.Skip("requires native chmod for the ACL fixture")
				}
				dir := parent
				if name == "descendant ACL" {
					dir = templates
				}
				cmd := exec.Command("/bin/chmod", "+a", "everyone allow list,search,directory_inherit", dir)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("fixture ACL: %v: %s", err, out)
				}
			case "root collision", "file collision", "file symlink":
				path = filepath.Join(parent, "filters", "heading-page-break.lua")
				if name == "root collision" {
					path = filepath.Join(parent, "unexpected")
				}
				prepareErr = os.WriteFile(path, []byte("existing"), 0600)
				if name == "file symlink" {
					path = filepath.Join(templates, "default.tex")
					if prepareErr == nil {
						prepareErr = os.Symlink("../filters/heading-page-break.lua", path)
					}
				}
			}
			if prepareErr != nil {
				t.Fatal(prepareErr)
			}
			// Assert no directory or entry (including collisions) was changed.
			snapshot := func() map[string]fs.FileInfo {
				entries := make(map[string]fs.FileInfo)
				err := filepath.WalkDir(parent, func(p string, entry fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					info, err := entry.Info()
					entries[p] = info
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
				return entries
			}
			before := snapshot()
			requireToolkitReject(t, request, archive, sha256.Sum256(archive), errToolkitChanged)
			after := snapshot()
			if len(before) != len(after) {
				t.Errorf("workspace shape changed: %d entries, want %d", len(after), len(before))
			}
			for p, st := range before {
				if got := after[p]; got == nil || !os.SameFile(st, got) || got.Mode() != st.Mode() || !got.ModTime().Equal(st.ModTime()) {
					t.Errorf("workspace entry changed at %s: %v (was %v)", p, got, st)
				}
			}
			if name == "file collision" || name == "root collision" {
				if data, err := os.ReadFile(path); err != nil || string(data) != "existing" {
					t.Fatalf("collision was not preserved: %q, %v", data, err)
				}
			}
		})
	}
}

func TestToolkitPrivateNodeRejectsForeignOwner(t *testing.T) {
	fd, err := unix.Open(toolkitTestRoot(t), toolkitDirOpen, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)

	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		t.Fatal(err)
	}
	const mode = unix.S_IFDIR | 0700
	if !privateToolkitNode(fd, st, mode) {
		t.Fatal("owned private directory was not admitted")
	}
	st.Uid ^= 1 // Only change the reported UID, not the directory or its ACL.
	if privateToolkitNode(fd, st, mode) {
		t.Fatal("private directory with a foreign UID was admitted")
	}
}

func TestToolkitVolumeAdmission(t *testing.T) {
	apfs := [16]byte{'a', 'p', 'f', 's'}
	for _, tc := range []struct {
		name   string
		fsType [16]byte
		flags  uint32
		want   bool
	}{
		{"local APFS enforcing ownership", apfs, unix.MNT_LOCAL, true},
		{"non-local APFS", apfs, 0, false},
		{"local non-APFS", [16]byte{'h', 'f', 's'}, unix.MNT_LOCAL, false},
		{"local APFS ignoring ownership", apfs, unix.MNT_LOCAL | unix.MNT_IGNORE_OWNERSHIP, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := unix.Statfs_t{Fstypename: tc.fsType, Flags: tc.flags}
			if got := isToolkitVolume(st); got != tc.want {
				t.Fatalf("volume admitted = %t, want %t", got, tc.want)
			}
		})
	}
}

func qualifyTestToolkit(t *testing.T, parent string, archive []byte) (ToolkitResources, func() error, string) {
	t.Helper()
	view, release, err := QualifyToolkitResources(parent, archive, sha256.Sum256(archive))
	if err != nil || release == nil {
		t.Fatalf("qualify: release=%t, error=%v", release != nil, err)
	}
	t.Cleanup(func() { _ = release() })
	root, err := view.Root()
	if err != nil || !filepath.IsAbs(root) {
		t.Fatalf("qualified root: %q, %v", root, err)
	}
	return view, release, root
}

func TestToolkitMinimalPDFConsumer(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a controlled direct child, not a render engine")
	}
	fixture, err := filepath.Abs("../../tests/conformance/cases/minimal.yaml")
	if err != nil {
		t.Fatal(err)
	}
	parent := toolkitTestRoot(t)
	before := toolkitDirs(t, parent)
	archive := toolkitArchive(t, member{"templates/", tar.TypeDir, ""}, member{helper, tar.TypeReg, "not needed"}, member{"unused/", tar.TypeDir, ""})
	view, release, root := qualifyTestToolkit(t, parent, archive)
	t.Chdir(t.TempDir())
	if root != parent {
		t.Fatalf("descriptor-derived root: %q, want %q", root, parent)
	}

	plan := func(resources ToolkitResources) renderplan.PDFInputs {
		toolkit, err := resources.Root()
		if err != nil {
			t.Fatal(err)
		}
		plan, err := renderplan.LoadPDF(fixture, toolkit, time.Time{})
		if err != nil || len(plan.Chapters) == 0 {
			t.Fatalf("minimal plan: %+v, %v", plan, err)
		}
		return plan
	}(view)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := exec.CommandContext(ctx, "/usr/bin/true").Run(); err != nil {
		t.Fatal(err)
	}
	cancel()
	copyOfView := view
	if still, err := copyOfView.Root(); err != nil || still != root {
		t.Fatalf("resource unavailable after planning, direct-child exit and cancellation: %q, %v", still, err)
	}
	wantOperands := []string{
		"--template=" + filepath.Join(root, pdfToolkitFixture[0].name),
		"--lua-filter=" + filepath.Join(root, pdfToolkitFixture[1].name),
		"--lua-filter=" + filepath.Join(root, pdfToolkitFixture[2].name),
	}
	var operands []string
	for _, arg := range plan.Argv {
		if strings.HasPrefix(arg, "--template=") || strings.HasPrefix(arg, "--lua-filter=") {
			operands = append(operands, arg)
		}
	}
	if !slices.Equal(operands, wantOperands) {
		t.Fatalf("planner operands: %q; want %q", operands, wantOperands)
	}
	for i, arg := range operands {
		_, name, _ := strings.Cut(arg, "=")
		got, err := os.ReadFile(name)
		if err != nil || string(got) != pdfToolkitFixture[i].data {
			t.Fatalf("controlled consumer got %q, %v from %q", got, err, arg)
		}
	}
	wantTree := []string{".", "filters", "filters/heading-page-break.lua", "filters/inline-code-breaks.lua", "templates", "templates/default.tex"}
	var tree []string
	err = filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		tree = append(tree, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		wantMode := fs.FileMode(0600)
		if d.IsDir() {
			wantMode = fs.ModeDir | 0700
		}
		if info.Mode() != wantMode {
			t.Errorf("%s mode=%v, want %v", rel, info.Mode(), wantMode)
		}
		return nil
	})
	if err != nil || !slices.Equal(tree, wantTree) {
		t.Fatalf("materialized tree: %q, %v; want %q", tree, err, wantTree)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	requireEmptyToolkit(t, parent, before, false)
	for _, resources := range []ToolkitResources{view, copyOfView, {}} {
		if got, err := resources.Root(); got != "" || !errors.Is(err, errToolkitExpired) {
			t.Fatalf("expired resource: %q, %v", got, err)
		}
	}
	if err := release(); err != nil {
		t.Fatalf("second release: %v", err)
	}
}

func TestToolkitReleasePreservesSubstitution(t *testing.T) {
	for _, rel := range []string{".", "filters", "templates/default.tex"} {
		t.Run(rel, func(t *testing.T) {
			parent := toolkitTestRoot(t)
			view, release, root := qualifyTestToolkit(t, parent, toolkitArchive(t))
			replace := filepath.Join(root, rel)
			moved := filepath.Join(filepath.Dir(parent), "moved")
			if err := os.Rename(replace, moved); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, replace); err != nil {
				t.Fatal(err)
			}
			releaseErr := release()
			if !errors.Is(releaseErr, errToolkitChanged) || release() != releaseErr {
				t.Fatalf("substitution must be reported consistently: %v", releaseErr)
			}
			if got, err := view.Root(); got != "" || !errors.Is(err, errToolkitExpired) {
				t.Fatalf("failed cleanup must still invalidate: %q, %v", got, err)
			}
			if got, err := os.Readlink(replace); err != nil || got != moved {
				t.Fatalf("substituted instance changed: %q, %v", got, err)
			}
			preserved := map[string]string{".": "filters/inline-code-breaks.lua", "filters": "inline-code-breaks.lua"}
			data, err := os.ReadFile(filepath.Join(moved, preserved[rel]))
			want := "inline\r\n"
			if rel == "templates/default.tex" {
				want = pdfToolkitFixture[0].data
			}
			if err != nil || string(data) != want {
				t.Fatalf("moved instance was not preserved: %q, %v", data, err)
			}
			if rel != "." {
				other := "filters/inline-code-breaks.lua"
				if rel == "filters" {
					other = "templates/default.tex"
				}
				if _, err := os.Lstat(filepath.Join(root, other)); !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("verified branch not cleaned: %v", err)
				}
			}
		})
	}
}

func TestToolkitShortWriteRollback(t *testing.T) {
	for _, tc := range []struct {
		name       string
		substitute bool
	}{{"verified partial", false}, {"substituted partial", true}} {
		t.Run(tc.name, func(t *testing.T) {
			parent := toolkitTestRoot(t)
			before := toolkitDirs(t, parent)
			contents := [len(pdfToolkitNames)][]byte{[]byte("template"), []byte("inline"), nil}
			entry := filepath.Join(parent, pdfToolkitFixture[1].name)
			moved := filepath.Join(filepath.Dir(parent), "moved")
			var opened []int
			root, release, err := materializeToolkitWithWrite(parent, contents, func(fd int, data []byte) (int, error) {
				opened = append(opened, fd)
				if len(opened) != 2 {
					return unix.Write(fd, data)
				}
				n, err := unix.Write(fd, data[:1])
				if err == nil && tc.substitute {
					if err := os.Rename(entry, moved); err != nil {
						return n, err
					}
					return n, os.WriteFile(entry, []byte("replacement"), 0600)
				}
				return n, err
			})
			if root != "" || release != nil || !errors.Is(err, io.ErrShortWrite) ||
				errors.Is(err, errToolkitChanged) != tc.substitute || len(opened) != 2 || opened[0] == opened[1] {
				t.Fatalf("short-write rollback: root=%q, release=%t, err=%v, descriptors=%v", root, release != nil, err, opened)
			}
			for _, fd := range opened {
				if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); !errors.Is(err, unix.EBADF) {
					t.Errorf("file descriptor %d not closed: %v", fd, err)
				}
			}
			if !tc.substitute {
				requireEmptyToolkit(t, parent, before, false)
				return
			}
			for name, want := range map[string]string{entry: "replacement", moved: "i"} {
				if got, err := os.ReadFile(name); err != nil || string(got) != want {
					t.Errorf("rollback changed %s: %q, %v", name, got, err)
				}
			}
			for _, i := range []int{0, 2} {
				if _, err := os.Lstat(filepath.Join(parent, pdfToolkitFixture[i].name)); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("unexpected workspace file %s: %v", pdfToolkitFixture[i].name, err)
				}
			}
		})
	}
}

func TestToolkitNativeFailure(t *testing.T) {
	const volInfoAndCapabilities = 0x80020000
	request := unix.Attrlist{Bitmapcount: 5, Volattr: volInfoAndCapabilities}
	if toolkitDescriptorPath(-1) != "" || toolkitAttributes(-1, &request, make([]uint32, 9)) {
		t.Fatal("native error accepted")
	}
	fd, err := unix.Open(toolkitTestRoot(t), toolkitDirOpen, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = unix.Close(fd) })
	if toolkitAttributes(fd, nil, make([]uint32, 9)) ||
		toolkitAttributes(fd, &request, nil) ||
		toolkitAttributes(fd, &request, make([]uint32, 10)) ||
		toolkitAttributes(fd, &request, make([]uint32, 1)) {
		t.Fatal("invalid or truncated attribute buffer accepted")
	}
}

func TestToolkitPartialWriteCleanup(t *testing.T) {
	if testing.Short() {
		t.Skip("requires Darwin sandbox-exec for a deterministic create failure")
	}
	const child = "SKELEPRESS_TEST_TOOLKIT_DENY_CREATE"
	if os.Getenv(child) == "1" {
		parent := toolkitTestRoot(t)
		before := toolkitDirs(t, parent)
		archive := toolkitArchive(t)
		requireToolkitReject(t, parent, archive, sha256.Sum256(archive), syscall.EPERM)
		requireEmptyToolkit(t, parent, before, false)
		if after := toolkitDirs(t, parent); before[1].ModTime().Equal(after[1].ModTime()) || before[2].ModTime().Equal(after[2].ModTime()) {
			t.Fatal("no evidence that earlier files were created before the failure")
		}
		t.Log("partial writes cleaned")
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/usr/bin/sandbox-exec", "-p",
		`(version 1)(allow default)(deny file-write-create (regex #"/filters/heading-page-break[.]lua$"))`,
		exe, "-test.run=^TestToolkitPartialWriteCleanup$", "-test.v")
	cmd.Env = append(cmd.Environ(), child+"=1")
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "partial writes cleaned") {
		t.Fatalf("write failure control: %v: %s", err, out)
	}
}
