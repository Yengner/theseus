package fingerprint

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

// Config is the contents of theseus.yaml.
type Config struct {
	App      string             `yaml:"app"`
	Ship     ShipRules          `yaml:"ship"`    // what GitHub must say before a commit ships
	Aliases  map[string]string  `yaml:"aliases"` // import prefix -> folder, like "@/" -> "src/"
	Features map[string]Feature `yaml:"features"`
	Health   string             `yaml:"health"` // a page that answers 200 when the app works
	Build    Settings           `yaml:"build"`  // what the image needs while it's being built
	Run      Settings           `yaml:"run"`    // what the app needs while it runs
	Lanes    LaneRules          `yaml:"lanes"`  // which files need more testing, or none
}

// LaneRules lists files like "docs/", "*.md" or "worker/schema.sql".
type LaneRules struct {
	NoShip  []string `yaml:"no_ship"` // never runs, so it never ships
	Careful []string `yaml:"careful"` // always gets every test
}

// Settings are values to take out of an env file.
type Settings struct {
	EnvFile string   `yaml:"env_file"` // where the values are, like .env.local
	Args    []string `yaml:"args"`     // the names to use, and nothing else
}

// ShipRules says which commits may go in front of users.
type ShipRules struct {
	Branch string `yaml:"branch"` // the commit must be on this branch on GitHub, like main
	Check  string `yaml:"check"`  // and this GitHub check must have passed on it
}

// Feature is one part of the app.
type Feature struct {
	// Entry lists where the feature starts. A path ending in "/" means the whole folder.
	Entry []string `yaml:"entry"`
	// Shared means other features depend on it, so only a person may switch it.
	Shared bool `yaml:"shared"`
	// Try lists real addresses to visit before a release, for pages like /games/[id].
	Try []string `yaml:"try"`
}

// LoadConfig reads theseus.yaml.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseConfig(path, data)
}

// ParseConfig reads the text of a theseus.yaml. Problems start with path.
func ParseConfig(path string, data []byte) (*Config, error) {
	var c Config
	// Strict rejects unknown fields, so a typo is an error instead of being ignored.
	if err := yaml.UnmarshalWithOptions(data, &c, yaml.Strict()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if c.Health == "" {
		c.Health = "/login"
	}
	if !strings.HasPrefix(c.Health, "/") {
		return nil, fmt.Errorf("%s: health must start with /, like /login", path)
	}
	if (c.Ship.Branch == "") != (c.Ship.Check == "") {
		return nil, fmt.Errorf("%s: ship needs both a branch and a check", path)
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
