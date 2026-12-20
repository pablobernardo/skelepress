package cli

import "testing"

func TestParseValidateConfigArgs(t *testing.T) {
	for _, tc := range []struct {
		name        string
		args        []string
		wantPath    string
		wantProblem *validateConfigArgProblem
	}{
		{name: "short flag preserves path", args: []string{"-c", "  a path.yaml "}, wantPath: "  a path.yaml "},
		{name: "long flag", args: []string{"--config", "config.yaml"}, wantPath: "config.yaml"},
		{name: "last flag wins", args: []string{"-c", "first.yaml", "--config", "last.yaml"}, wantPath: "last.yaml"},
		{name: "flag-like operand stays literal", args: []string{"-c", "--help"}, wantPath: "--help"},
		{name: "no flag", wantProblem: &validateConfigArgProblem{kind: "missing_config"}},
		{name: "empty last value", args: []string{"-c", "first.yaml", "--config", ""}, wantProblem: &validateConfigArgProblem{kind: "missing_config"}},
		{name: "missing value", args: []string{"--config"}, wantProblem: &validateConfigArgProblem{kind: "missing_operand", token: "--config"}},
		{name: "separator is not supported", args: []string{"--", "-c", "config.yaml"}, wantProblem: &validateConfigArgProblem{kind: "unknown_argument", token: "--"}},
		{name: "unknown token is data", args: []string{"-c", "config.yaml", "--value\nnot a diagnostic"}, wantProblem: &validateConfigArgProblem{kind: "unknown_argument", token: "--value\nnot a diagnostic"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, problem := parseValidateConfigArgs(tc.args)
			if path != tc.wantPath {
				t.Errorf("path = %q, want %q", path, tc.wantPath)
			}
			if (problem == nil) != (tc.wantProblem == nil) || problem != nil && *problem != *tc.wantProblem {
				t.Errorf("problem = %+v, want %+v", problem, tc.wantProblem)
			}
		})
	}
}
