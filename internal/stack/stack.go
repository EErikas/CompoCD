package stack

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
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
		log.Fatal("Failed to find file")
		return Node{}, err
	}
	node, err := parseNodeConfig(data)
	if err != nil {
		log.Fatal("Failed to parse config")
		return node, err
	}
	if node.SopsAgeKey != "" {
		if err := os.Setenv("SOPS_AGE_KEY", node.SopsAgeKey); err != nil {
			return node, fmt.Errorf("set SOPS_AGE_KEY: %w", err)
		}
	}
	node.LockFile = filepath.Join(node.Dir, LockFileName)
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
	lockConfig, exists, err := s.GetLockFile()
	if err != nil {
		return fmt.Errorf("read lock file: %w", err)
	}
	incoming := slices.Collect(maps.Keys(s.stacks))
	if exists {
		fmt.Println("Reading existing lockfile")
		for _, i := range lockConfig.Stacks {
			if !slices.Contains(incoming, i) {
				fmt.Printf("Removing %s", i)
				s.RemoveService(i)
			}
		}
	}
	if _, err := s.writeLockFile(); err != nil {
		return fmt.Errorf("write lock file: %w", err)
	}

	for stack, files := range s.stacks {
		if err := s.StartService(stack, files); err != nil {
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
		fmt.Println("Skipping Docker pruning (disabled in config)")
	}
	return nil
}

// DestroyStack removes all managed Docker Compose projects.
func (s *Node) DestroyStack() {
	lockConfig, exists, err := s.GetLockFile()
	if err != nil {
		log.Fatalf("Failed to read lock file: %v", err)
	}
	if !exists {
		if err := s.getComposeFiles(); err != nil {
			log.Fatalf("Failed to find Compose files: %v", err)
		}
		lockConfig.Stacks = slices.Collect(maps.Keys(s.stacks))
	}
	for _, name := range lockConfig.Stacks {
		fmt.Printf("Removing %s\n...", name)
		s.RemoveService(name)
	}

	s.stacks = make(map[string][]string)
	if _, err := s.writeLockFile(); err != nil {
		log.Fatalf("Failed to write lock file: %v", err)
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
	composeFileDir := filepath.Join(
		s.Dir,
		s.RepoPath,
	)
	return filepath.WalkDir(composeFileDir,
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && d.Name() == "compose.yaml" {
				key := filepath.Base(filepath.Dir(path))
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
