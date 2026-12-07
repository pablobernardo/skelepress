package config

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestValidatePOSIXPathOrigins(t *testing.T) {
	for _, tc := range []struct {
		name, selection, base, projectPath string
		wantBases                          posixPathOrigins
		wantChecked, wantDeclared          string
	}{
		{
			name: "relative selection from invocation directory", selection: "config.yaml",
			base: "projects/book", projectPath: "chapters/intro.md",
			wantBases:   posixPathOrigins{"/invoke/projects/book", "/invoke/projects/book"},
			wantChecked: "/invoke/projects/book/chapters/intro.md", wantDeclared: "/invoke/projects/book/chapters/intro.md",
		},
		{
			// If this name is a file link to /physical/settings.yaml, its target
			// directory must not become the project origin. No I/O is needed.
			name: "absolute effective selection", selection: "/effective/config-link.yaml",
			base: "book", projectPath: "chapters",
			wantBases:   posixPathOrigins{"/effective/book", "/effective/book"},
			wantChecked: "/effective/book/chapters", wantDeclared: "/effective/book/chapters",
		},
		{
			name: "absolute project base and project path replace their anchors", selection: "/effective/settings.yaml",
			base: "/other/link/../book", projectPath: "/assets/link/../file.md",
			wantBases:   posixPathOrigins{"/other/link/../book", "/other/link/../book"},
			wantChecked: "/assets/link/../file.md", wantDeclared: "/assets/link/../file.md",
		},
		{
			name: "parent traversal stays at each origin boundary", selection: "dir-link/../config.yaml",
			base: "base-link/../book/", projectPath: "path-link/../intro.md",
			wantBases:    posixPathOrigins{"/invoke/dir-link/../base-link/../book/", "/invoke/dir-link/../base-link/../book/"},
			wantChecked:  "/invoke/dir-link/../base-link/../book/path-link/../intro.md",
			wantDeclared: "/invoke/dir-link/../base-link/../book/path-link/../intro.md",
		},
		{
			name: "effective name skips terminal dots without collapsing parent traversal", selection: "dir-link/../config.yaml/././",
			base: "book", projectPath: "chapter.md",
			wantBases:   posixPathOrigins{"/invoke/dir-link/../book", "/invoke/dir-link/../book"},
			wantChecked: "/invoke/dir-link/../book/chapter.md", wantDeclared: "/invoke/dir-link/../book/chapter.md",
		},
		{
			name: "verbatim config plus validator and reader whitespace", selection: " config dir / settings.yaml ",
			base: "\x1c book \u00a0", projectPath: " \u2003chapter.md\x1f",
			wantBases:    posixPathOrigins{"/invoke/ config dir /book", "/invoke/ config dir /\x1c book \u00a0"},
			wantChecked:  "/invoke/ config dir /book/chapter.md",
			wantDeclared: "/invoke/ config dir /\x1c book \u00a0/ \u2003chapter.md\x1f",
		},
		{
			name: "a trimmed absolute base can still be literal relative data", selection: "/config.yaml",
			base: " /book ", projectPath: "\t /chapter.md ",
			wantBases:   posixPathOrigins{"/book", "/ /book "},
			wantChecked: "/chapter.md", wantDeclared: "/ /book /\t /chapter.md ",
		},
		{
			name: "blank optional check does not strip a reader path", selection: "configs/config.yaml",
			base: "book", projectPath: " \x1f ",
			wantBases:    posixPathOrigins{"/invoke/configs/book", "/invoke/configs/book"},
			wantDeclared: "/invoke/configs/book/ \x1f ",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := schemaFixture(t, "valid.config.yaml")
			value["project"].(map[string]any)["base_dir"] = tc.base
			before := snapshotConfig(t, value)
			got, err := validatePOSIXPathOrigins("/invoke", tc.selection, value)
			if err != nil || got != tc.wantBases {
				t.Fatalf("origins = %#v, %v; want %#v, nil", got, err, tc.wantBases)
			}
			if checked := got.checkedPath(tc.projectPath); checked != tc.wantChecked {
				t.Errorf("checked path = %q; want %q", checked, tc.wantChecked)
			}
			if declared := got.declaredPath(tc.projectPath); declared != tc.wantDeclared {
				t.Errorf("declared path = %q; want %q", declared, tc.wantDeclared)
			}
			if !reflect.DeepEqual(value, before) {
				t.Error("path origin calculation changed the configuration")
			}
		})
	}
}

func TestValidatePOSIXPathOriginsRejectsWithoutPaths(t *testing.T) {
	for _, tc := range []struct {
		name, selection string
		base            any
		tocDepth        json.Number
		category        string
		keyword, path   string
	}{
		{name: "missing required selection", base: "."},
		{name: "schema rejection", selection: "config.yaml", base: false, category: "schema_validation", keyword: "type", path: "/*/*"},
		{name: "legacy integer token rejection", selection: "config.yaml", base: ".", tocDepth: "2.0", category: "legacy_integer_token", keyword: "type", path: "/*/*"},
		{name: "semantic rejection", selection: "config.yaml", base: "\x1c\t", category: "blank_project_base", path: "/*/*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := schemaFixture(t, "valid.config.yaml")
			value["project"].(map[string]any)["base_dir"] = tc.base
			if tc.tocDepth != "" {
				value["pandoc"].(map[string]any)["toc_depth"] = tc.tocDepth
			}
			before := snapshotConfig(t, value)
			origins, err := validatePOSIXPathOrigins("/invoke", tc.selection, value)
			if origins != (posixPathOrigins{}) {
				t.Errorf("rejected configuration returned origins: %#v", origins)
			}
			if tc.selection == "" {
				if !errors.Is(err, errConfigPathRequired) || err.Error() != "config_path_required" {
					t.Fatalf("missing selection error = %v; want config_path_required", err)
				}
			} else {
				expectSchemaDiagnostic(t, err, tc.category, tc.keyword, tc.path)
			}
			if !reflect.DeepEqual(value, before) {
				t.Error("rejected configuration was changed")
			}
		})
	}
}
