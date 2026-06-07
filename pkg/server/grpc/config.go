package grpc

import (
	"fmt"

	"pkg/config"
)

type Config struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func NewGRPCConfigFromFile(filePath string) (*Config, error) {
	c, err := config.LoadSectionFromFile[Config](filePath, "grpc_config")
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// if err := c.doEnv(); err != nil {
	// 	return nil, fmt.Errorf("NewPostgresConfigFromFile: %w", err)
	// }
	return c, nil
}

func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
