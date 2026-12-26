//go:build !darwin

package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func installService(cmd *cobra.Command, args []string) {
	fmt.Println("Not supported on non macOS builds")
}
