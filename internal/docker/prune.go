package docker

import (
	"fmt"
	"log/slog"

	"github.com/moby/moby/client"
)

// Print writes the prune report to standard output.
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

// Prune removes unused containers, images, volumes, and networks.
func (d *Docker) Prune() (PruneReport, error) {
	var report PruneReport

	if err := report.handlePrune(d.client.ContainerPrune(d.ctx, client.ContainerPruneOptions{})); err != nil {
		return report, err
	}

	if err := report.handlePrune(d.client.ImagePrune(d.ctx, client.ImagePruneOptions{})); err != nil {
		return report, err
	}

	if err := report.handlePrune(d.client.VolumePrune(d.ctx, client.VolumePruneOptions{})); err != nil {
		return report, err
	}

	if err := report.handlePrune(d.client.NetworkPrune(d.ctx, client.NetworkPruneOptions{})); err != nil {
		return report, err
	}

	return report, nil

}

func (pr *PruneReport) handlePrune(res any, err error) error {
	if err != nil {
		return err
	}

	switch v := res.(type) {
	case client.ContainerPruneResult:
		pr.ContainersPruned += len(v.Report.ContainersDeleted)
		pr.TotalSpaceReclaimed += v.Report.SpaceReclaimed
	case client.ImagePruneResult:
		pr.ImagesPruned += len(v.Report.ImagesDeleted)
		pr.TotalSpaceReclaimed += v.Report.SpaceReclaimed
	case client.VolumePruneResult:
		pr.VolumesPruned += len(v.Report.VolumesDeleted)
		pr.TotalSpaceReclaimed += v.Report.SpaceReclaimed
	case client.NetworkPruneResult:
		pr.NetworksPruned += len(v.Report.NetworksDeleted)
	default:
		return fmt.Errorf("unsupported prune report type: %T", res)
	}

	return nil
}
