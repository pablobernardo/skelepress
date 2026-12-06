package config

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	maxNumericBytes    = 256
	maxNumberDigits    = 128
	maxNumericExponent = 1000
)

var (
	implicitInteger = regexp.MustCompile(`^[+-]?(?:0b[01_]*[01][01_]*|0x[0-9a-fA-F_]*[0-9a-fA-F][0-9a-fA-F_]*|0[0-7_]*|[1-9][0-9_]*)$`)
	implicitFloat   = regexp.MustCompile(`^(?:[+-]?[0-9][0-9_]*\.[0-9]*|\.[0-9]+)(?:[eE][+-][0-9]+)?$`)
	// PyYAML resolves fractional underscores as numbers; pinned Psych does not.
	fractionalSeparator = regexp.MustCompile(`^(?:[+-]?[0-9][0-9_]*\.|\.[0-9])[0-9_]*_[0-9_]*(?:[eE][+-][0-9]+)?$`)
	nonFinite           = regexp.MustCompile(`(?i)^(?:[+-]?\.inf|\.nan)$`)
	sexagesimal         = regexp.MustCompile(`^[+-]?[0-9][0-9_]*(?::[0-5]?[0-9])+(?:\.[0-9_]*)?$`)
	// Use the union of legacy date shapes and timestamp shapes, not calendar
	// construction. A legacy safe loader can reject before validating a date.
	dateLike = regexp.MustCompile(`^(?:[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{4}-(?:1[012]|0[0-9]|[0-9])-(?:[12][0-9]|3[01]|0[0-9]|[0-9]))$`)
	timeLike = regexp.MustCompile(`^-?[0-9]{4}-[0-9]{1,2}-[0-9]{1,2}(?:[Tt]|\s+)[0-9]{1,2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]*)?(?:\s*(?:Z|[+-][0-9]{1,2}:?(?:[0-9]{2})?))?$`)
)

// convertYAML accepts only a root mapping returned by parseYAML. It neither
// mutates the syntax tree nor returns any converted values on error.
func convertYAML(root *yaml.Node) (map[string]any, error) {
	value, err := convertNode(root)
	if err != nil {
		return nil, err
	}
	return value.(map[string]any), nil
}

func taggedForConversion(node *yaml.Node) bool {
	// Named tags are marked explicitly, but the composer preserves bare !
	// without TaggedStyle. Neither implies trustworthy standard-tag identity.
	return node.Style&yaml.TaggedStyle != 0 || node.Tag == "!"
}

func convertNode(node *yaml.Node) (any, error) {
	if taggedForConversion(node) {
		return nil, rejectNode("conversion_tag", node)
	}
	switch node.Kind {
	case yaml.MappingNode:
		result := make(map[string]any, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if taggedForConversion(key) {
				return nil, rejectNode("conversion_tag", key)
			}
			value, err := convertNode(node.Content[i+1])
			if err != nil {
				return nil, err
			}
			result[key.Value] = value
		}
		return result, nil
	case yaml.SequenceNode:
		result := make([]any, len(node.Content))
		for i, child := range node.Content {
			value, err := convertNode(child)
			if err != nil {
				return nil, err
			}
			result[i] = value
		}
		return result, nil
	case yaml.ScalarNode:
		return convertScalar(node)
	default:
		return nil, rejectNode("unsupported_node", node)
	}
}

func convertScalar(node *yaml.Node) (any, error) {
	text := node.Value
	if node.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return text, nil
	}
	switch text {
	case "true", "True", "TRUE", "yes", "Yes", "YES", "on", "On", "ON":
		return true, nil
	case "false", "False", "FALSE", "no", "No", "NO", "off", "Off", "OFF":
		return false, nil
	case "", "~", "null", "Null", "NULL":
		return nil, nil
	}
	// Check decoded spelling rather than the upstream inferred tag: the two
	// classifiers disagree on some forms and on values outside machine ints.
	switch {
	case nonFinite.MatchString(text):
		return nil, rejectNode("non_finite_number", node)
	case dateLike.MatchString(text) || timeLike.MatchString(text):
		return nil, rejectNode("unsupported_timestamp", node)
	case sexagesimal.MatchString(text):
		return nil, rejectNode("unsupported_sexagesimal", node)
	case fractionalSeparator.MatchString(text):
		return nil, rejectNode("ambiguous_number", node)
	case implicitInteger.MatchString(text):
		return convertNumber(node, canonicalInteger)
	case implicitFloat.MatchString(text):
		return convertNumber(node, canonicalFloat)
	default:
		return text, nil
	}
}

func convertNumber(node *yaml.Node, canonicalize func(string) (string, bool)) (any, error) {
	if len(node.Value) > maxNumericBytes {
		return nil, rejectNode("numeric_limit", node)
	}
	text, ok := canonicalize(strings.ReplaceAll(node.Value, "_", ""))
	if !ok {
		return nil, rejectNode("numeric_limit", node)
	}
	return json.Number(text), nil
}

func canonicalInteger(text string) (string, bool) {
	// The spelling check and size limit precede SetString. Base 0 retains
	// legacy leading-zero octal as well as binary and hexadecimal prefixes.
	n, ok := new(big.Int).SetString(text, 0)
	if !ok {
		return "", false
	}
	decimal := n.String()
	return decimal, len(strings.TrimPrefix(decimal, "-")) <= maxNumberDigits
}

func canonicalFloat(text string) (string, bool) {
	mantissa, exponent, hasExponent := strings.Cut(strings.ToLower(text), "e")
	sign := ""
	if strings.HasPrefix(mantissa, "-") {
		sign = "-"
	}
	whole, fraction, _ := strings.Cut(strings.TrimLeft(mantissa, "+-"), ".")
	if len(whole)+len(fraction) > maxNumberDigits {
		return "", false
	}
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	if fraction == "" {
		fraction = "0"
	}
	// A decimal point preserves the YAML float kind even for whole values.
	decimal := sign + whole + "." + fraction
	if hasExponent {
		power, err := strconv.Atoi(exponent)
		if err != nil || power < -maxNumericExponent || power > maxNumericExponent {
			return "", false
		}
		decimal += "e" + strconv.Itoa(power)
	}
	return decimal, true
}
