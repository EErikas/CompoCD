package stack

import (
	"encoding/json"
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
	node.Docker = docker.SetupDocker(node.Name)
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

	if err := os.MkdirAll(filepath.Dir(s.LockFile), 0755); err != nil {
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
	lockConfig.Stacks = incoming
	if err := s.writeLockFile(lockConfig); err != nil {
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
		// Keep tracking images so a later prune can clean up replaced ones.
		if err := s.trackImages(); err != nil {
			return err
		}
	}
	return nil
}

// Prune removes this instance's unused resources, using the lock file's stacks and images.
func (s *Node) Prune() (docker.PruneReport, error) {
	lockConfig, exists, err := s.GetLockFile()
	if err != nil {
		return docker.PruneReport{}, fmt.Errorf("read lock file: %w", err)
	}
	if !exists {
		// Without it every stack would look inactive.
		return docker.PruneReport{}, fmt.Errorf("no lock file at %s; run a sync (fetch or run) before pruning", s.LockFile)
	}
	report, images, pruneErr := s.PruneManaged(lockConfig.Stacks, lockConfig.Images)
	lockConfig.Images = images
	if err := s.writeLockFile(lockConfig); err != nil {
		return report, errors.Join(pruneErr, fmt.Errorf("write lock file: %w", err))
	}
	return report, pruneErr
}

// trackImages records the images managed containers use in the lock file.
func (s *Node) trackImages() error {
	lockConfig, _, err := s.GetLockFile()
	if err != nil {
		return fmt.Errorf("read lock file: %w", err)
	}
	current, err := s.ManagedImages()
	if err != nil {
		return err
	}
	images := append(lockConfig.Images, current...)
	slices.Sort(images)
	lockConfig.Images = slices.Compact(images)
	if err := s.writeLockFile(lockConfig); err != nil {
		return fmt.Errorf("write lock file: %w", err)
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
	lockConfig.Stacks = nil
	if err := s.writeLockFile(lockConfig); err != nil {
		slog.Error("Failed to write lock file.", "lockfile_error", err)
	}
}

// GetLockFile reads the lock file and reports whether it exists.
func (s *Node) GetLockFile() (LockConfig, bool, error) {
	data, err := os.ReadFile(s.LockFile)
	if errors.Is(err, os.ErrNotExist) {
		return LockConfig{}, false, nil
	}
	if err != nil {
		return LockConfig{}, false, err
	}
	var lockConfig LockConfig
	if err := json.Unmarshal(data, &lockConfig); err != nil {
		return LockConfig{}, true, fmt.Errorf("invalid lock file: %w", err)
	}
	return lockConfig, true, nil
}

func parseNodeConfig(data []byte) (Node, error) {
	node := Node{}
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

func (s *Node) writeLockFile(lockConfig LockConfig) error {
	slices.Sort(lockConfig.Stacks)
	if lockConfig.Stacks == nil {
		lockConfig.Stacks = []string{} // write [] rather than null
	}
	data, err := json.MarshalIndent(lockConfig, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.LockFile, append(data, '\n'), 0644)
}

func getLockfileDir() string {
	lockFileDir := os.Getenv("LOCKFILE_DIR")
	if lockFileDir == "" {
		return DefaultLockFileDir
	}
	return lockFileDir

}
