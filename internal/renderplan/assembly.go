package renderplan

import "bytes"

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
		text := bytes.ToValidUTF8(data, nil)
		text = bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
		text = bytes.ReplaceAll(text, []byte("\r"), []byte("\n"))
		merged.WriteByte('\n')
		merged.Write(text)
		merged.WriteString("\n\n")
	}
	return merged.Bytes(), nil
}
