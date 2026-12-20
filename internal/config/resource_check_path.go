package config

import (
	"os"
	"path"
	"slices"
	"strings"
)

// configResourceIs follows ordinary file links for the legacy type check. It
// does not open a resource or establish how a later open will be resolved.
func configResourceIs(base, name string, kind os.FileMode) bool {
	checked, ok := configResourceCheckPath(base, name)
	if !ok {
		return false
	}
	info, err := os.Stat(checked)
	return err == nil && info.Mode().Type() == kind
}

func configResourceCheckPath(base, name string) (string, bool) {
	if path.IsAbs(name) {
		// The legacy absolute branch uses Path without resolving it. Strip
		// empty and dot components, but leave '..' to native traversal.
		parts := strings.FieldsFunc(name, func(r rune) bool { return r == '/' })
		keep := parts[:0]
		for _, part := range parts {
			if part != "." {
				keep = append(keep, part)
			}
		}
		return "/" + strings.Join(keep, "/"), true
	}
	return resolveConfigCheckPath(anchorPOSIXPath(base, name))
}

// resolveConfigCheckPath mirrors the non-strict physical base and relative
// resource resolution used before legacy stat checks. A missing component can
// survive into the final path or be canceled by a later '..'. A budget bounds
// traversal work and retained paths even when aliases miss the memo. It is not
// an admission rule or a proof that the resolved objects have not changed.
func resolveConfigCheckPath(name string) (string, bool) {
	const componentLimit, byteLimit = 16_384, 1 << 20
	if len(name) > byteLimit || strings.IndexByte(name, 0) >= 0 {
		return "", false
	}
	steps, bytesLeft := componentLimit, byteLimit-len(name)
	parent := "/"
	// Share immutable suffix nodes with cached links instead of copying a
	// growing tail each time resolution returns from a nested link.
	type component struct {
		name     string
		previous *component
	}
	var unresolved *component
	type linkTarget struct {
		parent     string
		unresolved *component
	}
	// Reuse link expansions within this resolution only, as legacy realpath
	// does. A zero entry marks an active link, not a resolved target.
	links := make(map[string]linkTarget)
	var walk func(string) bool
	walk = func(raw string) bool {
		if path.IsAbs(raw) {
			parent, unresolved = "/", nil
		}
		for raw != "" {
			if steps == 0 {
				return false
			}
			steps--
			var part string
			part, raw, _ = strings.Cut(raw, "/")
			switch part {
			case "", ".":
				continue
			case "..":
				if unresolved != nil {
					unresolved = unresolved.previous
				} else {
					parent = path.Dir(parent)
				}
				continue
			}
			if unresolved != nil {
				unresolved = &component{name: part, previous: unresolved}
				continue
			}
			// Charge the probe spelling before building it, even on memo hits.
			probeBytes := len(parent) + len(part)
			if parent != "/" {
				probeBytes++ // separator added by anchorPOSIXPath
			}
			if probeBytes > bytesLeft {
				return false
			}
			bytesLeft -= probeBytes
			next := anchorPOSIXPath(parent, part)
			if known, exists := links[next]; exists {
				if known.parent == "" {
					// Non-strict resolution leaves the cycle in the unresolved
					// tail. A later '..' may cancel it; a terminal stat fails.
					unresolved = &component{name: part}
				} else {
					parent, unresolved = known.parent, known.unresolved
				}
				continue
			}
			info, err := os.Lstat(next)
			if err != nil {
				unresolved = &component{name: part}
				continue
			}
			if info.Mode()&os.ModeSymlink == 0 {
				parent = next
				continue
			}
			target, err := os.Readlink(next)
			if err != nil || len(target) > bytesLeft {
				return false
			}
			bytesLeft -= len(target)
			links[next] = linkTarget{}
			if !walk(target) {
				return false
			}
			links[next] = linkTarget{parent: parent, unresolved: unresolved}
		}
		return true
	}
	if !walk(name) {
		return "", false
	}
	var tail []string
	for c := unresolved; c != nil; c = c.previous {
		tail = append(tail, c.name)
	}
	slices.Reverse(tail)
	return anchorPOSIXPath(parent, strings.Join(tail, "/")), true
}
