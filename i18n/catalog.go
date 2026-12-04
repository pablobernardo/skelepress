// Package i18n provides native access to the existing English message catalog.
package i18n

import (
	_ "embed"
	"encoding/json"
)

//go:embed locales/en.json
var english []byte

// English reads the built-in catalog without runtime filesystem access.
// Locale selection and fallback are not implemented here.
func English() (map[string]string, error) {
	var messages map[string]string
	err := json.Unmarshal(english, &messages)
	return messages, err
}
