//go:build arm64 && !ios

package renderplan

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAssemblePlainMarkdownLegacy(t *testing.T) {
	if testing.Short() {
		t.Skip("legacy Python comparison")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("legacy comparison requires python3")
	}
	root := manualRoot(t)
	inputs, err := LoadPDF(filepath.Join(root, "tests/conformance/cases/minimal.yaml"), root, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	// Invoke only the reference merger, not the renderer or any external engine.
	const oracle = `import runpy, sys
merge = runpy.run_path("render-native.py")["merged_markdown"]
sys.stdout.buffer.write(merge(sys.argv[1:], False).encode("utf-8"))`
	cmd := exec.Command(python, append([]string{"-B", "-c", oracle}, inputs.Chapters...)...)
	cmd.Dir = filepath.Join(root, "scripts/runtime")
	want, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	got, err := inputs.AssemblePlainMarkdown(os.ReadFile)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("got %q, %v; legacy %q", got, err, want)
	}
}
