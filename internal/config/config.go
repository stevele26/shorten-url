package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/kelseyhightower/envconfig"
)

const defaultPort = "8080"

var ErrEmptyServiceName = errors.New("config: service name cannot be empty")

type Config struct {
	ServiceName string `required:"true" envconfig:"service_name"`
	InstanceID  string `envconfig:"instance_id"`
	Port        string `default:"8080" envconfig:"port"`
}

// Load parses environment variables into a Config struct and ensures a unique InstanceID is set.
func Load() (*Config, error) {
	c := Config{}
	if err := envconfig.Process("", &c); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	c.ServiceName = strings.TrimSpace(c.ServiceName)
	if c.ServiceName == "" {
		return nil, ErrEmptyServiceName
	}

	if c.InstanceID == "" {
		c.InstanceID = uuid.NewString()
	}

	if c.Port == "" {
		c.Port = defaultPort
	}

	return &c, nil
}
