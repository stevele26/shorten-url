package config

import (
	"errors"

	"github.com/google/uuid"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	ServiceName string `required:"true" envconfig:"service_name"`
	InstanceID  string `envconfig:"instance_id"`
	Port        string `default:"8080" envconfig:"port"`
}

// Load parses environment variables into a Config struct and ensures a unique InstanceID is set.
func Load() (*Config, error) {
	c := Config{}
	if err := envconfig.Process("", &c); err != nil {
		return nil, err
	}

	if c.ServiceName == "" {
		return nil, errors.New("service name cannot be empty")
	}

	if c.InstanceID == "" {
		id := uuid.New()
		c.InstanceID = id.String()
	}

	if c.Port == "" {
		c.Port = "8080"
	}

	return &c, nil
}
