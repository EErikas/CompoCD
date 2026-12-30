package docker

import (
	"strings"

	composetypes "github.com/compose-spec/compose-go/v2/types"
)

// Labels on the resources CompoCD creates.
const (
	ManagedLabel    = "io.github.eerikas.compocd.managed"  // "true"
	InstanceLabel   = "io.github.eerikas.compocd.instance" // project.name
	PruneLabel      = "io.github.eerikas.compocd.prune"    // "false" opts out of pruning
	DefaultInstance = "default"                            // used when project.name is empty
)

// addManagedLabels marks a project's services, networks and volumes as ours.
// CustomLabels override user labels and are left out of the config hash, so nothing is
// recreated. External resources are skipped.
func addManagedLabels(project *composetypes.Project, instance string) {
	add := func(labels composetypes.Labels) composetypes.Labels {
		return labels.Add(ManagedLabel, "true").Add(InstanceLabel, instance)
	}
	for name, service := range project.Services {
		service.CustomLabels = add(service.CustomLabels)
		project.Services[name] = service
	}
	for name, network := range project.Networks {
		if !network.External {
			network.CustomLabels = add(network.CustomLabels)
			project.Networks[name] = network
		}
	}
	for name, volume := range project.Volumes {
		if !volume.External {
			volume.CustomLabels = add(volume.CustomLabels)
			project.Volumes[name] = volume
		}
	}
}

// keepFromPrune reports whether PruneLabel opts a resource out of pruning.
func keepFromPrune(labels map[string]string) bool {
	switch strings.ToLower(strings.TrimSpace(labels[PruneLabel])) {
	case "false", "no", "off", "0":
		return true
	}
	return false
}

func instanceName(name string) string {
	if strings.TrimSpace(name) == "" {
		return DefaultInstance
	}
	return name
}
