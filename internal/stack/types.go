package stack

import (
	"os"

	"github.com/EErikas/CompoCD/internal/docker"
	"github.com/EErikas/CompoCD/internal/repo"
)

// LockFileName is the name of the file that records managed stack projects.
const LockFileName = "compocd.lock"
const DefaultConfigStackName = "compocd-shared"

var DefaultLockFileDir = os.Getenv("HOMEBREW_PREFIX") + "/etc/compocd/"
var DefaultConfigFileLocation = DefaultLockFileDir + "config.yaml"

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
	docker.Docker
	LockFile string
	stacks   map[string][]string
}

// LockConfig records Docker Compose project names managed by CompoCD.
type LockConfig struct {
	Stacks []string `yaml:"stacks"`
}
