package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "kforwardctl.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestLoad_AppliesDefaults(t *testing.T) {
	path := writeTempConfig(t, `
forwards:
  - name: api
    namespace: default
    resource: svc/api
    localPort: 8080
    port: 80
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Restart.InitialDelayMs != 500 {
		t.Errorf("InitialDelayMs default = %d, want 500", cfg.Restart.InitialDelayMs)
	}
	if cfg.Restart.MaxDelayMs != 10000 {
		t.Errorf("MaxDelayMs default = %d, want 10000", cfg.Restart.MaxDelayMs)
	}
	if cfg.Restart.HealthCheckIntervalMs != 5000 {
		t.Errorf("HealthCheckIntervalMs default = %d, want 5000", cfg.Restart.HealthCheckIntervalMs)
	}
	if cfg.Restart.UnhealthyThreshold != 3 {
		t.Errorf("UnhealthyThreshold default = %d, want 3", cfg.Restart.UnhealthyThreshold)
	}
	if got := cfg.Forwards[0].LocalAddress; got != "127.0.0.1" {
		t.Errorf("LocalAddress default = %q, want 127.0.0.1", got)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     File
		wantErr bool
	}{
		{
			name:    "no forwards",
			cfg:     File{},
			wantErr: true,
		},
		{
			name: "missing name",
			cfg: File{Forwards: []Forward{
				{Namespace: "default", Resource: "svc/x", LocalPort: 1, Port: 1},
			}},
			wantErr: true,
		},
		{
			name: "duplicate name",
			cfg: File{Forwards: []Forward{
				{Name: "a", Namespace: "default", Resource: "svc/x", LocalPort: 1, Port: 1, LocalAddress: "127.0.0.1"},
				{Name: "a", Namespace: "default", Resource: "svc/y", LocalPort: 2, Port: 2, LocalAddress: "127.0.0.1"},
			}},
			wantErr: true,
		},
		{
			name: "duplicate bind",
			cfg: File{Forwards: []Forward{
				{Name: "a", Namespace: "default", Resource: "svc/x", LocalPort: 1, Port: 1, LocalAddress: "127.0.0.1"},
				{Name: "b", Namespace: "default", Resource: "svc/y", LocalPort: 1, Port: 1, LocalAddress: "127.0.0.1"},
			}},
			wantErr: true,
		},
		{
			name: "port out of range",
			cfg: File{Forwards: []Forward{
				{Name: "a", Namespace: "default", Resource: "svc/x", LocalPort: 0, Port: 1, LocalAddress: "127.0.0.1"},
			}},
			wantErr: true,
		},
		{
			name: "valid",
			cfg: File{Forwards: []Forward{
				{Name: "a", Namespace: "default", Resource: "svc/x", LocalPort: 1, Port: 1, LocalAddress: "127.0.0.1"},
			}},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestEffectiveKubeContext(t *testing.T) {
	if got := (Forward{KubeContext: "local"}).EffectiveKubeContext("global"); got != "local" {
		t.Errorf("EffectiveKubeContext = %q, want local", got)
	}
	if got := (Forward{}).EffectiveKubeContext("global"); got != "global" {
		t.Errorf("EffectiveKubeContext = %q, want global", got)
	}
}
