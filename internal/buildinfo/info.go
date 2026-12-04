// Package buildinfo identifies the experimental Go foundation.
package buildinfo

import "runtime"

const Version = "4.0.0-dev"

type Info struct {
	Version string `json:"version"`
	Stage   string `json:"stage"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
}

func Current() Info {
	return Info{Version: Version, Stage: "foundation", OS: runtime.GOOS, Arch: runtime.GOARCH}
}
