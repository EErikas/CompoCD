package docker

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/EErikas/CompoCD/internal/sops"
	composetypes "github.com/compose-spec/compose-go/v2/types"
	"github.com/docker/cli/cli/command"
	"github.com/docker/cli/cli/flags"
	"github.com/docker/compose/v5/pkg/api"
	"github.com/docker/compose/v5/pkg/compose"
)

// SetupDocker connects to Docker; instance (project.name) labels everything CompoCD creates.
func SetupDocker(instance string) Docker {
	dockerCLI, err := command.NewDockerCli()
	if err != nil {
		slog.Error("Failed to create docker CLI", "docker_create_error", err)
		os.Exit(1)
	}
	err = dockerCLI.Initialize(&flags.ClientOptions{})
	if err != nil {
		slog.Error("Failed to initialize docker CLI", "docker_init_error", err)
		os.Exit(1)
	}
	// Create a new Compose service instance
	service, err := compose.NewComposeService(dockerCLI)
	if err != nil {
		slog.Error("Failed to create compose service", "compose_error", err)
		os.Exit(1)
	}

	return Docker{
		ctx:      context.Background(),
		client:   dockerCLI.Client(),
		compose:  service,
		instance: instanceName(instance),
	}

}

// StartService loads auxiliary SOPS files, starts a Docker Compose project, and restores encrypted files afterward.
func (d *Docker) StartService(name string, files []string) (resultErr error) {
	if len(files) == 0 {
		return fmt.Errorf("no Compose files provided")
	}

	workingDir, err := filepath.Abs(filepath.Dir(files[0]))
	if err != nil {
		return fmt.Errorf("resolve Compose project directory: %w", err)
	}

	restoreSOPSFiles := make([]func() error, 0)
	defer restoreSOPSFilesInPlace(&restoreSOPSFiles, &resultErr)
	err = filepath.WalkDir(workingDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.Contains(strings.ToLower(entry.Name()), "sops") {
			return nil
		}
		restore, prepareErr := sops.PrepareTemporaryInPlace(path)
		if prepareErr != nil {
			return prepareErr
		}
		restoreSOPSFiles = append(restoreSOPSFiles, restore)
		return nil
	})
	if err != nil {
		return fmt.Errorf("prepare SOPS files: %w", err)
	}

	// Load the Compose project from a compose file
	project, loadErr := d.loadProject(name, files, workingDir)
	if loadErr != nil {
		return fmt.Errorf("load project: %w", loadErr)
	}
	addManagedLabels(project, d.instance)

	upOptions := api.UpOptions{
		Create: api.CreateOptions{
			RemoveOrphans: true,
			Inherit:       true,
		},
		Start: api.StartOptions{},
	}

	// Start the services defined in the Compose file
	if err := d.compose.Up(d.ctx, project, upOptions); err != nil {
		return fmt.Errorf("start services: %w", err)
	}

	slog.Info("Successfully started project: " + project.Name)
	return nil
}

// RemoveService stops and removes a Docker Compose project.
func (d *Docker) RemoveService(name string) {

	downOptions := api.DownOptions{
		RemoveOrphans: true,
		Volumes:       true,
		Images:        api.ImagePruneAll,
	}

	// Remove the services defined in the Compose file
	if err := d.compose.Down(d.ctx, name, downOptions); err != nil {
		slog.Error("Failed to remove services", "service_remove_error", err)
	}

	slog.Info("Successfully removed project: " + name)
}

func (d *Docker) loadProject(name string, files []string, workingDir string) (*composetypes.Project, error) {
	return d.compose.LoadProject(d.ctx, api.ProjectLoadOptions{
		ConfigPaths: files,
		ProjectName: name,
		WorkingDir:  workingDir,
		All:         true, //Apply all resources, not only those that are used by services defined in the file
	})
}

func restoreSOPSFilesInPlace(restores *[]func() error, resultErr *error) {
	var restoreErr error
	for _, restore := range slices.Backward(*restores) {
		if err := restore(); err != nil {
			restoreErr = errors.Join(restoreErr, fmt.Errorf("restore SOPS file: %w", err))
		}
	}
	*resultErr = errors.Join(*resultErr, restoreErr)
}
