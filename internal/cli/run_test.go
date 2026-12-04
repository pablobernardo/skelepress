package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/pablobernardo/skelepress/internal/buildinfo"
	"runtime"
	"testing"
)

func TestVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version", "-V"} {
		var out bytes.Buffer
		if code := Run([]string{arg}, &out); code != 0 || out.String() != buildinfo.Version+"\n" {
			t.Fatalf("%s: %d %q", arg, code, out.String())
		}
	}
}
func TestInfo(t *testing.T) {
	var out bytes.Buffer
	if Run([]string{"info", "--json"}, &out) != 0 {
		t.Fatal("info failed")
	}
	var got buildinfo.Info
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != buildinfo.Version || got.Stage != "foundation" || got.OS != runtime.GOOS || got.Arch != runtime.GOARCH {
		t.Fatalf("unexpected info: %+v", got)
	}
}
func TestUnsupported(t *testing.T) {
	for _, args := range [][]string{nil, {"render"}, {"version", "extra"}, {"info"}, {"update"}} {
		var out bytes.Buffer
		if code := Run(args, &out); code != 2 || out.Len() != 0 {
			t.Fatalf("%v: %d %q", args, code, out.String())
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestWriteFailure(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"info", "--json"}} {
		if Run(args, failingWriter{}) != 1 {
			t.Fatal("expected write failure")
		}
	}
}
