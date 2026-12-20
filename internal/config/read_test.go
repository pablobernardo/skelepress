package config

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

type configTestHandle struct {
	io.Reader
	closeErr             error
	reads, bytes, closes int
}

func (h *configTestHandle) Read(p []byte) (int, error) {
	h.reads++
	n, err := h.Reader.Read(p)
	h.bytes += n
	return n, err
}

func (h *configTestHandle) Close() error {
	h.closes++
	return h.closeErr
}

func TestReadConfigBytes(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	sensitive := errors.New("synthetic private file or contents")
	for _, tc := range []struct {
		name, text, diagnostic string
		size                   int64
		readErr, closeErr      error
		wantBytes              int
	}{
		{name: "ordinary", text: "version: 1\n", wantBytes: 11},
		{name: "empty"},
		{name: "exact limit", text: strings.Repeat("x", maxYAMLBytes), wantBytes: maxYAMLBytes},
		{name: "reported oversize skips read", text: "a", size: maxYAMLBytes + 1, diagnostic: "config_file_too_large"},
		{name: "actual oversize despite low report", text: strings.Repeat("x", maxYAMLBytes+10), size: 2, diagnostic: "config_file_too_large", wantBytes: maxYAMLBytes + 1},
		{name: "BOM fits exactly", text: bom + strings.Repeat("x", maxYAMLBytes-len(bom)), wantBytes: maxYAMLBytes},
		{name: "BOM counts toward limit", text: bom + strings.Repeat("x", maxYAMLBytes-len(bom)+1), diagnostic: "config_file_too_large", wantBytes: maxYAMLBytes + 1},
		{name: "read failure discards prefix", text: "prefix", readErr: sensitive, diagnostic: "config_file_read_failed", wantBytes: 6},
		{name: "close failure discards complete bytes", text: "complete", closeErr: sensitive, diagnostic: "config_file_close_failed", wantBytes: 8},
		{name: "primary failure survives close failure", size: maxYAMLBytes + 1, closeErr: sensitive, diagnostic: "config_file_too_large"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &configTestHandle{Reader: strings.NewReader(tc.text), closeErr: tc.closeErr}
			if tc.readErr != nil {
				h.Reader = io.MultiReader(h.Reader, iotest.ErrReader(tc.readErr))
			}
			got, err := readConfigBytes(h, tc.size)
			checkConfigRead(t, got, err, tc.text, tc.diagnostic)
			if h.closes != 1 || h.bytes != tc.wantBytes || (tc.size > maxYAMLBytes && h.reads != 0) {
				t.Fatalf("read %d bytes in %d calls, closed %d times", h.bytes, h.reads, h.closes)
			}
		})
	}
}

func checkConfigRead(t *testing.T, data []byte, err error, text, diagnostic string) {
	t.Helper()
	if diagnostic != "" {
		if data != nil || err == nil || err.Error() != diagnostic || errors.Unwrap(err) != nil {
			t.Fatalf("want no bytes and only %q, got %d bytes and %v", diagnostic, len(data), err)
		}
	} else if err != nil || string(data) != text {
		t.Fatalf("want %d exact bytes, got %d bytes and %v", len(text), len(data), err)
	}
}
