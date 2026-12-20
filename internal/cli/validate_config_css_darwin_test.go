//go:build arm64 && !ios

package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateConfigPublicStylesheetReadability(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	for _, tc := range []struct {
		name, css, stdout string
		code              int
		absolute          bool
	}{
		{"readable UTF-8", "/* é */\nbody { color: black; }\n", "✅ Config valid\n", 0, false},
		{"invalid UTF-8", "/* \xff */\n", "❌ Invalid path in 'output.html.custom_css[0]': expected a readable UTF-8 CSS file (…)\n", 1, false},
		{"absolute operand selects CSS next to config", "/* é */\n", "✅ Config valid\n", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := qualifiedValidationProject(t)
			config := writeStylesheetConfig(t, project, []string{"private-stylesheet.css"})
			writeValidationFile(t, filepath.Join(project, "private-stylesheet.css"), []byte(tc.css), 0600)
			cwd, operand := project, filepath.Base(config)
			if tc.absolute {
				cwd, operand = t.TempDir(), config
			}
			assertValidationCommand(t, "", cwd, tc.code, tc.stdout, "validate-config", "-c", operand)
		})
	}
}

func TestValidateConfigPublicStylesheetBudgets(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	const mib = 1 << 20
	for _, tc := range []struct {
		name      string
		files     int
		finalSize int64
		alias     bool
		rejectAt  int
	}{
		{"exact per-file limit", 1, mib, false, -1},
		{"per-file limit plus one", 1, mib + 1, false, 0},
		{"exact aggregate limit", 8, mib, false, -1},
		{"aggregate limit plus one", 9, 1, false, 8},
		{"same physical file at aggregate limit", 8, mib, true, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := qualifiedValidationProject(t)
			var names []string
			for i := 0; i < tc.files; i++ {
				name := fmt.Sprintf("private-stylesheet-%d.css", i)
				path := filepath.Join(project, name)
				writeValidationFile(t, path, nil, 0600)
				size := int64(mib)
				if i == tc.files-1 {
					size = tc.finalSize
				}
				if err := os.Truncate(path, size); err != nil {
					t.Fatal(err)
				}
				names = append(names, name)
			}
			if tc.alias {
				const alias = "private-stylesheet-hardlink.css"
				if err := os.Link(filepath.Join(project, names[0]), filepath.Join(project, alias)); err != nil {
					t.Fatal(err)
				}
				names = append(names, alias)
			}
			config := writeStylesheetConfig(t, project, names)
			code, stdout := 0, "✅ Config valid\n"
			if tc.rejectAt >= 0 {
				code, stdout = 1, fmt.Sprintf("❌ Invalid path in 'output.html.custom_css[%d]': expected a readable UTF-8 CSS file (…)\n", tc.rejectAt)
			}
			assertValidationCommand(t, "", project, code, stdout, "validate-config", "-c", filepath.Base(config))
		})
	}
}

func writeStylesheetConfig(t *testing.T, project string, styles []string) string {
	t.Helper()
	fixture, err := os.ReadFile("../../tests/fixtures/valid-missing-template.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(fixture, []byte("output:\n")) != 1 {
		t.Fatal("expected one output mapping")
	}
	html := "output:\n  html: {reader: true, custom_css: [" + strings.Join(styles, ", ") + "]}\n"
	config := filepath.Join(project, "config.yaml")
	writeValidationFile(t, config, bytes.Replace(fixture, []byte("output:\n"), []byte(html), 1), 0600)
	writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte("# One\n"), 0600)
	return config
}
