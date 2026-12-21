//go:build !darwin || !arm64 || ios

package payloadidentity

import "errors"

var errToolkitUnsupported = errors.New("toolkit_resources_unsupported")

func materializeToolkit(string, [len(pdfToolkitNames)][]byte) (string, func() error, error) {
	return "", nil, errToolkitUnsupported
}
