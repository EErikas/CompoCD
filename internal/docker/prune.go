package docker

import (
	"fmt"
	"log/slog"
	"slices"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/docker/compose/v5/pkg/api"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

// Print logs the report.
func (pr PruneReport) Print() {
	slog.Info(
		"Prune Report:",
		"space_reclaimed", pr.TotalSpaceReclaimed,
		"containers_pruned", pr.ContainersPruned,
		"images_pruned", pr.ImagesPruned,
		"volumes_pruned", pr.VolumesPruned,
		"networks_pruned", pr.NetworksPruned,
	)
}

// PruneManaged removes this instance's unused resources: stopped containers, networks and
// volumes of inactive stacks, and tracked images no container uses. Exited containers of
// active stacks are kept so one-shot jobs don't rerun. Returns the images to keep tracking.
func (d *Docker) PruneManaged(activeStacks, trackedImages []string) (PruneReport, []string, error) {
	var report PruneReport
	active := make(map[string]bool, len(activeStacks))
	for _, name := range activeStacks {
		active[name] = true
	}
	removable := func(labels map[string]string) bool {
		return !active[labels[api.ProjectLabel]] && !keepFromPrune(labels)
	}

	// Include images of containers we are about to remove.
	before, err := d.ManagedImages()
	if err != nil {
		return report, trackedImages, err
	}
	trackedImages = slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(trackedImages), before...))))

	if err := d.pruneContainers(removable, &report); err != nil {
		return report, trackedImages, err
	}
	if err := d.pruneNetworks(removable, &report); err != nil {
		return report, trackedImages, err
	}
	if err := d.pruneVolumes(removable, &report); err != nil {
		return report, trackedImages, err
	}
	remaining, err := d.pruneImages(trackedImages, &report)
	return report, remaining, err
}

// ManagedImages returns the image IDs this instance's containers use.
func (d *Docker) ManagedImages() ([]string, error) {
	res, err := d.client.ContainerList(d.ctx, client.ContainerListOptions{All: true, Filters: d.managedFilter()})
	if err != nil {
		return nil, fmt.Errorf("list managed containers: %w", err)
	}
	var ids []string
	for _, c := range res.Items {
		if c.ImageID != "" && !slices.Contains(ids, c.ImageID) {
			ids = append(ids, c.ImageID)
		}
	}
	slices.Sort(ids)
	return ids, nil
}

// managedFilter matches this instance's resources (all label filters must match).
func (d *Docker) managedFilter() client.Filters {
	return client.Filters{}.Add("label", ManagedLabel+"=true", InstanceLabel+"="+d.instance)
}

func (d *Docker) pruneContainers(removable func(map[string]string) bool, report *PruneReport) error {
	res, err := d.client.ContainerList(d.ctx, client.ContainerListOptions{All: true, Filters: d.managedFilter()})
	if err != nil {
		return fmt.Errorf("list managed containers: %w", err)
	}
	for _, c := range res.Items {
		switch c.State {
		case container.StateExited, container.StateCreated, container.StateDead:
		default:
			continue
		}
		if !removable(c.Labels) {
			continue
		}
		if _, err := d.client.ContainerRemove(d.ctx, c.ID, client.ContainerRemoveOptions{}); err != nil {
			if !cerrdefs.IsNotFound(err) {
				slog.Warn("Kept container", "container", shortID(c.ID), "reason", err)
			}
			continue
		}
		report.ContainersPruned++
	}
	return nil
}

func (d *Docker) pruneNetworks(removable func(map[string]string) bool, report *PruneReport) error {
	res, err := d.client.NetworkList(d.ctx, client.NetworkListOptions{Filters: d.managedFilter()})
	if err != nil {
		return fmt.Errorf("list managed networks: %w", err)
	}
	for _, n := range res.Items {
		if !removable(n.Labels) {
			continue
		}
		if _, err := d.client.NetworkRemove(d.ctx, n.ID, client.NetworkRemoveOptions{}); err != nil {
			// Typically still in use by a container.
			slog.Info("Kept network", "network", n.Name, "reason", err)
			continue
		}
		report.NetworksPruned++
	}
	return nil
}

func (d *Docker) pruneVolumes(removable func(map[string]string) bool, report *PruneReport) error {
	res, err := d.client.VolumeList(d.ctx, client.VolumeListOptions{Filters: d.managedFilter()})
	if err != nil {
		return fmt.Errorf("list managed volumes: %w", err)
	}
	for _, v := range res.Items {
		if !removable(v.Labels) {
			continue
		}
		if _, err := d.client.VolumeRemove(d.ctx, v.Name, client.VolumeRemoveOptions{}); err != nil {
			// Typically still in use by a container.
			slog.Info("Kept volume", "volume", v.Name, "reason", err)
			continue
		}
		report.VolumesPruned++
	}
	return nil
}

func (d *Docker) pruneImages(tracked []string, report *PruneReport) ([]string, error) {
	current, err := d.ManagedImages()
	if err != nil {
		return tracked, err
	}
	all, err := d.client.ContainerList(d.ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return tracked, fmt.Errorf("list containers: %w", err)
	}
	inUse := make(map[string]bool, len(all.Items))
	for _, c := range all.Items {
		inUse[c.ImageID] = true
	}

	remaining := slices.Clone(current)
	for _, id := range tracked {
		if slices.Contains(remaining, id) {
			continue
		}
		if inUse[id] {
			remaining = append(remaining, id) // used by another container now; retry later
			continue
		}
		var size int64
		if info, err := d.client.ImageInspect(d.ctx, id); err == nil {
			size = info.Size
		} else if cerrdefs.IsNotFound(err) {
			continue // already gone
		}
		if _, err := d.client.ImageRemove(d.ctx, id, client.ImageRemoveOptions{PruneChildren: true}); err != nil {
			if cerrdefs.IsNotFound(err) {
				continue
			}
			slog.Info("Kept image", "image", shortID(id), "reason", err)
			remaining = append(remaining, id)
			continue
		}
		report.ImagesPruned++
		if size > 0 {
			report.TotalSpaceReclaimed += uint64(size)
		}
	}
	slices.Sort(remaining)
	return slices.Compact(remaining), nil
}

func shortID(id string) string {
	const prefix = "sha256:"
	if len(id) > len(prefix) && id[:len(prefix)] == prefix {
		id = id[len(prefix):]
	}
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
