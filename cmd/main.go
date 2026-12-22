package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/EErikas/CompoCD/internal/docker"
	"github.com/EErikas/CompoCD/internal/stack"
)

var version = "dev"

func main() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	showVersion := flag.Bool("version", false, "print the current version")
	fetchNow := flag.Bool("fetch", false, "fetch the latest version of target repo now")
	pruneNow := flag.Bool("prune", false, "prune unused Docker resources now")
	offline := flag.Bool("offline", false, "run the current local configuration without fetching")
	run := flag.Bool("run", false, "run the main loop")
	destroy := flag.Bool("destroy", false, "stop and remove existing stacks")

	var installLaunchdService bool
	if runtime.GOOS == "darwin" {
		flag.BoolVar(&installLaunchdService, "install-service", false, "setup the launchd background service")
	}

	flag.Parse()

	configFile := os.Getenv("COMPOCD_CONFIG")
	if configFile == "" {
		configFile = stack.DefaultConfigFileLocation
	}
	slog.Info("Config file set.", "config_in_use", configFile)

	if runtime.GOOS == "darwin" && installLaunchdService {
		if err := installService(configFile); err != nil {
			slog.Error("Failed to set launchd service!")
		}
		slog.Info("launchd service set up successfully!")
		return
	}

	if *showVersion {
		fmt.Printf("CompoCD %s\n", version)
		return
	}

	if *pruneNow {
		dockerClient := docker.SetupDocker()
		report, err := dockerClient.Prune()
		if err != nil {
			slog.Error("Failed to prune Docker resources", "pruning_error", err)
			os.Exit(1)
		}
		report.Print()
		return
	}

	if n, err := stack.SetupNode(configFile); err == nil {
		slog.Info("Starting CompoCD")
		switch {
		case *fetchNow:
			if err := refresh(&n); err != nil {
				slog.Error("Failed to fetch repo", "fetch_error", err)
				os.Exit(1)
			}
			return
		case *offline:
			slog.Info("Starting current local configuration without fetching...")
			if err := n.StartStack(); err != nil {
				slog.Error("Failed to start stack.", "stack_error", err)
			}
			return
		case *destroy:
			n.DestroyStack()
		case *run:
			loop(&n)
		default:
			fmt.Println("Please select one of the following options:")
			flag.Usage()
			os.Exit(2)
		}
	}
}
func refresh(n *stack.Node) error {
	slog.Info("Fetching latest changes from " + n.Repo)
	if err := n.UpdateRepo(); err != nil {
		return err
	}
	slog.Info("Starting Stack...")
	return n.StartStack()
}
func loop(n *stack.Node) {
	for {
		if err := refresh(n); err != nil {
			slog.Error("Failed to refresh: ", "update_error", err)
		}
		slog.Info(fmt.Sprintf("Next check in %d seconds", n.RefreshInterval))
		time.Sleep(time.Second * time.Duration(n.RefreshInterval))
	}
}
