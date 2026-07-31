package profile

import "fmt"

// SourceConfig represents the configuration of a source.
type SourceConfig struct {
	// The audio file to play when the key is pressed.
	Press *string `yaml:"press"`
	// The audio file to play when the key is released.
	Release *string `yaml:"release"`
}

// Source represents a source in a profile.
type Source struct {
	// The ID of the source.
	ID string `yaml:"id"`
	// The source configuration.
	Source any `yaml:"source"`
}

// GetSourceConfig gets the source configuration for a source.
func (s *Source) GetSourceConfig() (SourceConfig, error) {
	switch src := s.Source.(type) {
	case string:
		srcString := src
		return SourceConfig{
			Press:   &srcString,
			Release: nil,
		}, nil
	// yaml.v3 decodes mappings as map[string]any, yaml.v2 as map[any]any.
	// Both are accepted so profiles stay readable by either decoder.
	case map[string]any:
		return sourceConfigFromMap(src), nil
	case map[any]any:
		normalized := make(map[string]any, len(src))
		for key, value := range src {
			if keyString, ok := key.(string); ok {
				normalized[keyString] = value
			}
		}
		return sourceConfigFromMap(normalized), nil
	default:
		return SourceConfig{}, fmt.Errorf("invalid source type: %T", s.Source)
	}
}

// sourceConfigFromMap reads the press and release entries of a source mapping.
func sourceConfigFromMap(source map[string]any) SourceConfig {
	var (
		press   *string
		release *string
	)

	if pressStr, ok := source["press"].(string); ok {
		press = &pressStr
	}

	if releaseStr, ok := source["release"].(string); ok {
		release = &releaseStr
	}

	return SourceConfig{
		Press:   press,
		Release: release,
	}
}
