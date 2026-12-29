package skelepress

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
)

func TestEmbeddedPDFResources(t *testing.T) {
	for _, name := range []string{"templates/default.tex", "filters/inline-code-breaks.lua", "filters/heading-page-break.lua"} {
		t.Run(name, func(t *testing.T) {
			want, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ReadPDFResource(name)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("embedded resource differs from source: %v", err)
			}
			got[0] ^= 1
			corrupt := fstest.MapFS{name: &fstest.MapFile{Data: got}}
			if data, err := readPDFResource(corrupt, name); data != nil || err == nil || err.Error() != "embedded PDF resource digest mismatch: "+name {
				t.Fatalf("corrupt resource returned %d bytes: %v", len(data), err)
			}
		})
	}
	if got, err := ReadPDFResource("LICENSE"); got != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unlisted resource returned %d bytes: %v", len(got), err)
	}
}
