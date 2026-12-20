package config

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/pablobernardo/skelepress/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// Legacy visits declared properties in source order. The compiled schema uses
// maps, so recover just that ordering from the same trusted embedded document.
var publicPropertyRanks = sync.OnceValue(func() map[*jsonschema.Schema]int {
	schema, _ := configSchema()
	ranks := make(map[*jsonschema.Schema]int)
	recordPropertyRanks(json.RawMessage(schemas.ConfigJSON()), schema, ranks)
	return ranks
})

func recordPropertyRanks(raw json.RawMessage, schema *jsonschema.Schema, ranks map[*jsonschema.Schema]int) {
	var shape struct {
		Properties json.RawMessage `json:"properties"`
		Items      json.RawMessage `json:"items"`
	}
	if schema == nil || json.Unmarshal(raw, &shape) != nil {
		return
	}
	if len(shape.Properties) != 0 {
		keys := json.NewDecoder(bytes.NewReader(shape.Properties))
		if _, err := keys.Token(); err != nil {
			return
		}
		for rank := 1; keys.More(); rank++ {
			key, err := keys.Token()
			name, ok := key.(string)
			var child json.RawMessage
			if err != nil || !ok || keys.Decode(&child) != nil {
				return
			}
			if property := schema.Properties[name]; property != nil {
				ranks[property] = rank
				recordPropertyRanks(child, property, ranks)
			}
		}
	}
	if len(shape.Items) != 0 {
		recordPropertyRanks(shape.Items, schema.Items2020, ranks)
	}
}

// Keep public traversal order independent of the internal structural diagnostic.
type publicSchemaFailure struct {
	path    []int
	order   int
	message ValidationMessage
}

func (best *publicSchemaFailure) consider(schema *jsonschema.Schema, value any, node *jsonschema.ValidationError, keyword string) {
	label, path := publicSchemaLocation(schema, value, node.InstanceLocation)
	// The legacy validator checks the object's own constraints before children;
	// at the same location it checks type, enum, anyOf, required, then extras.
	order := slices.Index([]string{"type", "enum", "anyOf", "required", "additionalProperties", "minItems", "minLength", "minimum"}, keyword)
	if failure, ok := node.ErrorKind.(*kind.Type); ok && len(node.InstanceLocation) >= 3 &&
		slices.Equal(node.InstanceLocation[:2], []string{"output", "html"}) &&
		(node.InstanceLocation[2] == "theme" || node.InstanceLocation[2] == "custom_css") {
		// Legacy reports these HTML option types before ordinary schema errors.
		path = append([]int{-1}, path...)
		label = strings.ReplaceAll(label, ".[", "[")
		best.selectEarlier(path, order, validationMessage("validate.error.field_type_with_value",
			"{label}", label, "{type}", strings.Join(failure.Want, ", "), "{value}", omitted))
		return
	}
	best.selectEarlier(path, order, schemaFailureMessage(node, label))
}

func (best *publicSchemaFailure) selectEarlier(path []int, order int, message ValidationMessage) {
	if best.message.Key != "" {
		if cmp := slices.Compare(path, best.path); cmp > 0 || cmp == 0 && order >= best.order {
			return
		}
	}
	*best = publicSchemaFailure{path: path, order: order, message: message}
}

func publicSchemaLocation(schema *jsonschema.Schema, value any, tokens []string) (string, []int) {
	if len(tokens) == 0 {
		return "root", nil
	}
	ranks := publicPropertyRanks()
	path := make([]int, 0, len(tokens))
	var label strings.Builder
	for _, token := range tokens {
		if schema == nil {
			break
		}
		if items, ok := value.([]any); ok {
			if i, err := strconv.Atoi(token); err == nil && i >= 0 && i < len(items) && schema.Items2020 != nil {
				label.WriteString(".[")
				label.WriteString(strconv.Itoa(i))
				label.WriteByte(']')
				path = append(path, i)
				schema, value = schema.Items2020, items[i]
				continue
			}
		}
		if label.Len() != 0 {
			label.WriteByte('.')
		}
		property, ok := schema.Properties[token]
		if !ok {
			// An additionalProperties schema may validate arbitrary keys.
			// Never copy any part of their spelling, even if it is numeric.
			label.WriteString(omitted)
			path = append(path, 0)
			break
		}
		label.WriteString(token) // The compiled schema declares this exact name.
		path = append(path, ranks[property])
		object, _ := value.(map[string]any)
		schema, value = property, object[token]
	}
	return label.String(), path
}

func schemaFailureMessage(node *jsonschema.ValidationError, label string) ValidationMessage {
	switch failure := node.ErrorKind.(type) {
	case *kind.Type:
		// Want holds keywords from the compiled schema, not the instance.
		if label == "root" {
			return validationMessage("validate.error.root_type", "{type}", strings.Join(failure.Want, ", "))
		}
		return validationMessage("validate.error.field_type", "{label}", label, "{type}", strings.Join(failure.Want, ", "))
	case *kind.Required:
		// Missing is selected from the schema's ordered required list.
		return validationMessage("validate.error.missing_required", "{label}", label, "{fields}", strings.Join(failure.Missing, ", "))
	case *kind.AdditionalProperties:
		return validationMessage("validate.error.extra_fields", "{label}", label, "{fields}", omitted)
	case *kind.MinItems:
		return validationMessage("validate.error.min_items", "{label}", label, "{count}", strconv.Itoa(failure.Want))
	case *kind.MinLength:
		return validationMessage("validate.error.not_empty", "{label}", label)
	case *kind.Minimum:
		return validationMessage("validate.error.minimum", "{label}", label, "{minimum}", failure.Want.RatString())
	case *kind.Enum:
		// Want contains the fixed schema's enum declaration, not the value
		// that failed it. The current choices are strings or integers.
		choices := make([]string, 0, len(failure.Want))
		for _, raw := range failure.Want {
			switch choice := raw.(type) {
			case string:
				choices = append(choices, choice)
			case json.Number:
				choices = append(choices, choice.String())
			default:
				return publicChoiceFailure(label, omitted)
			}
		}
		return publicChoiceFailure(label, strings.Join(choices, ", "))
	case *kind.AnyOf:
		return validationMessage("validate.native.error.no_any_of_match", "{label}", label)
	default:
		return validationMessage("render.error.required_section", "{section}", label)
	}
}
