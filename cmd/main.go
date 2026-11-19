package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/EErikas/CompoCD/internal/stack"
)

func main() {

	fetchNow := flag.Bool("fetch", false, "fetch the latest version of target repo now")
	run := flag.Bool("run", false, "run the main loop")
	destroy := flag.Bool("destroy", false, "stop and remove existing stacks")

	flag.Parse()

	if n, err := stack.SetupNode("stack.yaml"); err == nil {
		fmt.Println("Starting CompoCD")
		switch {
		case *fetchNow:
			refresh(&n)
			os.Exit(0)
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
func refresh(n *stack.Node) {
	fmt.Printf("Fetching latest changes from %s\n", n.Repo)
	if err := n.UpdateRepo(); err != nil {
		fmt.Printf("Error %e\n", err)
	}
	fmt.Println("Starting Stack...")
	n.StartStack()
}
func loop(n *stack.Node) {
	for {
		refresh(n)
		fmt.Printf("Next check in %d seconds\n", n.RefreshInterval)
		time.Sleep(time.Second * time.Duration(n.RefreshInterval))
	}
}
