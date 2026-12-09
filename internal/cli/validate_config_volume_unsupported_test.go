//go:build !darwin || ios

package cli

import "testing"

func qualifiedValidationProject(t *testing.T) string {
	t.Helper()
	t.Skip("requires qualified macOS ARM64 file admission")
	return ""
}
