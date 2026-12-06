package config

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func parseConversionInput(t *testing.T, input string) *yaml.Node {
	t.Helper()
	root, err := parseYAML([]byte(input))
	if err != nil {
		t.Fatalf("test input did not reach conversion: %v", err)
	}
	return root
}

func TestConvertYAMLTree(t *testing.T) {
	root := parseConversionInput(t, `café:
  choices: [YeS, nUlL, -.5, true, No, OFF, Yes, ON, False, y, n, word]
  empty:
  nulls: [null, Null, NULL, ~]
  text: ""
  quoted: ['012', "false", '2026-03-10', "2026-03-10T12:34:56Z", 'null', '.inf']
  block: |-
    yes
  λ: "cafe\u0301 猫"
  yes: preserved
`)
	want := map[string]any{"café": map[string]any{
		"choices": []any{"YeS", "nUlL", "-.5", true, false, false, true, true, false, "y", "n", "word"},
		"empty":   nil, "nulls": []any{nil, nil, nil, nil}, "text": "",
		"quoted": []any{"012", "false", "2026-03-10", "2026-03-10T12:34:56Z", "null", ".inf"},
		"block":  "yes", "λ": "cafe\u0301 猫", "yes": "preserved",
	}}
	got, err := convertYAML(root)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("want %#v, got %#v, err=%v", want, got, err)
	}
	if root.Content[0].Line != 1 || root.Content[0].Column != 1 || root.Content[1].Content[0].Line != 2 {
		t.Fatal("conversion changed syntax-tree positions")
	}
}

func TestConvertYAMLNumbers(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  any
	}{
		{"012", json.Number("10")}, {"08", "08"}, {"0o12", "0o12"},
		{"0x12", json.Number("18")}, {"-0b10", json.Number("-2")}, {"1_024", json.Number("1024")},
		{"0x" + strings.Repeat("0", 254), json.Number("0")},
		{"0x1" + strings.Repeat("0", 106), json.Number("43322963970637732180912721627235682866194329302747133987038743447103457934462900359999600095377180907771737671271930809827721216")},
		{"18446744073709551616", json.Number("18446744073709551616")},
		{"1", json.Number("1")}, {"1.0", json.Number("1.0")},
		{".5", json.Number("0.5")}, {"1.", json.Number("1.0")}, {"1_024.5", json.Number("1024.5")},
		{"+0001.230000000000000001", json.Number("1.230000000000000001")},
		{"1e3", "1e3"}, {"1.0e3", "1.0e3"}, {"1.0e+3", json.Number("1.0e3")},
		{"1.0e-3", json.Number("1.0e-3")},
		{"1.0e+" + strings.Repeat("0", 250) + "1", json.Number("1.0e1")}, // 256 bytes
		{"1.0e+" + strings.Repeat("0", 249) + "1", json.Number("1.0e1")},
		{strings.Repeat("9", 127), json.Number(strings.Repeat("9", 127))},
		{strings.Repeat("9", 128), json.Number(strings.Repeat("9", 128))},
		{"0." + strings.Repeat("0", 126), json.Number("0." + strings.Repeat("0", 126))},
		{"0." + strings.Repeat("0", 127), json.Number("0." + strings.Repeat("0", 127))},
		{"1.0e+0999", json.Number("1.0e999")}, {"1.0e+1000", json.Number("1.0e1000")},
		{"1.0e-1000", json.Number("1.0e-1000")},
		{"'" + strings.Repeat("9", 257) + "'", strings.Repeat("9", 257)},
		{"'1:30'", "1:30"}, {"'2026-3-1'", "2026-3-1"}, {"'1.2_3'", "1.2_3"},
		{strings.Repeat("x", 257), strings.Repeat("x", 257)},
	} {
		root := parseConversionInput(t, "v: "+tc.input+"\n")
		got, err := convertYAML(root)
		if err != nil || got["v"] != tc.want {
			t.Errorf("%q: want %T(%v), got %T(%v), err=%v", tc.input, tc.want, tc.want, got["v"], got["v"], err)
		}
		if want, ok := tc.want.(json.Number); ok && err == nil {
			encoded, err := json.Marshal(got["v"])
			if err != nil || string(encoded) != string(want) {
				t.Errorf("JSON: want %s, got %s, err=%v", want, encoded, err)
			}
		}
	}
}

func TestConvertYAMLRejectsSequenceWithoutPartialResult(t *testing.T) {
	for _, tc := range []struct{ name, input, diagnostic string }{
		{"later over-limit number", "items:\n  - safe\n  - 1.0e+1001\n", "numeric_limit at 3:5"},
		{"later nested rejection", "items:\n  - safe\n  - private: .inf\n", "non_finite_number at 3:14"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := parseConversionInput(t, tc.input)
			got, err := convertYAML(root)
			if _, ok := err.(*parseError); !ok || got != nil || err.Error() != tc.diagnostic || errors.Unwrap(err) != nil {
				t.Fatalf("want no result and only %q, got non-nil=%t, err=%v", tc.diagnostic, got != nil, err)
			}
		})
	}
}

func TestConvertYAMLRejects(t *testing.T) {
	for _, tc := range []struct{ input, diagnostic string }{
		{"safe: 1\nprivate: .inf\n", "non_finite_number at 2:10"},
		{"safe: 1\nprivate: -.Inf\n", "non_finite_number at 2:10"},
		{"safe: 1\nprivate: .NaN\n", "non_finite_number at 2:10"},
		{"safe: 1\nprivate: 2026-03-10\n", "unsupported_timestamp at 2:10"},
		{"safe: 1\nprivate: 2026-3-1\n", "unsupported_timestamp at 2:10"},
		{"safe: 1\nprivate: 2026-03-10T12:34:56Z\n", "unsupported_timestamp at 2:10"},
		{"safe: 1\nprivate: 1:30\n", "unsupported_sexagesimal at 2:10"},
		{"safe: 1\nprivate: 1:30.5\n", "unsupported_sexagesimal at 2:10"},
		{"safe: 1\nprivate: 1.2_3\n", "ambiguous_number at 2:10"},
		{"safe: 1\nprivate: .2_3\n", "ambiguous_number at 2:10"},
		{"safe: 1\nprivate: 1.2_3e+2\n", "ambiguous_number at 2:10"},
		{"safe: 1\nprivate: 1.2_" + strings.Repeat("3", 127) + "\n", "ambiguous_number at 2:10"},
		{"safe: 1\nprivate: 1." + strings.Repeat("2_", 127) + "3\n", "ambiguous_number at 2:10"},
		{"safe: 1\nprivate: 0x1" + strings.Repeat("0", 107) + "\n", "numeric_limit at 2:10"},
		{"safe: 1\nprivate: 1.0e+" + strings.Repeat("0", 251) + "1\n", "numeric_limit at 2:10"},
		{"safe: 1\nprivate: " + strings.Repeat("9", 129) + "\n", "numeric_limit at 2:10"},
		{"safe: 1\nprivate: 0." + strings.Repeat("0", 128) + "\n", "numeric_limit at 2:10"},
		{"safe: 1\nprivate: 1.0e+1001\n", "numeric_limit at 2:10"},
		{"safe: 1\nprivate: 1.0e-1001\n", "numeric_limit at 2:10"},
	} {
		root := parseConversionInput(t, tc.input)
		got, err := convertYAML(root)
		if _, ok := err.(*parseError); !ok || got != nil || err.Error() != tc.diagnostic || errors.Unwrap(err) != nil {
			t.Errorf("want no result and only %q, got %#v, err=%v", tc.diagnostic, got, err)
		}
	}
}

func TestConvertYAMLDefensivelyRejectsExplicitTags(t *testing.T) {
	for _, tc := range []struct{ input, diagnostic string }{
		{"safe: 1\nprivate: !!str hidden\n", "conversion_tag at 2:10"},
		{"safe: 1\nprivate: ! hidden\n", "conversion_tag at 2:10"},
		{"safe: 1\n!!str private: hidden\n", "conversion_tag at 2:1"},
		{"safe: 1\nprivate: !!seq [hidden]\n", "conversion_tag at 2:10"},
		{"!!map {private: hidden}\n", "conversion_tag at 1:1"},
	} {
		// Bypass admission only to exercise the converter's defensive check.
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(tc.input), &doc); err != nil {
			t.Fatalf("load tagged syntax fixture: %v", err)
		}
		got, err := convertYAML(doc.Content[0])
		if _, ok := err.(*parseError); !ok || got != nil || err.Error() != tc.diagnostic || errors.Unwrap(err) != nil {
			t.Errorf("want no result and only %q, got %#v, err=%v", tc.diagnostic, got, err)
		}
	}
}
