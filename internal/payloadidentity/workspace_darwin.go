//go:build arm64 && !ios

package payloadidentity

import "golang.org/x/sys/unix"

// PrivateWorkspaceDir checks an open M1 directory using the same volume,
// identity and access policy as the borrowed toolkit. The caller owns fd.
func PrivateWorkspaceDir(fd int, path string) bool {
	var volume unix.Statfs_t
	var id unix.Stat_t
	return path != "" && unix.Fstatfs(fd, &volume) == nil && isToolkitVolume(volume) &&
		toolkitACLSupported(fd) && unix.Fstat(fd, &id) == nil &&
		privateToolkitNode(fd, id, unix.S_IFDIR|0700) && toolkitDescriptorPath(fd) == path
}
