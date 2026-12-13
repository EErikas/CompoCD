package sops

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/getsops/sops/v3/decrypt"
)

// PrepareTemporaryInPlace decrypts an auxiliary SOPS file and returns a function
// that restores the original encrypted contents and permissions.
func PrepareTemporaryInPlace(path string) (func() error, error) {
	if !isSOPSFile(path) || isEncryptedComposeFile(path) {
		return func() error { return nil }, nil
	}

	original, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read SOPS file %q: %w", path, err)
	}
	if !looksEncrypted(original) {
		return func() error { return nil }, nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat SOPS file %q: %w", path, err)
	}

	cleartext, err := decrypt.Data(original, formatForPath(path))
	if err != nil {
		return nil, fmt.Errorf("decrypt SOPS file %q: %w", path, err)
	}
	defer clear(cleartext)

	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".compocd-sops-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary SOPS file: %w", err)
	}
	tempPath := temp.Name()
	cleanupTemp := func() error {
		err := os.Remove(tempPath)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	if err := temp.Chmod(info.Mode().Perm()); err != nil {
		closeErr := temp.Close()
		cleanupErr := cleanupTemp()
		return nil, errors.Join(
			fmt.Errorf("set temporary SOPS file mode: %w", err),
			closeErr,
			cleanupErr,
		)
	}
	if _, err := temp.Write(cleartext); err != nil {
		closeErr := temp.Close()
		return nil, errors.Join(
			fmt.Errorf("write temporary SOPS file: %w", err),
			closeErr,
			cleanupTemp(),
		)
	}
	if err := temp.Close(); err != nil {
		return nil, errors.Join(
			fmt.Errorf("close temporary SOPS file: %w", err),
			cleanupTemp(),
		)
	}
	if err := os.Rename(tempPath, path); err != nil {
		cleanupErr := cleanupTemp()
		return nil, errors.Join(
			fmt.Errorf("replace SOPS file %q with plaintext: %w", path, err),
			cleanupErr,
		)
	}

	restore := func() error {
		if err := os.WriteFile(path, original, info.Mode().Perm()); err != nil {
			return err
		}
		return os.Chmod(path, info.Mode().Perm())
	}
	return restore, nil
}

func isEncryptedComposeFile(path string) bool {
	name := filepath.Base(path)
	return strings.HasSuffix(name, ".sops.yaml") || strings.HasSuffix(name, ".sops.yml")
}

func isSOPSFile(path string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(path)), "sops")
}

func formatForPath(path string) string {
	name := strings.ToLower(filepath.Base(path))
	switch {
	case strings.HasSuffix(name, ".yaml"), strings.HasSuffix(name, ".yml"):
		return "yaml"
	case strings.HasSuffix(name, ".json"):
		return "json"
	case strings.HasSuffix(name, ".ini"):
		return "ini"
	case strings.HasSuffix(name, ".env"):
		return "dotenv"
	default:
		return "binary"
	}
}

func looksEncrypted(data []byte) bool {
	text := string(data)
	return strings.Contains(text, "ENC[") ||
		strings.Contains(text, "\nsops:") ||
		strings.Contains(text, "\nsops_") ||
		strings.Contains(text, "\"sops\"")
}
