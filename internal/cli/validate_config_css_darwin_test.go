//go:build arm64 && !ios

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateConfigPublicStylesheetReadability(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	fixture, err := os.ReadFile("../../tests/fixtures/valid-missing-template.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(fixture, []byte("output:\n")) != 1 {
		t.Fatal("expected one output mapping")
	}
	data := bytes.Replace(fixture, []byte("output:\n"), []byte("output:\n  html: {reader: true, custom_css: [private-stylesheet.css]}\n"), 1)
	for _, tc := range []struct {
		name, css, stdout string
		code              int
	}{
		{"readable UTF-8", "/* é */\nbody { color: black; }\n", "✅ Config valid\n", 0},
		{"invalid UTF-8", "/* \xff */\n", "❌ Invalid path in 'output.html.custom_css[0]': expected a readable UTF-8 CSS file (…)\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			writeValidationFile(t, filepath.Join(project, "config.yaml"), data, 0600)
			writeValidationFile(t, filepath.Join(project, "private-stylesheet.css"), []byte(tc.css), 0600)
			writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte("# One\n"), 0600)
			assertValidationCommand(t, "", project, tc.code, tc.stdout, "validate-config", "-c", "config.yaml")
		})
	}
}
