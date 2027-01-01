package i18n

import (
	"maps"
	"regexp"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	for _, tt := range []struct{ name, override, lcAll, lang, want string }{
		{"default", "", "", "", "en"},
		{"override before system locale", "DE", "es", "fr", "de"},
		{"LC_ALL before LANG", "", "es", "fr", "es"},
		{"LANG when override and LC_ALL are empty", "", "", "fr", "fr"},
		{"unsupported override shadows other sources", "zz-ZZ", "es", "fr", "en"},
		{"C shadows LANG", "", "C", "es", "en"},
		{"encoding and modifier with exact regional match", "PT_BR.UTF-8@euro", "", "", "pt-br"},
		{"Portuguese of Portugal", "pt_PT", "", "", "pt-pt"},
		{"missing region uses base language", "pt-AO", "", "", "pt"},
		{"only the first hyphen defines the base", "pt-BR-extra", "", "", "pt"},
		{"modifier before encoding", "ES_ar@euro.UTF-8", "", "", "es"},
		{"malformed suffix can still select a base", "es-/../../fr", "", "", "es"},
		{"path-shaped value cannot select a path", "../es", "", "fr", "en"},
		{"surrounding spaces are not trimmed", " es ", "", "fr", "en"},
		{"normalization drops trailing LF", "es\n", "C", "de", "es"},
		{"normalization drops LF after suffix removal", "es\n\n.UTF-8", "C", "de", "es"},
		{"normalization preserves CR before trailing LF", "es\r\n", "C", "de", "en"},
		{"values are not expanded", "${LANG}", "", "fr", "en"},
		{"non-ASCII letter does not alias catalog", "İT", "C", "", "en"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Resolve(tt.override, tt.lcAll, tt.lang); got != tt.want {
				t.Errorf("Resolve = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestShippedCatalogs(t *testing.T) {
	// Translations can reorder or repeat a named substitution.
	placeholder := regexp.MustCompile(`\{[a-zA-Z_][a-zA-Z0-9_]*\}`)
	names := func(message string) map[string]bool {
		set := make(map[string]bool)
		for _, name := range placeholder.FindAllString(message, -1) {
			set[name] = true
		}
		return set
	}

	english, err := English()
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range strings.Fields("ca da de en es fr gl it nb nl pt pt-br pt-pt sv") {
		t.Run(locale, func(t *testing.T) {
			if got := Resolve(locale, "", ""); got != locale {
				t.Fatalf("Resolve = %q, want %q", got, locale)
			}
			messages, err := readCatalog(locale)
			if err != nil {
				t.Fatal(err)
			}
			if len(messages) != len(english) {
				t.Errorf("%d messages, want %d", len(messages), len(english))
			}
			for key, source := range english {
				message, present := messages[key]
				if !present {
					t.Errorf("missing key %q", key)
					continue
				}
				if got, want := names(message), names(source); !maps.Equal(got, want) {
					t.Errorf("%s placeholders = %v, want %v", key, got, want)
				}
			}
		})
	}
	for _, bad := range []string{"", "../es", "es/../en", "es.json", "es\\..\\en"} {
		if _, err := Load(bad); err == nil {
			t.Errorf("Load(%q) accepted a non-catalog name", bad)
		}
	}
}

func TestCatalogFallbackAndLiteralRendering(t *testing.T) {
	c := Catalog{
		localized: map[string]string{"empty": "", "translated": "Uso: {arg}; {arg}; {other}"},
		english:   map[string]string{"absent": "fallback", "empty": "default", "translated": "English"},
	}
	for key, want := range map[string]string{"absent": "fallback", "empty": "default", "translated": "Uso: {arg}; {arg}; {other}", "unknown": ""} {
		if got := c.Message(key); got != want {
			t.Errorf("Message(%q) = %q, want %q", key, got, want)
		}
	}
	if got := c.Format("translated", "arg", "café & ${other}/{arg} chapter.md"); got != "Uso: café & ${other}/{arg} chapter.md; café & ${other}/{arg} chapter.md; {other}" {
		t.Errorf("Format = %q; repeated substitutions must be literal and single-pass", got)
	}
}
