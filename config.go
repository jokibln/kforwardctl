package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	KubeContext string        `yaml:"kubeContext"`
	Restart     RestartConfig `yaml:"restart"`
	Forwards    []Forward     `yaml:"forwards"`
}

type RestartConfig struct {
	InitialDelayMs        int `yaml:"initialDelayMs"`
	MaxDelayMs            int `yaml:"maxDelayMs"`
	HealthCheckIntervalMs int `yaml:"healthCheckIntervalMs"`
	UnhealthyThreshold    int `yaml:"unhealthyThreshold"`
}

type Forward struct {
	Name         string `yaml:"name"`
	KubeContext  string `yaml:"kubeContext"`
	Namespace    string `yaml:"namespace"`
	Resource     string `yaml:"resource"`
	LocalAddress string `yaml:"localAddress"`
	LocalPort    int    `yaml:"localPort"`
	Port         int    `yaml:"port"`
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	cfg.applyDefaults()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Restart.InitialDelayMs <= 0 {
		c.Restart.InitialDelayMs = 500
	}
	if c.Restart.MaxDelayMs <= 0 {
		c.Restart.MaxDelayMs = 10000
	}
	if c.Restart.HealthCheckIntervalMs <= 0 {
		c.Restart.HealthCheckIntervalMs = 5000
	}
	if c.Restart.UnhealthyThreshold <= 0 {
		c.Restart.UnhealthyThreshold = 3
	}
	for i := range c.Forwards {
		if c.Forwards[i].LocalAddress == "" {
			c.Forwards[i].LocalAddress = "127.0.0.1"
		}
	}
}

func (c Config) Validate() error {
	if len(c.Forwards) == 0 {
		return errors.New("at least one forward must be configured")
	}

	seenNames := map[string]bool{}
	seenPorts := map[string]bool{}

	for i, f := range c.Forwards {
		prefix := fmt.Sprintf("forwards[%d]", i)
		if f.Name == "" {
			return fmt.Errorf("%s.name is required", prefix)
		}
		if seenNames[f.Name] {
			return fmt.Errorf("duplicate forward name: %s", f.Name)
		}
		seenNames[f.Name] = true

		if f.Namespace == "" {
			return fmt.Errorf("%s.namespace is required", prefix)
		}
		if f.Resource == "" {
			return fmt.Errorf("%s.resource is required", prefix)
		}
		if f.LocalPort <= 0 || f.LocalPort > 65535 {
			return fmt.Errorf("%s.localPort must be between 1 and 65535", prefix)
		}
		if f.Port <= 0 || f.Port > 65535 {
			return fmt.Errorf("%s.port must be between 1 and 65535", prefix)
		}

		localBind := fmt.Sprintf("%s:%d", f.LocalAddress, f.LocalPort)
		if seenPorts[localBind] {
			return fmt.Errorf("duplicate local bind address: %s", localBind)
		}
		seenPorts[localBind] = true
	}

	return nil
}

func (c Config) InitialDelay() time.Duration {
	return time.Duration(c.Restart.InitialDelayMs) * time.Millisecond
}

func (c Config) MaxDelay() time.Duration {
	return time.Duration(c.Restart.MaxDelayMs) * time.Millisecond
}

func (c Config) HealthCheckInterval() time.Duration {
	return time.Duration(c.Restart.HealthCheckIntervalMs) * time.Millisecond
}

func (f Forward) EffectiveKubeContext(globalContext string) string {
	if f.KubeContext != "" {
		return f.KubeContext
	}
	return globalContext
}
