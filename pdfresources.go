package skelepress

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
)

//go:embed templates/default.tex filters/inline-code-breaks.lua filters/heading-page-break.lua
var pdfResources embed.FS

// ReadPDFResource returns a fresh copy of an embedded default PDF resource
// only if it matches the independently pinned bytes.
func ReadPDFResource(name string) ([]byte, error) {
	return readPDFResource(pdfResources, name)
}

func readPDFResource(resources fs.FS, name string) ([]byte, error) {
	// Pins of the reviewed source blobs, not calculated from the embedded data.
	var pin string
	switch name {
	case "templates/default.tex":
		pin = "fc4c792ad28da5b0cc8efe8bd673988290529a274ffa7ca0e4238ef9b0e3f967"
	case "filters/inline-code-breaks.lua":
		pin = "8b2b50e4ec1243e5e6a16767964a8b64bc946ea0fc5e402d1adcb0c746f7bd0a"
	case "filters/heading-page-break.lua":
		pin = "91bd9f1d79bbd7de1d1f4a79e638434a8cfea2115ba7c6b5718388317a356ae7"
	default:
		return nil, fs.ErrNotExist
	}
	data, err := fs.ReadFile(resources, name)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != pin {
		return nil, fmt.Errorf("embedded PDF resource digest mismatch: %s", name)
	}
	return data, nil
}
