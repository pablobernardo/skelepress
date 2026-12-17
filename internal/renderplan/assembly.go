package renderplan

import (
	"bytes"
	"unicode/utf8"
)

// AssemblePlainMarkdown joins the selected chapters without sibling-link
// rewriting or injected page breaks. The caller owns chapter read admission;
// a path returned by LoadPDF is not itself permission to open a file.
func (inputs PDFInputs) AssemblePlainMarkdown(readChapter func(string) ([]byte, error)) ([]byte, error) {
	var merged bytes.Buffer
	for _, path := range inputs.Chapters {
		data, err := readChapter(path)
		if err != nil {
			return nil, err
		}
		// Python's UTF-8 reader ignores malformed bytes before translating newlines.
		if !utf8.Valid(data) {
			data = bytes.ToValidUTF8(data, nil)
		}
		merged.WriteByte('\n')
		// Copy spans straight into the result, without a second chapter buffer
		// for newline translation and without changing the caller's bytes.
		for {
			line, rest, found := bytes.Cut(data, []byte("\r"))
			merged.Write(line)
			if !found {
				break
			}
			merged.WriteByte('\n')
			data = bytes.TrimPrefix(rest, []byte("\n"))
		}
		merged.WriteString("\n\n")
	}
	return merged.Bytes(), nil
}
