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

func TestSearchPaths(t *testing.T) {
	got := SearchPaths("/xdg", "/home/u")
	want := []string{".kforwardctl.yaml", filepath.Join("/xdg", "kforwardctl", "config.yaml")}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("SearchPaths with XDG = %v, want %v", got, want)
	}

	got = SearchPaths("", "/home/u")
	if want := filepath.Join("/home/u", ".config", "kforwardctl", "config.yaml"); len(got) != 2 || got[1] != want {
		t.Fatalf("SearchPaths with home = %v, want second entry %s", got, want)
	}

	if got = SearchPaths("", ""); len(got) != 1 {
		t.Fatalf("SearchPaths without dirs = %v, want only local path", got)
	}
}

func TestResolve(t *testing.T) {
	first := writeTempConfig(t, "forwards: []\n")
	second := writeTempConfig(t, "forwards: []\n")
	missing := filepath.Join(t.TempDir(), "missing.yaml")

	got, err := Resolve("explicit.yaml", []string{first})
	if err != nil || got != "explicit.yaml" {
		t.Fatalf("explicit path: got %q, err %v", got, err)
	}

	got, err = Resolve("", []string{missing, first, second})
	if err != nil || got != first {
		t.Fatalf("first existing: got %q, err %v, want %q", got, err, first)
	}

	if _, err = Resolve("", []string{missing}); err == nil {
		t.Fatal("expected error when no candidate exists")
	}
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
