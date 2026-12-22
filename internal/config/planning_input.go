package config

import "go.yaml.in/yaml/v4"

// MetadataKey preserves the spelling distinction needed by legacy-aware planners.
type MetadataKey struct {
	Name  string
	Plain bool
}

// PlanningInput holds the admitted configuration, metadata declaration order,
// and the absolute path expression used to open the selected file.
type PlanningInput struct {
	Value        map[string]any
	MetadataKeys []MetadataKey
	SelectedPath string
}

// LoadForPlanning uses the same admission and validation as ValidateFile.
// It returns a zero PlanningInput and a redacted diagnostic on failure.
func LoadForPlanning(explicit string, profile ...func(map[string]any) ValidationMessage) (PlanningInput, ValidationMessage) {
	file, failure := loadPublicConfigFile(explicit, profile...)
	if failure.Key != "" {
		return PlanningInput{}, failure
	}

	input := PlanningInput{Value: file.value, SelectedPath: file.selectedPath}
	// The admitted schema guarantees that document and any metadata are maps.
	metadata := mappingValue(mappingValue(file.root, "document"), "metadata")
	if metadata != nil {
		input.MetadataKeys = make([]MetadataKey, len(metadata.Content)/2)
		for i := range input.MetadataKeys {
			node := metadata.Content[2*i]
			input.MetadataKeys[i] = MetadataKey{Name: node.Value, Plain: node.Style == 0}
		}
	}
	return input, ValidationMessage{}
}

func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}
