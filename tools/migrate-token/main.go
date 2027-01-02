package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yororaji/xapi-usecase/internal/tokenstore"
)

func main() {
	if err := migrate(); err != nil {
		fmt.Fprintln(os.Stderr, "Cannot migrate OAuth token:", err)
		os.Exit(1)
	}
	fmt.Println("OAuth token is in the default location.")
}

func migrate() error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	target, err := tokenstore.DefaultPath()
	if err != nil {
		return err
	}
	source := filepath.Join(config, "xapi-usecase", "token.json")
	data, err := readToken(source)
	if errors.Is(err, os.ErrNotExist) {
		_, err = readToken(target)
		return err
	}
	if err != nil {
		return err
	}

	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("destination directory must not be a symlink")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}

	current, err := readToken(target)
	if errors.Is(err, os.ErrNotExist) {
		if err := publish(target, data); err != nil {
			return err
		}
		current, err = readToken(target)
	}
	if err != nil {
		return err
	}
	if !bytes.Equal(current, data) {
		return errors.New("destination contains a different token; both files left intact")
	}
	if err := os.Chmod(target, 0o600); err != nil {
		return err
	}

	// Both names are token.json. XDG_CONFIG_HOME may alias the new directory.
	oldDir, err := os.Stat(filepath.Dir(source))
	if err != nil {
		return err
	}
	if os.SameFile(oldDir, info) {
		return nil
	}
	latest, err := readToken(source)
	if err != nil {
		return err
	}
	if !bytes.Equal(latest, data) {
		return errors.New("source changed during migration; both files retained")
	}
	return os.Remove(source)
}

// Stage on the destination filesystem so the final link never crosses devices
// or overwrites a concurrent login.
func publish(target string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(target), ".token-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Link(file.Name(), target)
}

func readToken(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular token file")
	}
	return os.ReadFile(path)
}
