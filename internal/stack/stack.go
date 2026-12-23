package stack

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/EErikas/CompoCD/internal/docker"
	"go.yaml.in/yaml/v3"
)

// SetupNode loads a CompoCD node configuration and initializes Docker and repository state.
func SetupNode(path string) (Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("Failed to find config file.", "missing-config", path)
		return Node{}, err
	}
	node, err := parseNodeConfig(data)
	if err != nil {
		slog.Error("Failed to parse the config", "bad-config", path, "config-error", err)
		return node, err
	}
	if node.SopsAgeKey != "" {
		if err := os.Setenv("SOPS_AGE_KEY", node.SopsAgeKey); err != nil {
			return node, fmt.Errorf("set SOPS_AGE_KEY: %w", err)
		}
	}

	node.LockFile = filepath.Join(getLockfileDir(), LockFileName)
	node.stacks = make(map[string][]string)
	node.Docker = docker.SetupDocker()
	node.DiskPath = node.Dir
	return node, nil
}

// UpdateRepo initializes or updates the configured Git repository.
func (s *Node) UpdateRepo() error {
	if err := s.Init(); err != nil {
		return err
	}
	return s.Fetch()
}

// StartStack reconciles discovered Compose projects and prunes Docker resources as configured.
func (s *Node) StartStack() error {
	if err := s.getComposeFiles(); err != nil {
		return fmt.Errorf("find Compose files: %w", err)
	}

	if err := os.MkdirAll(DefaultLockFileDir, 0755); err != nil {
		return fmt.Errorf("create lock file dir: %w", err)
	}

	lockConfig, exists, err := s.GetLockFile()
	if err != nil {
		return fmt.Errorf("read lock file: %w", err)
	}
	incoming := slices.Collect(maps.Keys(s.stacks))
	if exists {
		slog.Info("Reading existing lockfile")
		for _, i := range lockConfig.Stacks {
			if !slices.Contains(incoming, i) {
				slog.Info("Removing " + i)
				s.RemoveService(i)
			}
		}
	}
	if _, err := s.writeLockFile(); err != nil {
		return fmt.Errorf("write lock file: %w", err)
	}

	// Apply default stack first
	if files, ok := s.stacks[DefaultConfigStackName]; ok {
		slog.Info("Applying default config...")
		if err := s.StartService(DefaultConfigStackName, files); err != nil {
			return err
		}
	}

	for stackName, files := range s.stacks {
		if stackName == DefaultConfigStackName {
			continue
		}
		slog.Info("Applying stack: " + stackName)
		if err := s.StartService(stackName, files); err != nil {
			return err
		}
	}

	if s.PruneEnabled {
		report, err := s.Prune()
		if err != nil {
			return fmt.Errorf("prune Docker resources: %w", err)
		}
		report.Print()
	} else {
		slog.Info("Skipping Docker pruning (disabled in config)")
	}
	return nil
}

// DestroyStack removes all managed Docker Compose projects.
func (s *Node) DestroyStack() {
	lockConfig, exists, err := s.GetLockFile()
	if err != nil {
		slog.Error("Failed to read lock file: %v", "lockfile_read_error", err)
	}
	if !exists {
		if err := s.getComposeFiles(); err != nil {
			slog.Error("Failed to find Compose files.", "compose_error", err)
		}
		lockConfig.Stacks = slices.Collect(maps.Keys(s.stacks))
	}
	for _, name := range lockConfig.Stacks {
		slog.Info("Removing " + name)
		s.RemoveService(name)
	}

	s.stacks = make(map[string][]string)
	if _, err := s.writeLockFile(); err != nil {
		slog.Error("Failed to write lock file.", "lockfile_error", err)
	}
}

// GetLockFile reads the lock file and reports whether it exists.
func (s *Node) GetLockFile() (LockConfig, bool, error) {
	var lockConfig LockConfig

	data, readErr := os.ReadFile(s.LockFile)
	if errors.Is(readErr, os.ErrNotExist) {
		return lockConfig, false, nil
	}
	if readErr != nil {
		return lockConfig, false, readErr
	}
	if err := yaml.Unmarshal(data, &lockConfig); err != nil {
		return lockConfig, true, err
	}
	return lockConfig, true, nil
}

func parseNodeConfig(data []byte) (Node, error) {
	node := Node{Project: Project{PruneEnabled: true}}
	if err := yaml.Unmarshal(data, &node); err != nil {
		return Node{}, err
	}
	return node, nil
}

func (s *Node) getComposeFiles() error {
	s.stacks = make(map[string][]string)
	rootComposeFileDir := filepath.Join(
		s.Dir,
		s.RepoPath,
	)
	return filepath.WalkDir(rootComposeFileDir,
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && d.Name() == "compose.yaml" {
				fullPath := filepath.Dir(path)
				var key string
				if fullPath == rootComposeFileDir {
					key = DefaultConfigStackName
				} else {
					key = filepath.Base(filepath.Dir(path))
				}
				s.stacks[key] = append(s.stacks[key], path)
			}
			return nil
		})
}

func (s *Node) writeLockFile() (LockConfig, error) {
	lockConfig := LockConfig{
		Stacks: slices.Collect(maps.Keys(s.stacks)),
	}
	data, marshallErr := yaml.Marshal(&lockConfig)
	if marshallErr == nil {
		writeErr := os.WriteFile(s.LockFile, data, 0644)
		return lockConfig, writeErr
	}
	return lockConfig, marshallErr
}

func getLockfileDir() string {
	lockFileDir := os.Getenv("LOCKFILE_DIR")
	if lockFileDir == "" {
		return DefaultLockFileDir
	}
	return lockFileDir

}
