package stack

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/EErikas/CompoCD/internal/repo"
	"go.yaml.in/yaml/v3"
)

// ValidateConfigFile validates the config file at path.
func ValidateConfigFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	return ValidateConfig(data)
}

// ValidateConfig rejects bad YAML, unknown keys and missing fields, reporting all problems.
func ValidateConfig(data []byte) error {
	var node Node
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&node); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}

	var problems []error
	require := func(value, field string) {
		if value == "" {
			problems = append(problems, fmt.Errorf("%s is required", field))
		}
	}
	require(node.Dir, "project.dir")
	require(node.Repo, "git.repo")
	require(node.Branch, "git.branch")
	require(node.RepoPath, "git.repoPath")

	if node.RefreshInterval <= 0 {
		problems = append(problems, errors.New("project.refreshInterval must be greater than 0"))
	}
	switch node.AuthType {
	case repo.AuthNone:
	case repo.AuthHTTPS, repo.AuthSSH:
		require(node.AuthSecret, "git.authSecret (required when git.authType is set)")
	default:
		problems = append(problems, fmt.Errorf("git.authType must be %q, %q or empty", repo.AuthHTTPS, repo.AuthSSH))
	}
	return errors.Join(problems...)
}
