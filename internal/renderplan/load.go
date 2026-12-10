package renderplan

import (
	"errors"
	"time"

	"github.com/pablobernardo/skelepress/internal/config"
)

// LoadPDF projects one explicitly selected PDF job without executing it. A
// rejected config yields its public message key, never a partial input list.
// This internal projection is not the public render plan JSON contract.
func LoadPDF(explicit, toolkitRoot string, date time.Time) (PDFInputs, error) {
	input, failure := config.LoadForPlanning(explicit)
	if failure.Key != "" {
		return PDFInputs{}, errors.New(failure.Key)
	}
	return pdfInputs(input.Value, input.MetadataKeys, input.SelectedPath, toolkitRoot, date)
}
