// Package i18n provides native access to the shipped message catalogs.
package i18n

import (
	"embed"
	"encoding/json"
	"io/fs"
	"strings"
)

//go:embed locales/*.json
var catalogs embed.FS

const defaultLocale = "en"

// Resolve selects the first nonempty configuration-free source, then tries its
// exact catalog and base language. An unsupported source does not yield to a
// lower-priority environment variable.
func Resolve(override, lcAll, lang string) string {
	locale, _ := ResolveWithSource(override, lcAll, lang)
	return locale
}

// ResolveWithSource reports the winning environment variable, or "default"
// when all are empty. Catalog fallback does not change the source.
func ResolveWithSource(override, lcAll, lang string) (locale, source string) {
	var raw string
	switch {
	case override != "":
		raw, source = override, "SKELEPRESS_LANG"
	case lcAll != "":
		raw, source = lcAll, "LC_ALL"
	case lang != "":
		raw, source = lang, "LANG"
	default:
		return defaultLocale, "default"
	}
	if suffix := strings.IndexAny(raw, ".@"); suffix >= 0 {
		raw = raw[:suffix]
	}
	normalized := strings.Map(func(r rune) rune {
		switch {
		case r == '_':
			return '-'
		case 'A' <= r && r <= 'Z':
			return r + ('a' - 'A')
		default:
			return r
		}
	}, strings.TrimRight(raw, "\n")) // Bash command substitution discards only trailing LF.
	if catalogName(normalized) != "" {
		return normalized, source
	}
	if base, _, regional := strings.Cut(normalized, "-"); regional && catalogName(base) != "" {
		return base, source
	}
	return defaultLocale, source
}

// catalogName matches caller data to embedded entries before forming a path.
func catalogName(locale string) string {
	entries, _ := catalogs.ReadDir("locales") // A nonempty directory is required by go:embed.
	for _, entry := range entries {
		if entry.Name() == locale+".json" {
			return "locales/" + entry.Name()
		}
	}
	return ""
}

func readCatalog(locale string) (map[string]string, error) {
	name := catalogName(locale)
	if name == "" {
		return nil, fs.ErrNotExist
	}
	data, err := catalogs.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var messages map[string]string
	err = json.Unmarshal(data, &messages)
	return messages, err
}

// English reads a fresh copy of the built-in English catalog.
func English() (map[string]string, error) {
	return readCatalog(defaultLocale)
}

// Catalog holds messages for one resolved locale with an English default.
type Catalog struct {
	localized map[string]string
	english   map[string]string
}

// Load reads a shipped catalog selected by Resolve, without runtime filesystem access.
func Load(locale string) (Catalog, error) {
	english, err := English()
	if err != nil || locale == defaultLocale {
		return Catalog{english: english}, err
	}
	localized, err := readCatalog(locale)
	return Catalog{localized: localized, english: english}, err
}

// Message returns the English default for an absent or empty translation.
func (c Catalog) Message(key string) string {
	if message := c.localized[key]; message != "" {
		return message
	}
	return c.english[key]
}

// Format substitutes every occurrence of one named placeholder in a single
// pass. The caller must render untrusted values safely for the output context.
func (c Catalog) Format(key, name, value string) string {
	return strings.ReplaceAll(c.Message(key), "{"+name+"}", value)
}
