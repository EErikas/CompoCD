package main

import (
	"flag"
	"fmt"
	"os"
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

	flag.Parse()

	if *showVersion {
		fmt.Printf("CompoCD %s\n", version)
		return
	}

	if *pruneNow {
		dockerClient := docker.SetupDocker()
		report, err := dockerClient.Prune()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to prune Docker resources: %v\n", err)
			os.Exit(1)
		}
		report.Print()
		return
	}

	configFile := os.Getenv("COMPOCD_CONFIG")
	if configFile == "" {
		configFile = "config.yaml"
	}

	if n, err := stack.SetupNode(configFile); err == nil {
		fmt.Println("Starting CompoCD")
		switch {
		case *fetchNow:
			if err := refresh(&n); err != nil {
				fmt.Fprintf(os.Stderr, "Failed: %v\n", err)
				os.Exit(1)
			}
			return
		case *offline:
			fmt.Println("Starting current local configuration without fetching...")
			if err := n.StartStack(); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to start stack: %v\n", err)
				os.Exit(1)
			}
			return
		case *destroy:
			n.DestroyStack()
			os.Exit(0)
		case *run:
			loop(&n)
			os.Exit(0)
		default:
			fmt.Println("Please select one of the following options:")
			flag.Usage()
			os.Exit(2)
		}
	}
}
func refresh(n *stack.Node) error {
	fmt.Printf("Fetching latest changes from %s\n", n.Repo)
	if err := n.UpdateRepo(); err != nil {
		return err
	}
	fmt.Println("Starting Stack...")
	return n.StartStack()
}
func loop(n *stack.Node) {
	for {
		if err := refresh(n); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to refresh: %v\n", err)
		}
		fmt.Printf("Next check in %d seconds\n", n.RefreshInterval)
		time.Sleep(time.Second * time.Duration(n.RefreshInterval))
	}
}
