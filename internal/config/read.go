package config

import (
	"errors"
	"io"
)

var errConfigFileTooLarge = errors.New("config_file_too_large")

// readConfigBytes takes ownership of an admitted handle at its beginning.
// The reported size is only a fast rejection, not an admission check.
func readConfigBytes(handle io.ReadCloser, reportedSize int64) (data []byte, err error) {
	defer func() {
		if closeErr := handle.Close(); closeErr != nil && err == nil {
			data, err = nil, errors.New("config_file_close_failed")
		}
	}()
	if reportedSize > maxYAMLBytes {
		return nil, errConfigFileTooLarge
	}
	data, err = io.ReadAll(io.LimitReader(handle, maxYAMLBytes+1))
	if err != nil {
		return nil, errors.New("config_file_read_failed")
	}
	if len(data) > maxYAMLBytes {
		return nil, errConfigFileTooLarge
	}
	return data, nil
}
