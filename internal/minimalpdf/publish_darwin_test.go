//go:build arm64 && !ios

package minimalpdf

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

const (
	testPublishMD        = "report-recorded.md"
	testPublishPDF       = "report-recorded.pdf"
	testPublishFramedPDF = "%PDF-1.7\nnew\nstartxref\n9\n%%EOF\n"
)

func previousAlias(name string, link func(string, string) error) func(*testing.T, string, string) {
	return func(t *testing.T, _, output string) {
		file := filepath.Join(output, name)
		mustPublish(t, os.Remove(file))
		mustPublish(t, link(filepath.Join(output, "..", "unrelated"), file))
	}
}

func TestPublish(t *testing.T) {
	const newMD, newPDF = "# new\n", testPublishFramedPDF
	const oldMD, oldPDF = "# old\n", "%PDF-1.7\nold"

	for _, tc := range []struct {
		name      string
		previous  bool
		alter     func(*testing.T, string, string)
		wantError bool
		cause     error
	}{
		{name: "first publication"},
		{name: "exchange previous pair", previous: true},
		{name: "wrong Markdown", wantError: true, alter: func(t *testing.T, stage, _ string) {
			writePublishFile(t, stage, testPublishMD, oldMD)
		}},
		{name: "empty PDF", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			writePublishFile(t, stage, testPublishPDF, "")
		}},
		{name: "invalid PDF", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			writePublishFile(t, stage, testPublishPDF, "not PDF")
		}},
		{name: "truncated PDF", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			writePublishFile(t, stage, testPublishPDF, "%PDF-1.7\npartial")
		}},
		{name: "missing PDF", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			mustPublish(t, os.Remove(filepath.Join(stage, testPublishPDF)))
		}},
		{name: "extra staged file", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			writePublishFile(t, stage, "unrelated", "do not publish")
		}},
		{name: "unrelated output file", previous: true, wantError: true, alter: func(t *testing.T, _, output string) {
			writePublishFile(t, output, "unrelated", "do not move")
		}},
		{name: "incomplete previous pair", previous: true, wantError: true, alter: func(t *testing.T, _, output string) {
			mustPublish(t, os.Remove(filepath.Join(output, testPublishMD)))
		}},
		{name: "output symlink", wantError: true, alter: func(t *testing.T, stage, output string) {
			mustPublish(t, os.Symlink(filepath.Base(stage), output))
		}},
		{name: "staged PDF symlink", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			file := filepath.Join(stage, testPublishPDF)
			mustPublish(t, os.Remove(file))
			mustPublish(t, os.Symlink("../unrelated", file))
		}},
		{name: "previous Markdown symlink", previous: true, wantError: true, alter: previousAlias(testPublishMD, os.Symlink)},
		{name: "previous PDF symlink", previous: true, wantError: true, alter: previousAlias(testPublishPDF, os.Symlink)},
		{name: "previous Markdown hard link", previous: true, wantError: true, alter: previousAlias(testPublishMD, os.Link)},
		{name: "previous PDF hard link", previous: true, wantError: true, alter: previousAlias(testPublishPDF, os.Link)},
		{name: "nonprivate output", previous: true, wantError: true, alter: func(t *testing.T, _, output string) {
			mustPublish(t, os.Chmod(output, 0755))
		}},
		{name: "nonprivate stage", previous: true, wantError: true, alter: func(t *testing.T, stage, _ string) {
			mustPublish(t, os.Chmod(stage, 0755))
		}},
		{name: "ACL on otherwise private output", previous: true, wantError: true, alter: func(t *testing.T, _, output string) {
			data, err := exec.Command("/bin/chmod", "+a", "everyone allow list,add_file,delete_child", output).CombinedOutput()
			if err != nil {
				t.Fatalf("set fixture ACL: %v: %s", err, data)
			}
		}},
		{name: "kernel rejects exchange", previous: true, wantError: true, cause: unix.EPERM, alter: func(t *testing.T, _, output string) {
			mustPublish(t, unix.Chflags(output, unix.UF_IMMUTABLE))
			t.Cleanup(func() { mustPublish(t, unix.Chflags(output, 0)) })
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := physicalPublishTemp(t)
			stage := filepath.Join(root, "stage")
			output := filepath.Join(root, "output")
			mustPublish(t, os.Mkdir(stage, 0700))
			writePublishFile(t, stage, testPublishMD, newMD)
			writePublishFile(t, stage, testPublishPDF, newPDF)
			writePublishFile(t, root, "unrelated", "outside both directories")
			if tc.previous {
				mustPublish(t, os.Mkdir(output, 0700))
				writePublishFile(t, output, testPublishMD, oldMD)
				writePublishFile(t, output, testPublishPDF, oldPDF)
			}
			if tc.alter != nil {
				tc.alter(t, stage, output)
			}

			before := snapshotPublish(t, root)
			err := publish(stage, output, []byte(newMD))
			if (err != nil) != tc.wantError {
				t.Errorf("publish error = %v, want error %t", err, tc.wantError)
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Errorf("publish error = %v, want cause %v", err, tc.cause)
			}
			want := before
			if !tc.wantError {
				want = map[string]publishSnapshotEntry{
					".":                        before["."],
					"unrelated":                before["unrelated"],
					"output":                   before["stage"],
					"output/" + testPublishMD:  before["stage/"+testPublishMD],
					"output/" + testPublishPDF: before["stage/"+testPublishPDF],
				}
				if tc.previous {
					want["stage"] = before["output"]
					want["stage/"+testPublishMD] = before["output/"+testPublishMD]
					want["stage/"+testPublishPDF] = before["output/"+testPublishPDF]
				}
			}
			assertPublishSnapshot(t, root, want)
		})
	}
}

func TestPublishRejectsPathAmbiguity(t *testing.T) {
	root := physicalPublishTemp(t)
	stage := filepath.Join(root, "stage")
	mustPublish(t, os.Mkdir(stage, 0700))
	writePublishFile(t, stage, testPublishMD, "# new\n")
	writePublishFile(t, stage, testPublishPDF, testPublishFramedPDF)
	mustPublish(t, os.Symlink(".", filepath.Join(root, "alias")))
	before := snapshotPublish(t, root)

	for _, tc := range []struct{ name, stage, output string }{
		{"same path", stage, stage},
		{"relative output", stage, "output"},
		{"non-sibling", stage, filepath.Join(stage, "output")},
		{"noncanonical path", root + "/./stage", filepath.Join(root, "output")},
		{"symlinked parent", filepath.Join(root, "alias", "stage"), filepath.Join(root, "alias", "output")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := publish(tc.stage, tc.output, []byte("# new\n")); err == nil {
				t.Error("publish accepted ambiguous paths")
			}
			assertPublishSnapshot(t, root, before)
		})
	}

	const aliasError = "verify previous publication: publication directory must be private, caller-owned, physical, and on the parent volume"
	t.Run("case alias of stage", func(t *testing.T) {
		alias := filepath.Join(root, "STAGE")
		if _, err := os.Lstat(alias); os.IsNotExist(err) {
			t.Skip("case-sensitive volume")
		} else {
			mustPublish(t, err)
		}
		if err := publish(stage, alias, []byte("# new\n")); err == nil || err.Error() != aliasError {
			t.Errorf("publish error = %v; want %q", err, aliasError)
		}
		assertPublishSnapshot(t, root, before)
	})

	t.Run("nonphysical spelling of dedicated output", func(t *testing.T) {
		output := filepath.Join(root, "OUTPUT")
		mustPublish(t, os.Mkdir(output, 0700))
		writePublishFile(t, output, testPublishMD, "# old\n")
		writePublishFile(t, output, testPublishPDF, "%PDF-1.7\nold\nstartxref\n9\n%%EOF\n")
		alias := filepath.Join(root, "output")
		if _, err := os.Lstat(alias); os.IsNotExist(err) {
			t.Skip("case-sensitive volume")
		} else {
			mustPublish(t, err)
		}
		before := snapshotPublish(t, root)
		if err := publish(stage, alias, []byte("# new\n")); err == nil || err.Error() != aliasError {
			t.Errorf("publish error = %v; want %q", err, aliasError)
		}
		assertPublishSnapshot(t, root, before)
	})
}

func TestPublicationIdentityVerification(t *testing.T) {
	const md, pdf, marker = "# chapter\n", testPublishFramedPDF, ".skelepress"
	binding := sha256.Sum256([]byte("project"))
	project := fmt.Sprintf("%x", binding)
	v1 := fmt.Sprintf("{\"version\":1,\"files\":{\"report-20000101.md\":\"%x\",\"report-20000101.pdf\":\"%x\"}}\n", sha256.Sum256([]byte(md)), sha256.Sum256([]byte(pdf)))
	want := strings.Replace(v1, `"version":1`, `"version":2,"project":"`+project+`"`, 1)
	names := pairNames{"report-20000101.md", "report-20000101.pdf"}
	for _, tc := range []struct {
		name, leaf, body string
	}{
		{"exact", "", ""},
		{"PDF bytes", names.pdf, strings.Replace(pdf, "new", "old", 1)},
		{"Markdown bytes", names.markdown, "# Chapter\n"},
		{"digest", marker, strings.Replace(want, fmt.Sprintf("%x", sha256.Sum256([]byte(md))), strings.Repeat("0", 64), 1)},
		{"v1", marker, v1},
		{"missing", "", ""},
		{"malformed", marker, "{"},
		{"foreign project", marker, strings.Replace(want, project, strings.Repeat("b", 64), 1)},
		{"foreign metadata", marker, `{"author":"private",` + want[1:]},
		{"absolute name", marker, strings.Replace(want, names.markdown, "/private/"+names.markdown, 1)},
		{"noncanonical bytes", marker, " " + want},
		{"extra entry", "unexpected", "keep"},
		{"mode", "", ""}, {"symlink", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := physicalPublishTemp(t)
			stage := filepath.Join(root, "stage")
			mustPublish(t, os.Mkdir(stage, 0700))
			writePublishFile(t, stage, names.markdown, md)
			writePublishFile(t, stage, names.pdf, pdf)
			if tc.name == "symlink" {
				writePublishFile(t, root, "outside", want)
				mustPublish(t, os.Symlink("../outside", filepath.Join(stage, marker)))
			} else if tc.name != "missing" {
				writePublishFile(t, stage, marker, want)
			}
			if tc.leaf != "" {
				writePublishFile(t, stage, tc.leaf, tc.body)
			}
			switch tc.name {
			case "mode":
				mustPublish(t, os.Chmod(filepath.Join(stage, marker), 0640))
			}
			before := snapshotPublish(t, root)
			fd, err := unix.Open(stage, publishDirFlags, 0)
			mustPublish(t, err)
			dir := os.NewFile(uintptr(fd), stage)
			defer dir.Close()
			var id unix.Stat_t
			mustPublish(t, unix.Fstat(fd, &id))
			if err := verifyPublicationIdentity(context.Background(), dir, id.Dev, id.Uid, pairNames{}, binding, nil); (err == nil) != (tc.name == "exact") {
				t.Errorf("unexpected verification result: %v", err)
			}
			assertPublishSnapshot(t, root, before)
		})
	}
}

type publicationTestContext struct {
	context.Context
	check func()
}

func (ctx publicationTestContext) Err() error {
	ctx.check()
	return ctx.Context.Err()
}

func TestPublicationCommitVerification(t *testing.T) {
	for _, tc := range []string{"marker changed before verification", "canceled during hashing"} {
		t.Run(tc, func(t *testing.T) {
			root := physicalPublishTemp(t)
			stage, output := filepath.Join(root, "stage"), filepath.Join(root, "output")
			mustPublish(t, os.Mkdir(stage, 0700))
			md := strings.Repeat("chapter\n", 32768)
			writePublishFile(t, stage, testPublishMD, md)
			writePublishFile(t, stage, testPublishPDF, testPublishFramedPDF)
			before := snapshotPublish(t, root)
			base, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls, corrupted := 0, false
			marker := filepath.Join(stage, publicationMarker)
			ctx := publicationTestContext{base, func() {
				calls++
				if tc == "canceled during hashing" && calls == 2 {
					cancel()
				}
				if tc == "marker changed before verification" && !corrupted {
					if data, err := os.ReadFile(marker); err == nil {
						data[0] = ' '
						mustPublish(t, os.WriteFile(marker, data, 0600))
						corrupted = true
					}
				}
			}}
			binding := sha256.Sum256([]byte("project"))
			err := publishPair(ctx, stage, output, []byte(md), fixturePair, false, &binding)
			if tc == "canceled during hashing" {
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("publish: %v, want cancellation", err)
				}
				assertPublishSnapshot(t, root, before) // No marker written, no rename.
			} else if !corrupted || err == nil || !strings.Contains(err.Error(), "publication marker does not match") {
				t.Fatalf("publish: %v, corrupted = %t; want marker mismatch", err, corrupted)
			}
			if _, err := os.Lstat(output); !os.IsNotExist(err) {
				t.Fatalf("verification failure published output: %v", err)
			}
		})
	}
}

func physicalPublishTemp(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	mustPublish(t, err)
	mustPublish(t, os.Chmod(root, 0700))
	return root
}

func writePublishFile(t *testing.T, dir, name, data string) {
	t.Helper()
	mustPublish(t, os.WriteFile(filepath.Join(dir, name), []byte(data), 0600))
}

func mustPublish(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type publishSnapshotEntry struct {
	mode    fs.FileMode
	dev     int32
	inode   uint64
	content string
}

func snapshotPublish(t *testing.T, root string) map[string]publishSnapshotEntry {
	t.Helper()
	entries := make(map[string]publishSnapshotEntry)
	mustPublish(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		id := info.Sys().(*syscall.Stat_t)
		entry := publishSnapshotEntry{mode: info.Mode(), dev: id.Dev, inode: id.Ino}
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			entry.content, err = os.Readlink(path)
		case info.Mode().IsRegular():
			var data []byte
			data, err = os.ReadFile(path)
			entry.content = string(data)
		}
		entries[rel] = entry
		return err
	}))
	return entries
}

func assertPublishSnapshot(t *testing.T, root string, want map[string]publishSnapshotEntry) {
	t.Helper()
	if got := snapshotPublish(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("tree after publication = %v; want %v", got, want)
	}
}
