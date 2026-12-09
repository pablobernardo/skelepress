package config

import (
	"path"
	"strings"
)

// posixPathOrigins keeps the validator's path-check base separate from the
// literal base used by reader CSS and rendering. These are path expressions,
// not physical paths or evidence that any file can be safely accessed.
type posixPathOrigins struct {
	checkedBase  string
	declaredBase string
}

// validatePOSIXPathOrigins takes the converted configuration, its original
// selected filename, and the caller's absolute POSIX invocation directory.
// A file link's physical target is not an input: the declared name's parent
// anchors relative project bases. This function does not open anything.
func validatePOSIXPathOrigins(invocationDir, explicit string, value any, public ...*ValidationMessage) (posixPathOrigins, error) {
	selected, err := selectConfigPath(explicit, true)
	if err != nil {
		return posixPathOrigins{}, err
	}
	if err := validateSemanticConfig(value, public...); err != nil {
		return posixPathOrigins{}, err
	}

	parent := effectivePOSIXConfigParent(anchorPOSIXPath(invocationDir, selected))
	base := value.(map[string]any)["project"].(map[string]any)["base_dir"].(string)
	return posixPathOrigins{
		checkedBase:  anchorPOSIXPath(parent, stripLegacyWhitespace(base)),
		declaredBase: anchorPOSIXPath(parent, base),
	}, nil
}

// checkedPath is for validator fields that strip whitespace and skip blanks.
// The caller still owns field classification (for example, built-in templates).
func (o posixPathOrigins) checkedPath(raw string) string {
	name := stripLegacyWhitespace(raw)
	if name == "" {
		return ""
	}
	return anchorPOSIXPath(o.checkedBase, name)
}

// declaredPath is for fields that use the literal project base and path.
func (o posixPathOrigins) declaredPath(raw string) string {
	return anchorPOSIXPath(o.declaredBase, raw)
}

func effectivePOSIXConfigParent(name string) string {
	for {
		parent, leaf := path.Split(strings.TrimRight(name, "/"))
		if leaf != "." {
			return parent
		}
		// Legacy Path ignores terminal dot components when finding the parent.
		// This does not change the spelling handed to the native opener.
		name = parent
	}
}

func anchorPOSIXPath(dir, name string) string {
	if path.IsAbs(name) || dir == "" {
		return name
	}
	if name == "" {
		return dir
	}
	// Join/Clean would erase ".." across a potentially symlinked component.
	if strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + "/" + name
}
