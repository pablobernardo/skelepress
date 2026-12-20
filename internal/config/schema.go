package config

import (
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/pablobernardo/skelepress/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	schemaDraftURL  = "https://json-schema.org/draft/2020-12/schema"
	configSchemaURL = "https://skelepress.dev/schemas/skelepress-config.schema.json"
)

// schemaDiagnostic never retains upstream messages, schema URLs, instance
// values, or property names. An empty instance path denotes the root.
type schemaDiagnostic struct{ Category, Keyword, InstancePath string }

func (e *schemaDiagnostic) Error() string { return e.Category }

type denySchemaLoader struct{ attempted bool }

func (l *denySchemaLoader) Load(string) (any, error) {
	l.attempted = true
	return nil, errors.New("external schema resource denied")
}

func compileConfigSchema(source string) (*jsonschema.Schema, *schemaDiagnostic) {
	value, err := jsonschema.UnmarshalJSON(strings.NewReader(source))
	doc, _ := value.(map[string]any)
	if err != nil || doc["$schema"] != schemaDraftURL {
		return nil, &schemaDiagnostic{Category: "schema_compile"}
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	loader := &denySchemaLoader{}
	// The library resolves registered resources and bundled metaschemas first.
	// Every other URL reaches this non-I/O loader, regardless of its scheme.
	compiler.UseLoader(loader)
	if err := compiler.AddResource(configSchemaURL, doc); err != nil {
		return nil, &schemaDiagnostic{Category: "schema_compile"}
	}
	schema, err := compiler.Compile(configSchemaURL)
	if loader.attempted {
		return nil, &schemaDiagnostic{Category: "schema_resource_denied"}
	}
	if err != nil {
		return nil, &schemaDiagnostic{Category: "schema_compile"}
	}
	return schema, nil
}

var configSchema = sync.OnceValues(func() (*jsonschema.Schema, *schemaDiagnostic) {
	return compileConfigSchema(schemas.ConfigJSON())
})

// validateConfig validates JSON-compatible values within the converter's bounds.
// It does not construct defaults or impose the separate legacy integer contract.
func validateConfig(value any, public ...*ValidationMessage) error {
	schema, err := configSchema()
	if err != nil {
		// Return a fresh diagnostic rather than sharing a mutable error via OnceValues.
		diagnostic := *err
		return &diagnostic
	}
	return validateSchema(schema, value, public...)
}

func validateSchema(schema *jsonschema.Schema, value any, public ...*ValidationMessage) error {
	err := schema.Validate(value)
	if err == nil {
		return nil
	}
	best := &schemaDiagnostic{Category: "schema_validation"}
	failure, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return best
	}
	var publicBest publicSchemaFailure
	var visit func(*jsonschema.ValidationError)
	visit = func(node *jsonschema.ValidationError) {
		if path := node.ErrorKind.KeywordPath(); len(path) != 0 && safeSchemaKeyword(path[0]) {
			keyword := path[0]
			location := redactedInstancePath(value, node.InstanceLocation)
			if len(public) != 0 {
				publicBest.consider(schema, value, node, keyword)
			}
			if best.Keyword == "" || location < best.InstancePath || location == best.InstancePath && keyword < best.Keyword {
				best.Keyword, best.InstancePath = keyword, location
			}
			return // Report anyOf itself, not individual alternatives that were tried.
		}
		for _, child := range node.Causes {
			visit(child)
		}
	}
	visit(failure)
	if len(public) != 0 {
		// The legacy schema walker checks token type at its field before
		// later fields, even when the ordinary schema accepts a decimal.
		for _, field := range legacyIntegerFields {
			if hasLegacyDecimalToken(value, field) {
				label, path := publicSchemaLocation(schema, value, field)
				publicBest.selectEarlier(path, 0, legacyIntegerTypeMessage(label))
			}
		}
		*public[0] = publicBest.message
	}
	return best
}

func safeSchemaKeyword(keyword string) bool {
	switch keyword {
	case "type", "properties", "required", "additionalProperties", "items", "minItems", "minLength", "minimum", "enum", "anyOf":
		return true
	}
	return false
}

func redactedInstancePath(value any, tokens []string) string {
	var path strings.Builder
	for _, token := range tokens {
		path.WriteByte('/')
		if array, ok := value.([]any); ok {
			if i, err := strconv.Atoi(token); err == nil && i >= 0 && i < len(array) {
				path.WriteString(strconv.Itoa(i))
				value = array[i]
				continue
			}
		}
		// Never emit object keys, including keys made up entirely of digits.
		path.WriteByte('*')
		object, _ := value.(map[string]any)
		value = object[token]
	}
	return path.String()
}
