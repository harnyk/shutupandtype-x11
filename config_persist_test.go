package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetConfigKeyInFile_updatesOnlyThatKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	orig := "# my settings\nopenai_api_key: sk-x # secret\nsmart_mode: false\ntimeout: \"90s\"\n"
	if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setConfigKeyInFile(path, "smart_mode", true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	want := "# my settings\nopenai_api_key: sk-x # secret\nsmart_mode: true\ntimeout: \"90s\"\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetConfigKeyInFile_appendsMissingKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("timeout: 90s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setConfigKeyInFile(path, "screen_context", true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "timeout: 90s\nscreen_context: true\n" {
		t.Fatalf("got %q", got)
	}
}

func TestSetConfigKeyInFile_createsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := setConfigKeyInFile(path, "smart_mode", true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if strings.TrimSpace(string(got)) != "smart_mode: true" {
		t.Fatalf("got %q", got)
	}
}

func TestSetConfigKeyInFile_keepsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles-config.yaml")
	link := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(target, []byte("timeout: 90s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := setConfigKeyInFile(link, "smart_mode", true); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink replaced: %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "timeout: 90s\nsmart_mode: true\n" {
		t.Fatalf("target got %q", got)
	}
}
