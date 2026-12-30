package stack

import (
	"github.com/EErikas/CompoCD/internal/docker"
	"github.com/EErikas/CompoCD/internal/repo"
)

// Project contains the local CompoCD project settings.
type Project struct {
	Name            string `yaml:"name"`
	Dir             string `yaml:"dir"`
	RefreshInterval int    `yaml:"refreshInterval"`
	PruneEnabled    bool   `yaml:"prune"`
	SopsAgeKey      string `yaml:"sops_age_key,omitempty"`
}

// Node coordinates repository updates, stack reconciliation, and Docker resources.
type Node struct {
	Project        `yaml:"project"`
	repo.GitConfig `yaml:"git"`
	docker.Docker  `yaml:"-"`
	LockFile       string `yaml:"-"`
	stacks         map[string][]string
}

// LockConfig is the content of compocd.lock: deployed stacks and the images they used.
type LockConfig struct {
	Stacks []string `json:"stacks"`
	Images []string `json:"images,omitempty"`
}
