package config

import (
	"path/filepath"
	"testing"
)

func TestNewPlaceholderReplacer(t *testing.T) {
	cfg := &Config{basePath: filepath.FromSlash("D:/repo/proj"), cfgDir: filepath.FromSlash("D:/repo/proj/cfg")}

	r := NewPlaceholderReplacer(cfg)

	got := r.Replace("${base-path}/pkg/a.go")
	want := "D:/repo/proj/pkg/a.go"
	if got != want {
		t.Fatalf("base-path: got %q want %q", got, want)
	}

	got = r.Replace("${config-path}/rules.yml")
	want = "D:/repo/proj/cfg/rules.yml"
	if got != want {
		t.Fatalf("config-path: got %q want %q", got, want)
	}
}
