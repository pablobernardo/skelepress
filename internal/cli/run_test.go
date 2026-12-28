package cli

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

const prototypeUsage = "Usage:\n" +
	"  skelepress --version\n" +
	"  skelepress version\n" +
	"  skelepress -V\n" +
	"  skelepress info --json\n" +
	"  skelepress help | --help | -h\n"

const prototypeHelp = prototypeUsage + "  skelepress locale show\n" + validateConfigUsage + doctorUsage

func TestDispatch(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	const version = "4.0.0-dev\n"
	identity := fmt.Sprintf("{\"version\":\"4.0.0-dev\",\"stage\":\"foundation\",\"os\":%q,\"arch\":%q}\n", runtime.GOOS, runtime.GOARCH)
	tests := []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"missing command", nil, 1, prototypeUsage},
		{"empty command token", []string{"", "version"}, 1, prototypeUsage},
		{"help", []string{"help"}, 0, prototypeHelp},
		{"short help alias", []string{"-h"}, 0, prototypeHelp},
		{"long help alias", []string{"--help"}, 0, prototypeHelp},
		{"help ignores trailing arguments", []string{"help", "a path with spaces"}, 0, prototypeHelp},
		{"version", []string{"version"}, 0, version},
		{"short version alias", []string{"-V"}, 0, version},
		{"long version alias", []string{"--version"}, 0, version},
		{"version ignores trailing arguments", []string{"--version", "two words", "--"}, 0, version},
		{"info JSON identity", []string{"info", "--json"}, 0, identity},
		{"repeated info JSON flag", []string{"info", "--json", "--json"}, 0, identity},
		{"info text is unavailable", []string{"info"}, 2, ""},
		{"unknown command preserves argument spaces", []string{"not a command"}, 1, "❌ Unknown command: not a command\n" + prototypeUsage},
		{"unknown top-level option", []string{"--unknown"}, 1, "❌ Unknown command: --unknown\n" + prototypeUsage},
		{"top-level separator is a command token", []string{"--", "version"}, 1, "❌ Unknown command: --\n" + prototypeUsage},
		{"unknown info option", []string{"info", "--unknown"}, 1, "❌ Unknown argument: --unknown\n" + prototypeUsage},
		{"info rejects separator after JSON switch", []string{"info", "--json", "--"}, 1, "❌ Unknown argument: --\n" + prototypeUsage},
		{"info rejects path as one argument", []string{"info", "chapter one.md", "another path.md"}, 1, "❌ Unknown argument: chapter one.md\n" + prototypeUsage},
		{"command diagnostic omits trailing newlines", []string{"chapter one.md\n\n"}, 1, "❌ Unknown command: chapter one.md\n" + prototypeUsage},
		{"info diagnostic omits trailing newlines", []string{"info", "chapter one.md\n"}, 1, "❌ Unknown argument: chapter one.md\n" + prototypeUsage},
		{"info diagnostic treats ampersand as data", []string{"info", "Rock & Roll.md"}, 1, "❌ Unknown argument: Rock & Roll.md\n" + prototypeUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := Run(tt.args, &out); code != tt.code || out.String() != tt.out {
				t.Fatalf("exit/stdout = %d / %q, want %d / %q", code, out.String(), tt.code, tt.out)
			}
		})
	}
}

func TestRejectedArgumentDisplay(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	tests := []struct{ name, token, display string }{
		{"ordinary text", "unknown.md", "unknown.md"},
		{"spaces and literal interpolation", "Rock & Roll/{arg} ${command}.md", "Rock & Roll/{arg} ${command}.md"},
		{"embedded LF and CR", "first\nsecond\rthird", `first\nsecond\rthird`},
		{"ANSI escape and bell", "\x1b[31mred\x07", `\x1b[31mred\a`},
		{"tab DEL and C1", "a\tb\x7f\u009b", `a\tb\x7f\u009b`},
		{"printable Unicode", "café 日本語 📚", "café 日本語 📚"},
		{"Unicode format and line controls", "ab\u202ecd\u2028ef", `ab\u202ecd\u2028ef`},
		{"trailing LF only", "chapter.md\n\n", "chapter.md"},
		{"trailing CR followed by LF", "chapter.md\r\n\n", `chapter.md\r`},
		{"invalid UTF-8 byte", "chapter\xff.md", `chapter\xff.md`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, kind := range []string{"command", "argument"} {
				args := []string{tt.token}
				if kind == "argument" {
					args = []string{"info", tt.token}
				}
				var out bytes.Buffer
				want := "❌ Unknown " + kind + ": " + tt.display + "\n" + prototypeUsage
				if code := Run(args, &out); code != 1 || out.String() != want {
					t.Errorf("%s: exit/stdout = %d / %q, want 1 / %q", kind, code, out.String(), want)
				}
			}
		})
	}
}

func TestLocalizedDispatch(t *testing.T) {
	for _, tt := range []struct {
		name, override, lcAll, lang string
		args                        []string
		status                      int
		stdout                      string
	}{
		{"regional help", "PT_PT.UTF-8@euro", "C", "es", []string{"--help"}, 0, "Utilização:\n" + strings.TrimPrefix(prototypeHelp, "Usage:\n")},
		{"unsupported override shadows system locale", "zz_ZZ", "es", "fr", []string{"help"}, 0, prototypeHelp},
		{"LC_ALL controls command rejection", "", "es", "fr", []string{"café & {command}\n\x1b"}, 1, "❌ Comando desconocido: café & {command}\\n\\x1b\nUso:\n" + strings.TrimPrefix(prototypeUsage, "Usage:\n")},
		{"LANG controls info rejection", "", "", "fr_CA", []string{"info", "café & {arg} ${command}.md\r\n\n"}, 1, "❌ Argument inconnu : café & {arg} ${command}.md\\r\nUtilisation :\n" + strings.TrimPrefix(prototypeUsage, "Usage:\n")},
		{"LANG controls missing command usage", "", "", "de", nil, 1, "Verwendung:\n" + strings.TrimPrefix(prototypeUsage, "Usage:\n")},
		{"version remains machine independent", "es", "C", "fr", []string{"version"}, 0, "4.0.0-dev\n"},
		{"JSON remains machine independent", "es", "C", "fr", []string{"info", "--json"}, 0, fmt.Sprintf("{\"version\":\"4.0.0-dev\",\"stage\":\"foundation\",\"os\":%q,\"arch\":%q}\n", runtime.GOOS, runtime.GOARCH)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SKELEPRESS_LANG", tt.override)
			t.Setenv("LC_ALL", tt.lcAll)
			t.Setenv("LANG", tt.lang)
			var out bytes.Buffer
			if code := Run(tt.args, &out); code != tt.status || out.String() != tt.stdout {
				t.Errorf("exit/stdout = %d / %q, want %d / %q", code, out.String(), tt.status, tt.stdout)
			}
		})
	}
}

func TestLocaleShow(t *testing.T) {
	for _, tt := range []struct {
		name, override, lcAll, lang string
		args                        []string
		stdout                      string
	}{
		{"default", "", "", "", []string{"locale", "show"}, "language: en\nsource: default\n"},
		{"override before LC_ALL and LANG", "es", "pt_BR", "en", []string{"locale", "show"}, "idioma: es\nfuente: SKELEPRESS_LANG\n"},
		{"LC_ALL before LANG with exact catalog", "", "PT_PT.UTF-8@euro", "es", []string{"locale", "show"}, "idioma: pt-pt\norigem: LC_ALL\n"},
		{"LANG with base catalog", "", "", "pt-AO", []string{"locale", "show"}, "idioma: pt\norigem: LANG\n"},
		{"unsupported override retains origin", "zz-ZZ", "", "es", []string{"locale", "show"}, "language: en\nsource: SKELEPRESS_LANG\n"},
		{"bare alias", "", "", "", []string{"locale"}, "language: en\nsource: default\n"},
		{"empty alias ignores trailing args", "", "", "", []string{"locale", "", "set", "es"}, "language: en\nsource: default\n"},
		{"show ignores trailing args", "", "", "", []string{"locale", "show", "--", "extra arg"}, "language: en\nsource: default\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SKELEPRESS_LANG", tt.override)
			t.Setenv("LC_ALL", tt.lcAll)
			t.Setenv("LANG", tt.lang)
			var out bytes.Buffer
			if code := Run(tt.args, &out); code != 0 || out.String() != tt.stdout {
				t.Errorf("exit/stdout = %d / %q, want 0 / %q", code, out.String(), tt.stdout)
			}
		})
	}
}

func TestUnimplementedCommandsStayUnavailable(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "es")
	for _, command := range []string{"locale", "update", "render", "draft", "book"} {
		t.Run(command, func(t *testing.T) {
			var out bytes.Buffer
			if code := Run([]string{command, "--", "a path with spaces"}, &out); code != 2 || out.Len() != 0 {
				t.Fatalf("exit/stdout = %d / %q, want 2 / empty", code, out.String())
			}
		})
	}
	var out bytes.Buffer
	if code := Run([]string{"locale", "set", "es"}, &out); code != 2 || out.Len() != 0 {
		t.Fatalf("locale set exit/stdout = %d / %q, want 2 / empty", code, out.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestWriteFailure(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"info", "--json"}, {"--help"}, {"locale", "show"}} {
		if code := Run(args, failingWriter{}); code != 1 {
			t.Errorf("%v: got exit %d, want 1", args, code)
		}
	}
}
