package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMigrate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(config, "xapi-usecase", "token.json")
	dir := filepath.Join(home, ".config", "yororaji", "xapi-usecase")
	target := filepath.Join(dir, "token.json")
	if err := migrate(); err == nil {
		t.Fatal("missing source should fail")
	}

	if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
		t.Fatal(err)
	}
	data := []byte("{ \"fixture\": true }\r\n")
	if err := os.WriteFile(source, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := migrate(); err != nil {
			t.Fatal(err)
		}
		for path, mode := range map[string]os.FileMode{dir: 0o700, target: 0o600} {
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != mode {
				t.Fatalf("expected mode %o at %s, got %v (%v)", mode, path, info, err)
			}
		}
		checkBytes(t, target, data)
		if _, err := os.Lstat(source); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("legacy token remains after move: %v", err)
		}
	}

	// An interrupted move can leave both names in place.
	if err := os.WriteFile(source, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migrate(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(source); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("identical legacy token remains")
	}
	checkBytes(t, target, data)
	if err := os.WriteFile(source, data, 0o600); err != nil {
		t.Fatal(err)
	}

	newer := []byte("refreshed")
	if err := os.WriteFile(target, newer, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migrate(); err == nil {
		t.Fatal("different target should fail")
	}
	checkBytes(t, source, data)
	checkBytes(t, target, newer)
}

func checkBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("unexpected file contents at %s (read error %v)", path, err)
	}
}

func TestMigrateSameLocation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux resolves the old location through XDG_CONFIG_HOME")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(home, ".config", "yororaji")
	dir := filepath.Join(config, "xapi-usecase")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "token.json")
	data := []byte("same location")
	if err := os.WriteFile(target, data, 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(home, "alias")
	if err := os.Symlink(config, alias); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{config, alias} {
		t.Setenv("XDG_CONFIG_HOME", path)
		if err := migrate(); err != nil {
			t.Fatal(err)
		}
		checkBytes(t, target, data)
	}
}
