package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/rnk/ai-tools/internal/pathutil"
)

// Config holds validated runtime configuration for doc-serve-mcp.
type Config struct {
	Documents       []string
	RefreshInterval time.Duration
}

type rawConfig struct {
	Documents       []string `yaml:"documents"`
	RefreshInterval int      `yaml:"refreshInterval"`
}

// Load reads and validates configuration from a YAML file.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	var raw rawConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	cfg := Config{
		Documents:       raw.Documents,
		RefreshInterval: time.Duration(raw.RefreshInterval) * time.Second,
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) validate() error {
	if c.RefreshInterval <= 0 {
		return fmt.Errorf("refreshInterval must be greater than 0, got %d", int(c.RefreshInterval/time.Second))
	}

	if len(c.Documents) == 0 {
		return errors.New("documents must contain at least one path")
	}

	for _, doc := range c.Documents {
		if strings.TrimSpace(doc) == "" {
			return errors.New("documents must not contain empty paths")
		}

		path, err := expandPath(doc)
		if err != nil {
			return fmt.Errorf("document %q: %w", doc, err)
		}

		info, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("document %q: file does not exist", doc)
			}
			return fmt.Errorf("document %q: %w", doc, err)
		}

		if info.IsDir() {
			return fmt.Errorf("document %q: path is a directory, expected a file", doc)
		}
	}

	return nil
}

func expandPath(path string) (string, error) {
	return pathutil.Clean(path)
}
