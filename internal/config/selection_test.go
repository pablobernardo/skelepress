package config

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestSelectConfigPath(t *testing.T) {
	dir := t.TempDir()
	conventional := filepath.Join(dir, "skelepress.config.yaml")
	const content = "synthetic configuration\n"
	if err := os.WriteFile(conventional, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, explicit string
		required       bool
		wantRequired   bool
	}{
		{name: "required config cannot be omitted", required: true, wantRequired: true},
		{name: "optional config may be omitted"},
		{name: "explicit relative for optional caller", explicit: "./configs/custom.yaml"},
		{name: "absolute conventional name explicitly selected", explicit: conventional, required: true},
		{name: "explicit missing target not replaced by conventional file", explicit: filepath.Join(dir, "missing.yaml"), required: true},
		{name: "explicit directory selection does not inspect type", explicit: dir, required: true},
		{name: "whitespace is not omission", explicit: " \t", required: true},
		{name: "keep leading and trailing spaces", explicit: " custom.yaml ", required: true},
		{name: "keep symlink-sensitive parent and trailing separator", explicit: "dir-link/../config.yaml/", required: true},
		{name: "keep drive-relative spelling", explicit: `C:custom.yaml`, required: true},
		{name: "keep UNC spelling", explicit: `\\server\share\custom.yaml`, required: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, err := selectConfigPath(tc.explicit, tc.required)
			if tc.wantRequired {
				if path != "" || err == nil || err.Error() != "config_path_required" || errors.Unwrap(err) != nil {
					t.Fatalf("want no path and only config_path_required; got (%q, %v)", path, err)
				}
				return
			}
			if err != nil || path != tc.explicit {
				t.Fatalf("want unchanged selection %q without error; got (%q, %v)", tc.explicit, path, err)
			}
		})
	}

	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "skelepress.config.yaml" || !entries[0].Type().IsRegular() {
		t.Fatalf("selection changed the fixture directory: %v, %v", entries, err)
	}
	if after, err := os.ReadFile(conventional); err != nil || string(after) != content {
		t.Fatalf("selection changed the fixture contents: %v", err)
	}
}

func TestConfigOmissionFromFixture(t *testing.T) {
	const childFlag = "SKELEPRESS_TEST_CONFIG_OMISSION"
	if os.Getenv(childFlag) == "1" {
		if path, err := selectConfigPath("", false); path != "" || err != nil {
			t.Fatalf("optional omission selected %q: %v", path, err)
		}
		if path, err := selectConfigPath("", true); path != "" || err == nil || err.Error() != "config_path_required" || errors.Unwrap(err) != nil {
			t.Fatalf("required omission returned (%q, %v)", path, err)
		}
		return
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "skelepress.config.yaml"), []byte("version: 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	subdir := filepath.Join(dir, "child")
	if err := os.Mkdir(subdir, 0700); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, cwd := range []string{dir, subdir} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestConfigOmissionFromFixture$")
		cmd.Dir, cmd.Env = cwd, append(os.Environ(), childFlag+"=1")
		output, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("omission test from %s: %v\n%s", cwd, err, output)
		}
	}
}
