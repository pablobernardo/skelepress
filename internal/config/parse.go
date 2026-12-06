package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/aliasdata"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

const (
	maxYAMLBytes = 1 << 20
	maxYAMLDepth = 64
	maxYAMLNodes = 50_000
)

// parseError carries only a stable category and, when known, a one-based
// source position. It never wraps a parser error or includes YAML content.
type parseError struct {
	category     string
	line, column int
}

func (e *parseError) Error() string {
	if e.line > 0 {
		return fmt.Sprintf("%s at %d:%d", e.category, e.line, e.column)
	}
	return e.category
}

func rejectNode(category string, node *yaml.Node) *parseError {
	return &parseError{category: category, line: node.Line, column: node.Column}
}

func rejectExplicitYAMLTag(node *yaml.Node) *parseError {
	if taggedForConversion(node) {
		return rejectNode("explicit_tag_not_allowed", node)
	}
	return nil
}

// parseYAML returns an untagged root mapping as syntax, without constructing Go
// values. The scanner caps block indentation and flow nesting independently.
// The tree walk also caps total collection depth, including mixed styles.
func parseYAML(input []byte) (*yaml.Node, error) {
	if len(input) > maxYAMLBytes {
		return nil, &parseError{category: "input_size"}
	}
	if !utf8.Valid(input) {
		return nil, &parseError{category: "invalid_utf8"}
	}

	aliases, err := aliasdata.New(aliasdata.WithDisable(true))
	if err != nil {
		return nil, &parseError{category: "parser_setup"}
	}
	depthExceeded := false
	limits := loaderlimits.New(loaderlimits.DepthFunc(func(depth int, _ *yaml.DepthContext) error {
		if depth > maxYAMLDepth {
			depthExceeded = true
			return &parseError{category: "nesting_depth"}
		}
		return nil
	}))
	loader, err := yaml.NewLoader(bytes.NewReader(input), yaml.WithPlugin(aliases, limits))
	if err != nil {
		return nil, &parseError{category: "parser_setup"}
	}

	var document yaml.Node
	if err := loader.Load(&document); err != nil {
		if err == io.EOF {
			return nil, &parseError{category: "empty_document"}
		}
		return nil, redactLoadError(err, depthExceeded)
	}
	root := document.Content[0]
	if err := rejectExplicitYAMLTag(root); err != nil {
		return nil, err
	}
	if root.Kind == yaml.ScalarNode && root.Tag == "!!null" {
		if root.Value == "" {
			return nil, rejectNode("empty_document", root)
		}
		return nil, rejectNode("null_root", root)
	}
	if root.Kind != yaml.MappingNode {
		return nil, rejectNode("mapping_required", root)
	}
	budget := maxYAMLNodes - 1 // The document wrapper counts as one node.
	if err := checkYAMLTree(root, 0, &budget); err != nil {
		return nil, err
	}

	var extra yaml.Node
	switch err := loader.Load(&extra); err {
	case io.EOF:
		return root, nil
	case nil:
		return nil, rejectNode("additional_document", &extra)
	default:
		return nil, redactLoadError(err, depthExceeded)
	}
}

func redactLoadError(err error, depthExceeded bool) *parseError {
	problem := &parseError{category: "malformed_yaml"}
	if depthExceeded {
		problem.category = "nesting_depth"
	}
	var load *yaml.LoadError
	if errors.As(err, &load) {
		problem.line, problem.column = load.Mark.Line, load.Mark.Column
		// The pinned alias policy exposes this fixed composer error, not a
		// typed reason. Match it without exposing any upstream message.
		if load.Stage == yaml.ComposerStage && load.Message == "alias-data: aliases are disabled" {
			problem.category = "alias_reference"
		}
	}
	return problem
}

// Count each Content node once, including mapping keys and values. Only
// collections increase depth (root mapping = 1); never follow Alias pointers.
func checkYAMLTree(node *yaml.Node, depth int, budget *int) *parseError {
	if *budget == 0 {
		return rejectNode("node_count", node)
	}
	*budget -= 1
	if err := rejectExplicitYAMLTag(node); err != nil {
		return err
	}
	switch node.Kind {
	case yaml.ScalarNode:
		switch node.Tag {
		case "!!str", "!!null", "!!bool", "!!int", "!!float", "!!timestamp", "!!merge":
			// A plain << outside key position is not a merge operation.
			return nil
		}
		return rejectNode("unsupported_tag", node)
	case yaml.AliasNode:
		return rejectNode("alias_reference", node)
	case yaml.SequenceNode, yaml.MappingNode:
		depth++
		if depth > maxYAMLDepth {
			return rejectNode("nesting_depth", node)
		}
	default:
		return rejectNode("unsupported_node", node)
	}

	if node.Kind == yaml.MappingNode {
		if node.Tag != "!!map" {
			return rejectNode("unsupported_tag", node)
		}
		return checkYAMLMapping(node, depth, budget)
	}
	if node.Tag != "!!seq" {
		return rejectNode("unsupported_tag", node)
	}
	for _, child := range node.Content {
		if err := checkYAMLTree(child, depth, budget); err != nil {
			return err
		}
	}
	return nil
}

func checkYAMLMapping(node *yaml.Node, depth int, budget *int) *parseError {
	seen := make(map[string]struct{})
	for i, child := range node.Content {
		if i%2 == 0 {
			if err := rejectExplicitYAMLTag(child); err != nil {
				return err
			}
			if child.Tag == "!!merge" {
				return rejectNode("merge_key", child)
			}
			if child.Kind != yaml.ScalarNode || child.Tag != "!!str" {
				return rejectNode("non_string_key", child)
			}
			if _, ok := seen[child.Value]; ok {
				return rejectNode("duplicate_key", child)
			}
			seen[child.Value] = struct{}{}
		}
		if err := checkYAMLTree(child, depth, budget); err != nil {
			return err
		}
	}
	return nil
}
