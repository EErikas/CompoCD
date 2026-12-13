package docker

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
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

// SetupDocker initializes the Docker CLI and Docker Compose service.
func SetupDocker() Docker {
	dockerCLI, err := command.NewDockerCli()
	if err != nil {
		log.Fatalf("Failed to create docker CLI: %v", err)
	}
	err = dockerCLI.Initialize(&flags.ClientOptions{})
	if err != nil {
		log.Fatalf("Failed to initialize docker CLI: %v", err)
	}
	// Create a new Compose service instance
	service, err := compose.NewComposeService(dockerCLI)
	if err != nil {
		log.Fatalf("Failed to create compose service: %v", err)
	}

	return Docker{
		ctx:     context.Background(),
		client:  dockerCLI.Client(),
		compose: service,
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

	log.Printf("Successfully started project: %s", project.Name)
	return nil
}

// RemoveService stops and removes a Docker Compose project.
func (d *Docker) RemoveService(name string) {

	downOptions := api.DownOptions{
		RemoveOrphans: true,
		Volumes:       true,
		Images:        api.ImagePruneAll,
	}

	// Start the services defined in the Compose file
	if err := d.compose.Down(d.ctx, name, downOptions); err != nil {
		log.Fatalf("Failed to start services: %v", err)
	}

	log.Printf("Successfully removed project: %s", name)
}

func (d *Docker) loadProject(name string, files []string, workingDir string) (*composetypes.Project, error) {
	return d.compose.LoadProject(d.ctx, api.ProjectLoadOptions{
		ConfigPaths: files,
		ProjectName: name,
		WorkingDir:  workingDir,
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
