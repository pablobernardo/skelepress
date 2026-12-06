package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestYAMLDocument(t *testing.T) {
	fixture, err := os.ReadFile("../../tests/fixtures/valid.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, input string
	}{
		{"fixture", string(fixture)},
		{"empty mapping", "{}"},
		{"unicode UTF-8", "name: café 猫"},
		{"UTF-8 BOM", "\ufeffname: café 猫"},
		{"inert anchor", "name: &unused value"},
		{"quoted merge key", "\"<<\": value"},
		{"merge spelling as a value", "name: <<"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			node, err := parseYAML([]byte(tt.input))
			if err != nil || node == nil || node.Kind != yaml.MappingNode {
				t.Fatalf("want mapping tree, got non-nil=%t, err=%v", node != nil, err)
			}
			if strings.Contains(tt.name, "UTF-8") && node.Content[1].Value != "café 猫" {
				t.Fatal("Unicode value changed")
			}
			if tt.name == "inert anchor" && node.Content[1].Anchor != "unused" {
				t.Fatal("anchor was lost")
			}
		})
	}
}

func TestYAMLScalarSyntaxIsPreserved(t *testing.T) {
	node, err := parseYAML([]byte("values: [01, 1.0, yes, 2026-03-10, null, '1']"))
	if err != nil || node == nil {
		t.Fatalf("want mapping tree: %v", err)
	}
	values := node.Content[1].Content
	want := []string{"01", "1.0", "yes", "2026-03-10", "null", "1"}
	if len(values) != len(want) {
		t.Fatal("wrong number of scalar nodes")
	}
	for i, value := range values {
		if value.Kind != yaml.ScalarNode || value.Value != want[i] {
			t.Errorf("scalar %d was converted", i)
		}
	}
	if values[0].Tag == values[1].Tag || values[5].Style&yaml.SingleQuotedStyle == 0 {
		t.Fatal("numeric tag or quoted style was lost")
	}
}

func TestYAMLRejections(t *testing.T) {
	for _, tt := range []struct {
		name, input, category string
		line, column          int
	}{
		{"malformed YAML", "hidden: [value", "malformed_yaml", 2, 1},
		{"empty input", "# comment\n", "empty_document", 0, 0},
		{"empty explicit document", "---\n", "empty_document", 2, 1},
		{"null root", "null", "null_root", 1, 1},
		{"sequence root", "[a, b]", "mapping_required", 1, 1},
		{"additional document", "first: 1\n---\nsecond: 2", "additional_document", 2, 1},
		{"duplicate key", "hidden: first\n\"hidden\": last", "duplicate_key", 2, 1},
		{"nested duplicate", "parent:\n  hidden: first\n  hidden: last", "duplicate_key", 3, 3},
		{"integer key", "42: hidden", "non_string_key", 1, 1},
		{"complex key", "? [hidden]\n: value", "non_string_key", 1, 3},
		{"alias reference", "first: &hidden value\nsecond: *hidden", "alias_reference", 2, 9},
		{"unknown alias", "name: *hidden", "alias_reference", 1, 7},
		{"semantic merge key", "<<: {hidden: value}", "merge_key", 1, 1},
		{"missing tag URI", "hidden: !<> value", "malformed_yaml", 1, 11},
		{"undefined tag handle", "hidden: !missing!str value", "malformed_yaml", 1, 9},
		{"malformed UTF-8", "hidden: \xff", "invalid_utf8", 0, 0},
		{"UTF-16 is not UTF-8", "\xff\xfex\x00:\x00 \x001\x00", "invalid_utf8", 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkYAMLRejection(t, tt.input, tt.category, tt.line, tt.column)
		})
	}
}

func TestYAMLExplicitTagsRejected(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		line, col   int
	}{
		{"standard string", "name: !!str hidden", 1, 7},
		{"standard integer", "name: !!int \"01\"", 1, 7},
		{"canonical URI", "name: !<tag:yaml.org,2002:str> hidden", 1, 7},
		{"verbatim shorthand lookalike", "name: !<!!str> hidden", 1, 7},
		{"custom scalar", "name: !hidden value", 1, 7},
		{"unsupported built-in tag", "name: !!binary aGlkZGVu", 1, 7},
		{"bare non-specific", "name: ! hidden", 1, 7},
		{"invalid verbatim non-specific", "name: !<!> hidden", 1, 7},
		{"escaped standard URI", "name: !<tag:yaml.org,2002:%73tr> hidden", 1, 7},
		{"escaped non-specific", "name: !<%21> hidden", 1, 7},
		{"named handle", "%TAG !s! tag:yaml.org,2002:\n---\nname: !s!str hidden", 3, 7},
		{"overridden handle", "%TAG !! tag:example.test,2026:\n---\nname: !!str hidden", 3, 7},
		{"explicit merge key", "!!merge '<<': {hidden: value}", 1, 1},
		{"explicit string merge key", "!!str <<: value", 1, 1},
		{"tagged non-string key", "!!int 42: hidden", 1, 1},
		{"bare tag on key", "? ! hidden\n: value", 1, 3},
		{"tagged duplicate key", "name: safe\n!!str name: hidden", 2, 1},
		{"standard root mapping", "!!map {name: hidden}", 1, 1},
		{"custom root mapping", "!hidden {name: hidden}", 1, 1},
		{"bare tag on root", "! {! name: ! 42, items: ! []}", 1, 1},
		{"null root before null handling", "!!null", 1, 1},
		{"nested mapping", "parent: [safe, !!map {name: hidden}]", 1, 16},
		{"nested custom-tagged sequence", "parent:\n  items: !local [synthetic-value]\n", 2, 10},
		{"nested bare-tagged sequence", "parent: {items: ! []}", 1, 17},
		{"empty tagged scalar", "name: !!str\n", 1, 7},
		{"anchor before tag", "name: &hidden !!str value", 1, 7},
		{"tag before anchor", "name: !!str &hidden value", 1, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkYAMLRejection(t, tc.input, "explicit_tag_not_allowed", tc.line, tc.col)
		})
	}
}

func TestYAMLLiteralExclamationsAndUnusedDirective(t *testing.T) {
	input := "%TAG !! tag:example.test,2026:\n---\nplain: hello !world\nquoted: \"!<!>\"\n"
	root, err := parseYAML([]byte(input))
	if err != nil || root == nil || root.Kind != yaml.MappingNode || len(root.Content) != 4 {
		t.Fatalf("want untagged mapping with two entries, got %v, err=%v", root, err)
	}
	if root.Content[0].Value != "plain" || root.Content[1].Value != "hello !world" ||
		root.Content[2].Value != "quoted" || root.Content[3].Value != "!<!>" {
		t.Fatal("literal exclamation marks were not preserved")
	}
}

func TestYAMLLimits(t *testing.T) {
	cases := []struct {
		category string
		max      int
		input    func(int) string
	}{
		{"input_size", 1 << 20, func(n int) string {
			return "name: value\n#" + strings.Repeat("x", n-len("name: value\n#"))
		}},
		{"nesting_depth", 64, func(n int) string {
			return "{root: " + strings.Repeat("[", n-1) + "0" + strings.Repeat("]", n-1) + "}"
		}},
		{"nesting_depth", 64, func(n int) string {
			var input strings.Builder
			for i := range n {
				input.WriteString(strings.Repeat(" ", i))
				input.WriteString("node:")

				if i < n-1 {
					input.WriteByte('\n')
				}
			}
			return input.String() + " leaf\n"
		}},
		{"nesting_depth", 64, func(n int) string {
			return "root:\n  child: " + strings.Repeat("[", n-2) + "0" + strings.Repeat("]", n-2)
		}},
		{"node_count", 50_000, func(n int) string {
			// Document, mapping, key and sequence account for four nodes.
			return "items: [" + strings.Repeat("0,", n-4) + "]"
		}},
	}
	for i, tt := range cases {
		for _, delta := range []int{-1, 0, 1} {
			t.Run(fmt.Sprintf("%s/%d/%+d", tt.category, i, delta), func(t *testing.T) {
				input := tt.input(tt.max + delta)
				if delta <= 0 {
					if node, err := parseYAML([]byte(input)); node == nil || err != nil {
						t.Fatalf("want valid tree at size %d: %v", tt.max+delta, err)
					}
					return
				}
				line, column := -1, -1 // A safe positive position, except for the byte limit.
				if tt.category == "input_size" {
					line, column = 0, 0
				}
				checkYAMLRejection(t, input, tt.category, line, column)
			})
		}
	}
}

func TestYAMLScannerRejectsDepthBeforeComposition(t *testing.T) {
	// The flow collection never closes, so a post-compose check alone would
	// report malformed YAML instead of reaching a tree depth check.
	input := "{root: " + strings.Repeat("[", 64)
	checkYAMLRejection(t, input, "nesting_depth", -1, -1)
	var block strings.Builder
	for i := range 65 {
		fmt.Fprintf(&block, "%snode:\n", strings.Repeat(" ", i))
	}
	checkYAMLRejection(t, block.String()+"unfinished: [", "nesting_depth", -1, -1)
}

func checkYAMLRejection(t *testing.T, input, category string, line, column int) {
	t.Helper()
	node, err := parseYAML([]byte(input))
	var problem *parseError
	if node != nil || !errors.As(err, &problem) {
		t.Fatalf("want %s and no tree, got non-nil=%t, err=%v", category, node != nil, err)
	}
	if line == -1 {
		if problem.line <= 0 || problem.column <= 0 {
			t.Fatalf("want positive line and column: %v", err)
		}
		line, column = problem.line, problem.column
	}
	want := category
	if line > 0 {
		want = fmt.Sprintf("%s at %d:%d", category, line, column)
	}
	if problem.category != category || problem.line != line || problem.column != column ||
		err.Error() != want || errors.Unwrap(err) != nil {
		t.Errorf("want only safe diagnostic %q, got %q", want, err)
	}
}
