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
	message, err := migrate()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot migrate OAuth token:", err)
		os.Exit(1)
	}
	fmt.Println(message)
}

func migrate() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("check HOME and XDG_CONFIG_HOME: %w", err)
	}
	target, err := tokenstore.DefaultPath()
	if err != nil {
		return "", fmt.Errorf("check HOME: %w", err)
	}
	source := filepath.Join(config, "xapi-usecase", "token.json")
	data, err := readToken(source)
	if errors.Is(err, os.ErrNotExist) {
		_, err = readToken(target)
		if errors.Is(err, os.ErrNotExist) {
			return "No OAuth token to migrate.", nil
		}
		if err != nil {
			return "", fmt.Errorf("check destination read access: %w", err)
		}
		return "OAuth token already migrated.", nil
	}
	if err != nil {
		return "", fmt.Errorf("check source read access: %w", err)
	}

	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("allow creation of the destination directory: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", fmt.Errorf("check destination directory access: %w", err)
	}
	if !info.IsDir() {
		return "", errors.New("replace the destination directory symlink with a private directory")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", fmt.Errorf("allow mode 0700 on the destination directory: %w", err)
	}

	current, err := readToken(target)
	if errors.Is(err, os.ErrNotExist) {
		if err := publish(target, data); err != nil {
			return "", fmt.Errorf("check destination write access and free space: %w", err)
		}
		current, err = readToken(target)
	}
	if err != nil {
		return "", fmt.Errorf("check destination read access: %w", err)
	}
	if !bytes.Equal(current, data) {
		return "", errors.New("destination contains a different token; " +
			"choose which login to keep and move the other file aside")
	}
	if err := os.Chmod(target, 0o600); err != nil {
		return "", fmt.Errorf("allow mode 0600 on the destination file: %w", err)
	}

	// Both names are token.json. XDG_CONFIG_HOME may alias the new directory.
	oldDir, err := os.Stat(filepath.Dir(source))
	if err != nil {
		return "", fmt.Errorf("check source directory access: %w", err)
	}
	if os.SameFile(oldDir, info) {
		return "OAuth token paths already refer to the same location.", nil
	}
	latest, err := readToken(source)
	if err != nil {
		return "", fmt.Errorf("check source read access: %w", err)
	}
	if !bytes.Equal(latest, data) {
		return "", errors.New("source changed during migration; stop other CLI commands and retry")
	}
	if err := os.Remove(source); err != nil {
		return "", fmt.Errorf("restore source directory write access and retry removal: %w", err)
	}
	return "Moved OAuth token to the default location.", nil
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
		return nil, errors.New("use a regular token file instead of a directory or symlink")
	}
	return os.ReadFile(path)
}
