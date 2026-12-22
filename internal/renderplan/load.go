package renderplan

import (
	"errors"
	"time"

	"github.com/pablobernardo/skelepress/internal/config"
)

// PDFConstraints limits qualified discovery and rejects unsupported settings
// before resource resolution. The ordinary planner has neither constraint.
type PDFConstraints struct {
	CheckConfig      func(map[string]any) config.ValidationMessage
	DirectoryEntries int
}

// LoadPDF projects one explicitly selected PDF job without executing it. A
// rejected config yields its public message key, never a partial input list.
// This internal projection is not the public render plan JSON contract.
func LoadPDF(explicit, toolkitRoot string, date time.Time, constraints ...PDFConstraints) (PDFInputs, error) {
	var limits PDFConstraints
	if len(constraints) > 0 {
		limits = constraints[0]
	}
	input, failure := config.LoadForPlanning(explicit, limits.CheckConfig)
	if failure.Key != "" {
		return PDFInputs{}, errors.New(failure.Key)
	}
	return pdfInputs(input.Value, input.MetadataKeys, input.SelectedPath, toolkitRoot, date, limits.DirectoryEntries)
}

// LoadPDFMarkdown validates and projects the selected PDF configuration, then
// reads admitted chapters to assemble plain Markdown in memory. It does not
// preflight, execute or publish a PDF job.
func LoadPDFMarkdown(explicit, toolkitRoot string, date time.Time) ([]byte, error) {
	inputs, err := LoadPDF(explicit, toolkitRoot, date)
	if err != nil {
		return nil, err
	}
	return inputs.AssemblePlainMarkdown(config.ReadQualifiedChapter)
}
