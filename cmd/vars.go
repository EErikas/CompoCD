package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/EErikas/CompoCD/internal/docker"
	"github.com/EErikas/CompoCD/internal/repo"
	"github.com/EErikas/CompoCD/internal/stack"
	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var (
	version    = "dev"
	configFile string
	config     stack.Node
)

// Compile-time check for pflag.Value
var _ pflag.Value = (*repo.AuthMethod)(nil)

var rootCmd = &cobra.Command{
	Use:   "compocd",
	Short: "Sync your docker compose stacks with a Git Repo",
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show current version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("CompoCD %s\n", version)
	},
}

var fetchCmd = &cobra.Command{
	Use:   "fetch",
	Short: "Fetch the latest version of target repo",
	Run: func(cmd *cobra.Command, args []string) {
		config = setup()
		if err := refresh(&config); err != nil {
			slog.Error("Failed to fetch repo", "fetch_error", err)
			os.Exit(1)
		}
		slog.Info("Starting Stack...")
		config.StartStack()
	},
}

var offlineCmd = &cobra.Command{
	Use:   "offline",
	Short: "Run the current local configuration without fetching",
	Run: func(cmd *cobra.Command, args []string) {
		config = setup()
		slog.Info("Starting current local configuration without fetching...")
		if err := config.StartStack(); err != nil {
			slog.Error("Failed to start stack.", "stack_error", err)
			os.Exit(1)
		}
	},
}

var pruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Prune unused Docker resources",
	Run: func(cmd *cobra.Command, args []string) {
		dockerClient := docker.SetupDocker()
		report, err := dockerClient.Prune()
		if err != nil {
			slog.Error("Failed to prune Docker resources", "pruning_error", err)
			os.Exit(1)
		}
		report.Print()
	},
}

var destroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Stop and remove existing stacks",
	Run: func(cmd *cobra.Command, args []string) {
		config = setup()
		config.DestroyStack()
	},
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run main reconciliation loop",
	Run: func(cmd *cobra.Command, args []string) {
		config = setup()
		for {
			if err := refresh(&config); err != nil {
				slog.Error("Failed to refresh: ", "update_error", err)
			}
			slog.Info(fmt.Sprintf("Next check in %d seconds", config.RefreshInterval))
			time.Sleep(time.Second * time.Duration(config.RefreshInterval))
		}
	},
}

var createConfigCmd = &cobra.Command{
	Use:   "create-config",
	Short: "Create repo config",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Convert struct to YAML bytes
		data, err := yaml.Marshal(&config)
		if err != nil {
			fmt.Printf("Error parsing the config %e\n", err)
		}

		// 2. Write bytes to file (0600 permissions recommended if config may hold secrets)
		if err := os.WriteFile(configFile, data, 0600); err != nil {
			fmt.Printf("Error writing the config %e\n", err)
		}
	},
}

func refresh(n *stack.Node) error {
	slog.Info("Fetching latest changes from " + n.Repo)
	if err := n.UpdateRepo(); err != nil {
		return err
	}
	slog.Info("Starting Stack...")
	return n.StartStack()
}

func setup() stack.Node {
	if cfg, err := stack.SetupNode(configFile); err == nil {
		slog.Info("Starting CompoCD")
		return cfg
	} else {
		slog.Error("Failed to start due to an error", "startup_error", err)
		os.Exit(1)
	}
	return stack.Node{}
}
