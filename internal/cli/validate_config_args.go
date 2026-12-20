package cli

// validateConfigArgProblem keeps parser facts separate from public wording.
// The token is argument data, not text ready for terminal output.
type validateConfigArgProblem struct {
	kind  string
	token string
}

// parseValidateConfigArgs prepares validate-config arguments without routing
// the command or selecting, opening, or normalizing the configuration path.
func parseValidateConfigArgs(args []string) (string, *validateConfigArgProblem) {
	var path string
	for i := 0; i < len(args); i += 2 {
		flag := args[i]
		if flag != "-c" && flag != "--config" {
			return "", &validateConfigArgProblem{kind: "unknown_argument", token: flag}
		}
		if i+1 == len(args) {
			return "", &validateConfigArgProblem{kind: "missing_operand", token: flag}
		}
		path = args[i+1]
	}
	if path == "" {
		return "", &validateConfigArgProblem{kind: "missing_config"}
	}
	return path, nil
}
