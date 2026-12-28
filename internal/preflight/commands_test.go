package preflight

import (
	"slices"
	"testing"
)

func TestCommandRequirementsEngine(t *testing.T) {
	const invalid = "preflight.error.invalid_pdf_engine"
	engine := map[string]any{"pdf_engine": " xelatex "}
	wrong := map[string]any{"pdf_engine": 42}
	helper := commandRequirement{name: "helper"}
	pandoc := commandRequirement{name: "pandoc"}
	tex := commandRequirement{name: "xelatex"}
	explicit := []commandRequirement{helper, pandoc, helper, tex, pandoc, tex}
	pdf := []commandRequirement{helper, {"pandoc", true, false}, helper, {"xelatex", true, true}}

	for _, tc := range []struct {
		name    string
		formats []any
		pandoc  any
		want    []commandRequirement
		key     string
	}{
		{"EPUB without pandoc", []any{"epub"}, nil, explicit, ""},
		{"HTML without pandoc", []any{"html"}, nil, explicit, ""},
		{"non-PDF without engine", []any{"html", "epub"}, map[string]any{}, explicit, ""},
		{"non-PDF ignores engine type", []any{"epub"}, wrong, explicit, ""},
		{"PDF without pandoc", []any{"pdf"}, nil, nil, invalid},
		{"PDF wrong section type", []any{"pdf"}, false, nil, invalid},
		{"PDF without engine", []any{"pdf"}, map[string]any{}, nil, invalid},
		{"PDF wrong engine type", []any{"pdf"}, wrong, nil, invalid},
		{"default PDF", nil, engine, pdf, ""},
		{"explicit PDF", []any{"pdf"}, engine, pdf, ""},
		{"mixed PDF", []any{"html", "pdf"}, engine, pdf, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := map[string]any{}
			if tc.formats != nil {
				output["formats"] = tc.formats
			}
			config := map[string]any{
				"output": output,
				"runtime": map[string]any{
					"strict":            false,
					"required_commands": []any{"helper", "pandoc", "helper", "xelatex", "pandoc", "xelatex"},
				},
			}
			if tc.pandoc != nil {
				config["pandoc"] = tc.pandoc
			}
			got, key := commandRequirements(config)
			if key != tc.key || !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, %q; want %v, %q", got, key, tc.want, tc.key)
			}
		})
	}
}
