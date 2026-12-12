package stack

import (
	"github.com/EErikas/CompoCD/internal/docker"
	"github.com/EErikas/CompoCD/internal/repo"
)

const LockFileName = "compocd.lock"

type Project struct {
	Name            string `yaml:"name"`
	Dir             string `yaml:"dir"`
	RefreshInterval int    `yaml:"refreshInterval"`
	PruneEnabled    bool   `yaml:"prune"`
	SopsAgeKey      string `yaml:"sops_age_key,omitempty"`
}

type Node struct {
	Project        `yaml:"project"`
	repo.GitConfig `yaml:"git"`
	docker.Docker
	LockFile string
	stacks   map[string][]string
}

type LockConfig struct {
	Stacks []string `yaml:"stacks"`
}
