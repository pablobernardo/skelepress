// Package schemas embeds Skelepress's authoritative schema without copying it.
package schemas

import _ "embed"

//go:embed skelepress-config.schema.json
var configJSON string

// ConfigJSON returns the embedded configuration schema.
func ConfigJSON() string { return configJSON }
