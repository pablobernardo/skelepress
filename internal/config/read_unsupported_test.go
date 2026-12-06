//go:build !darwin || ios

package config

import "testing"

func TestReadConfigPathUnsupported(t *testing.T) {
	data, err := readConfigPath("synthetic-not-an-open-target")
	checkConfigRead(t, data, err, "", "config_platform_unsupported")
}
