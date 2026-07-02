package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// File represents the YAML configuration loaded from disk. It contains all
// settings that are not suitable as CLI flags (notably the list of forwards).
type File struct {
	KubeContext string        `yaml:"kubeContext"`
	Restart     RestartConfig `yaml:"restart"`
	Forwards    []Forward     `yaml:"forwards"`
}

// RestartConfig configures the supervisor's restart and health-check behaviour.
type RestartConfig struct {
	InitialDelayMs        int `yaml:"initialDelayMs"`
	MaxDelayMs            int `yaml:"maxDelayMs"`
	HealthCheckIntervalMs int `yaml:"healthCheckIntervalMs"`
	UnhealthyThreshold    int `yaml:"unhealthyThreshold"`
}

// Forward represents a single kubectl port-forward to supervise.
type Forward struct {
	Name         string `yaml:"name"`
	KubeContext  string `yaml:"kubeContext"`
	Namespace    string `yaml:"namespace"`
	Resource     string `yaml:"resource"`
	LocalAddress string `yaml:"localAddress"`
	LocalPort    int    `yaml:"localPort"`
	Port         int    `yaml:"port"`
}

// Load reads the YAML config file at path and applies defaults.
func Load(path string) (File, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path is an explicit user-supplied CLI flag (--config), not attacker-controlled input.
	if err != nil {
		return File{}, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg File
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return File{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	cfg.applyDefaults()
	return cfg, nil
}

func (c *File) applyDefaults() {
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

// Validate ensures the configuration is internally consistent.
func (c File) Validate() error {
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

// InitialDelay returns the initial restart back-off duration.
func (c File) InitialDelay() time.Duration {
	return time.Duration(c.Restart.InitialDelayMs) * time.Millisecond
}

// MaxDelay returns the upper bound for the restart back-off duration.
func (c File) MaxDelay() time.Duration {
	return time.Duration(c.Restart.MaxDelayMs) * time.Millisecond
}

// HealthCheckInterval returns the interval between TCP health checks.
func (c File) HealthCheckInterval() time.Duration {
	return time.Duration(c.Restart.HealthCheckIntervalMs) * time.Millisecond
}

// EffectiveKubeContext returns the per-forward kube context if set, otherwise
// falls back to the supplied global context.
func (f Forward) EffectiveKubeContext(globalContext string) string {
	if f.KubeContext != "" {
		return f.KubeContext
	}
	return globalContext
}
