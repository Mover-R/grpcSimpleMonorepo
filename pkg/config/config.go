package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadConfigFromFile(path string, out any) error {
	c, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Failed to config load from file: %v", err)
	}
	if err := yaml.Unmarshal(c, out); err != nil {
		return fmt.Errorf("Failed to config unmarshal: %v", err)
	}

	return nil
}

func LoadSectionFromFile[T any](filePath string, section string) (*T, error) {
	rawConfig, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var root map[string]yaml.Node
	if err := yaml.Unmarshal(rawConfig, &root); err != nil {
		return nil, fmt.Errorf("unmarshal root config: %w", err)
	}

	node, ok := root[section]
	if !ok {
		return nil, fmt.Errorf("section %q not found in config", section)
	}

	var cfg T
	if err := node.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal section %q: %w", section, err)
	}

	return &cfg, nil
}
