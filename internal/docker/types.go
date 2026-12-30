package docker

import (
	"context"

	"github.com/docker/compose/v5/pkg/api"
	"github.com/moby/moby/client"
)

// Docker manages Docker Compose projects and Docker resource pruning.
type Docker struct {
	ctx      context.Context
	client   client.APIClient
	compose  api.Compose
	instance string // InstanceLabel value
}

// PruneReport summarizes resources removed by a Docker prune operation.
type PruneReport struct {
	TotalSpaceReclaimed uint64
	ContainersPruned    int
	ImagesPruned        int
	VolumesPruned       int
	NetworksPruned      int
}
