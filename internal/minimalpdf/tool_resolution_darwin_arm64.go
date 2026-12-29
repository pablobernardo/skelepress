//go:build !ios

package minimalpdf

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (j *job) resolveProjectTools(ctx context.Context, p *projectPDF, pandoc, engine *string) error {
	if pandoc != nil && engine != nil {
		// Fully explicit invocations keep their existing admission order.
		j.pandoc, j.engine = *pandoc, *engine
		return nil
	}
	for _, tool := range []struct {
		name     string
		option   *string
		selected *string
	}{
		{"pandoc", pandoc, &j.pandoc},
		{"xelatex", engine, &j.engine},
	} {
		if err := ctx.Err(); err != nil {
			return err
		}
		if tool.option == nil {
			*tool.selected = p.findProjectTool(tool.name)
		} else {
			*tool.selected = *tool.option
		}
		if err := selected(*tool.selected, tool.name); err != nil {
			return err
		}
	}
	return nil
}

func (p *projectPDF) findProjectTool(name string) string {
	project, projectErr := os.Stat(filepath.Dir(p.selected))
	cwd, cwdErr := os.Stat(".")
	if projectErr != nil || cwdErr != nil {
		return ""
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		// Use native traversal before deciding if a candidate exists. Join
		// would collapse link/.. before the symlink could be resolved.
		raw := dir + "/" + name
		entry, err := os.Lstat(raw)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || selected(raw, name) != nil {
			return ""
		}
		parent := walkToolPath("/", dir, project, cwd)
		if parent == "" || walkToolPath(parent, name, project, cwd) == "" {
			return ""
		}
		if filepath.Clean(dir) == dir {
			parent = dir // retain the installation's spelling when possible
		}
		candidate := filepath.Join(parent, name)
		checked, err := os.Lstat(candidate)
		if err != nil || !os.SameFile(entry, checked) {
			return ""
		}
		// An absolute operand makes this a check, not a second PATH search.
		// In particular no error, including ErrDot, authorizes a result.
		if _, err := exec.LookPath(candidate); err != nil {
			return ""
		}
		return candidate // follow links for admission, not for the argv[0] name
	}
	return ""
}

// Check each directory traversed against both roots, including intermediate
// symlink targets. String prefixes miss APFS case and Unicode aliases.
func walkToolPath(dir, rest string, project, cwd os.FileInfo) string {
	info, err := os.Stat(dir)
	if err != nil || os.SameFile(info, project) || os.SameFile(info, cwd) {
		return ""
	}
	for links := 0; ; {
		part, tail, _ := strings.Cut(strings.TrimLeft(rest, "/"), "/")
		if part == "" {
			return dir
		}
		rest = tail
		if part == "." || part == ".." {
			if part == ".." {
				dir = filepath.Dir(dir)
			}
			continue
		}
		next := filepath.Join(dir, part)
		info, err := os.Lstat(next)
		if err != nil || os.SameFile(info, project) || os.SameFile(info, cwd) {
			return ""
		}
		if info.Mode()&os.ModeSymlink == 0 {
			if rest != "" && !info.IsDir() {
				return ""
			}
			dir = next
			continue
		}
		target, err := os.Readlink(next)
		links++
		if err != nil || links > 32 {
			return ""
		}
		if filepath.IsAbs(target) {
			dir = "/"
		}
		if rest == "" {
			rest = target
		} else {
			rest = target + "/" + rest
		}
	}
}
