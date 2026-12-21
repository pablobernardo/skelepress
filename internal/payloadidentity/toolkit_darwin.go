//go:build arm64 && !ios

package payloadidentity

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	toolkitDirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC
	toolkitDirOpen  = toolkitDirFlags | unix.O_NOFOLLOW
)

var (
	errToolkitChanged   = errors.New("toolkit_resources_changed")
	toolkitDirsByBranch = [...]string{"filters", "templates"} // sorted for exact name checks
)

type toolkitDir struct {
	file *os.File
	id   unix.Stat_t
}

func (d toolkitDir) fd() int { return int(d.file.Fd()) }

type toolkitFile struct {
	branch, fd int
	name       string
	id         unix.Stat_t
}

type toolkitTree struct {
	path  string
	root  toolkitDir
	dirs  [len(toolkitDirsByBranch)]toolkitDir
	files []toolkitFile
}

func materializeToolkit(path string, contents [len(pdfToolkitNames)][]byte) (string, func() error, error) {
	return materializeToolkitWithWrite(path, contents, unix.Write)
}

func materializeToolkitWithWrite(path string, contents [len(pdfToolkitNames)][]byte, write func(int, []byte) (int, error)) (_ string, _ func() error, err error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", nil, errToolkitChanged
	}
	// O_NOFOLLOW_ANY also rejects symlinks in ancestors of the supplied path.
	root, err := pinToolkitDir(unix.Open(path, toolkitDirFlags|unix.O_NOFOLLOW_ANY, 0))
	if err != nil {
		return "", nil, fmt.Errorf("open borrowed toolkit root: %w", errors.Join(errToolkitChanged, err))
	}
	tree := toolkitTree{path: path, root: root}
	defer func() {
		if err != nil {
			err = errors.Join(err, tree.remove())
		}
	}()
	if err := tree.admit(); err != nil {
		return "", nil, errors.Join(errToolkitChanged, err)
	}
	for i, name := range pdfToolkitNames {
		dir, leaf, _ := strings.Cut(name, "/")
		if err := tree.write(slices.Index(toolkitDirsByBranch[:], dir), leaf, contents[i], write); err != nil {
			return "", nil, err
		}
	}
	if err := tree.verify(); err != nil {
		return "", nil, err
	}
	return path, tree.remove, nil
}

func pinToolkitDir(fd int, err error) (toolkitDir, error) {
	if err != nil {
		return toolkitDir{}, err
	}
	var id unix.Stat_t
	if err := unix.Fstat(fd, &id); err != nil {
		return toolkitDir{}, errors.Join(err, unix.Close(fd))
	}
	return toolkitDir{file: os.NewFile(uintptr(fd), "borrowed toolkit directory"), id: id}, nil
}

func (tree *toolkitTree) admit() error {
	root := tree.root
	var volume unix.Statfs_t
	if err := unix.Fstatfs(root.fd(), &volume); err != nil {
		return err
	}
	if !isToolkitVolume(volume) || !toolkitACLSupported(root.fd()) || !privateToolkitNode(root.fd(), root.id, unix.S_IFDIR|0700) {
		return errToolkitChanged
	}
	if err := tree.checkRoot(); err != nil {
		return err
	}
	// Reading at most one name beyond the expected count also detects collisions.
	// Actual spellings matter on case-insensitive APFS.
	names, err := root.file.Readdirnames(len(toolkitDirsByBranch) + 1)
	if err != nil {
		return err
	}
	slices.Sort(names)
	if !slices.Equal(names, toolkitDirsByBranch[:]) {
		return errToolkitChanged
	}
	for i, name := range toolkitDirsByBranch {
		dir, err := pinToolkitDir(unix.Openat(root.fd(), name, toolkitDirOpen, 0))
		if err != nil {
			return err
		}
		tree.dirs[i] = dir
		if dir.id.Dev != root.id.Dev || !privateToolkitNode(dir.fd(), dir.id, unix.S_IFDIR|0700) {
			return errToolkitChanged
		}
		if err := checkToolkitEntry(root.fd(), name, dir.id); err != nil {
			return err
		}
		names, err := dir.file.Readdirnames(1)
		if len(names) != 0 || err != io.EOF {
			return errors.Join(errToolkitChanged, err)
		}
	}
	return nil
}

func (tree *toolkitTree) checkRoot() error {
	if toolkitDescriptorPath(tree.root.fd()) != tree.path {
		return errToolkitChanged
	}
	var named unix.Stat_t
	if err := unix.Lstat(tree.path, &named); err != nil || !sameToolkitNode(tree.root.id, named) {
		return errors.Join(errToolkitChanged, err)
	}
	return nil
}

func (tree *toolkitTree) write(branch int, name string, data []byte, write func(int, []byte) (int, error)) error {
	parent := tree.dirs[branch].fd()
	fd, err := unix.Openat(parent, name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return errors.Join(errToolkitChanged, err)
	}
	node := toolkitFile{branch: branch, fd: fd, name: name}
	if err := unix.Fstat(fd, &node.id); err != nil {
		// The file may exist, but without its descriptor identity we cannot unlink it.
		return errors.Join(fmt.Errorf("unverified created toolkit file %s: %w", name, errToolkitChanged), err, unix.Close(fd))
	}
	tree.files = append(tree.files, node)
	if node.id.Dev != tree.root.id.Dev || node.id.Nlink != 1 || !privateToolkitNode(fd, node.id, unix.S_IFREG|0600) {
		return errToolkitChanged
	}
	if err := checkToolkitEntry(parent, name, node.id); err != nil {
		return err
	}
	if n, err := write(fd, data); err != nil {
		return err
	} else if n != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

func (tree *toolkitTree) verify() error {
	if err := tree.checkRoot(); err != nil {
		return err
	}
	for i, dir := range tree.dirs {
		if err := checkToolkitEntry(tree.root.fd(), toolkitDirsByBranch[i], dir.id); err != nil {
			return err
		}
	}
	for _, file := range tree.files {
		if err := checkToolkitEntry(tree.dirs[file.branch].fd(), file.name, file.id); err != nil {
			return err
		}
	}
	return nil
}

// Keep every identity pinned until its last check. Borrowed directories are
// never removed, and a moved branch is no longer within the verified root.
func (tree *toolkitTree) remove() error {
	var err error
	if len(tree.files) != 0 {
		rootErr := tree.checkRoot()
		err = rootErr
		for i := len(tree.files) - 1; i >= 0; i-- {
			file := tree.files[i]
			if rootErr == nil {
				if unlinkErr := tree.unlink(file); unlinkErr != nil {
					err = errors.Join(err, fmt.Errorf("clean toolkit file %s/%s: %w", toolkitDirsByBranch[file.branch], file.name, unlinkErr))
				}
			}
			err = errors.Join(err, unix.Close(file.fd))
		}
	}
	for _, dir := range tree.dirs {
		if dir.file != nil {
			err = errors.Join(err, dir.file.Close())
		}
	}
	return errors.Join(err, tree.root.file.Close())
}

func (tree *toolkitTree) unlink(file toolkitFile) error {
	parent := tree.dirs[file.branch]
	if file.id.Dev != tree.root.id.Dev || file.id.Mode&unix.S_IFMT != unix.S_IFREG {
		return errToolkitChanged
	}
	if err := checkToolkitEntry(tree.root.fd(), toolkitDirsByBranch[file.branch], parent.id); err != nil {
		return err
	}
	if err := checkToolkitEntry(parent.fd(), file.name, file.id); err != nil {
		return err
	}
	return unix.Unlinkat(parent.fd(), file.name, 0)
}

func checkToolkitEntry(parent int, name string, id unix.Stat_t) error {
	var named unix.Stat_t
	err := unix.Fstatat(parent, name, &named, unix.AT_SYMLINK_NOFOLLOW)
	if err != nil || !sameToolkitNode(id, named) || id.Mode&unix.S_IFMT == unix.S_IFREG && named.Nlink != 1 {
		return errors.Join(errToolkitChanged, err)
	}
	return nil
}

func sameToolkitNode(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode&unix.S_IFMT == b.Mode&unix.S_IFMT &&
		a.Uid == uint32(os.Geteuid()) && b.Uid == a.Uid
}

func isToolkitVolume(st unix.Statfs_t) bool {
	return st.Fstypename == [16]byte{'a', 'p', 'f', 's'} &&
		st.Flags&(unix.MNT_LOCAL|unix.MNT_IGNORE_OWNERSHIP) == unix.MNT_LOCAL
}

func privateToolkitNode(fd int, st unix.Stat_t, mode uint16) bool {
	return st.Uid == uint32(os.Geteuid()) && st.Mode == mode && toolkitACLAbsent(fd)
}

// A missing extended-security attribute is evidence of absence only after
// the volume has advertised support for ACLs.
func toolkitACLSupported(fd int) bool {
	const (
		volInfo         = 0x80000000 // ATTR_VOL_INFO
		volCapabilities = 0x00020000 // ATTR_VOL_CAPABILITIES
		aclCapability   = 0x00000400 // VOL_CAP_INT_EXTENDED_SECURITY
	)
	request := unix.Attrlist{Bitmapcount: 5, Volattr: volInfo | volCapabilities}
	var reply [9]uint32 // length, capabilities[4], valid[4]
	return toolkitAttributes(fd, &request, reply[:]) && reply[2]&reply[6]&aclCapability != 0
}

func toolkitACLAbsent(fd int) bool {
	const (
		extendedSecurity = 0x00400000 // ATTR_CMN_EXTENDED_SECURITY
		returnedAttrs    = 0x80000000 // ATTR_CMN_RETURNED_ATTRS
	)
	request := unix.Attrlist{Bitmapcount: 5, Commonattr: returnedAttrs | extendedSecurity}
	// APFS reports absence by omitting the security bit and returning an
	// empty attrreference. No other attributes were requested.
	var reply [8]uint32 // length, attribute_set_t, attrreference_t
	return toolkitAttributes(fd, &request, reply[:]) && [7]uint32(reply[1:]) == [7]uint32{returnedAttrs}
}
