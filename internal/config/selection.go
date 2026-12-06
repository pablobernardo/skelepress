package config

import "errors"

var errConfigPathRequired = errors.New("config_path_required")

// selectConfigPath takes the final value from argument parsing. An empty path
// with no error means the caller may proceed without configuration. A nonempty
// result is only a selection, not evidence that the file exists or is safe to open.
func selectConfigPath(explicit string, required bool) (string, error) {
	if required && explicit == "" {
		return "", errConfigPathRequired
	}
	return explicit, nil
}
