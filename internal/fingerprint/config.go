package fingerprint

import (
	"errors"
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

// Config is the contents of theseus.yaml.
type Config struct {
	App      string             `yaml:"app"`
	Aliases  map[string]string  `yaml:"aliases"` // import prefix -> folder, like "@/" -> "src/"
	Features map[string]Feature `yaml:"features"`
	Build    Build              `yaml:"build"`
}

// Build says which settings the image needs while it's being built.
type Build struct {
	EnvFile string   `yaml:"env_file"` // where the values are, like .env.local
	Args    []string `yaml:"args"`     // the names to use, and nothing else
}

// Feature is one part of the app.
type Feature struct {
	// Entry lists where the feature starts. A path ending in "/" means the whole folder.
	Entry []string `yaml:"entry"`
	// Shared means other features depend on it, so only a person may switch it.
	Shared bool `yaml:"shared"`
}

// LoadConfig reads theseus.yaml.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	// Strict rejects unknown fields, so a typo is an error instead of being ignored.
	if err := yaml.UnmarshalWithOptions(data, &c, yaml.Strict()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(c.Features) == 0 {
		return nil, errors.New(path + ": no features listed")
	}
	for name, f := range c.Features {
		if len(f.Entry) == 0 {
			return nil, fmt.Errorf("%s: feature %s has no entry", path, name)
		}
	}
	return &c, nil
}
