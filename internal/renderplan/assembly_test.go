package renderplan

import (
	"bytes"
	"errors"
	"slices"
	"testing"
)

func TestAssemblePlainMarkdown(t *testing.T) {
	inputs := PDFInputs{Chapters: []string{"b", "empty", "a", "b"}}
	data := map[string][]byte{
		"b":     []byte("\ufeffcafé\r\n\r\xff\nend"),
		"empty": {},
		"a":     []byte("a\rb\xff\xfe\uFFFD\n\n"),
	}
	var calls []string
	got, err := inputs.AssemblePlainMarkdown(func(path string) ([]byte, error) {
		calls = append(calls, path)
		return data[path], nil
	})
	const b = "\n\ufeffcafé\n\nend\n\n"
	want := []byte(b + "\n\n\n" + "\na\nb\uFFFD\n\n\n\n" + b)
	if err != nil || !bytes.Equal(got, want) || !slices.Equal(calls, inputs.Chapters) {
		t.Fatalf("got %q, %v, reads %q; want %q, reads %q", got, err, calls, want, inputs.Chapters)
	}
}

func TestAssemblePlainMarkdownReadFailure(t *testing.T) {
	inputs := PDFInputs{Chapters: []string{"first", "missing"}}
	failure := errors.New("chapter unavailable")
	got, err := inputs.AssemblePlainMarkdown(func(path string) ([]byte, error) {
		if path == "missing" {
			return nil, failure
		}
		return []byte("first chapter"), nil
	})
	if !errors.Is(err, failure) || got != nil {
		t.Fatalf("expected read failure without partial Markdown, got %q, %v", got, err)
	}
}
