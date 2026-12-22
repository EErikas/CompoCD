//go:build !darwin

package main

import "fmt"

func installService(_ string) error {
	return fmt.Errorf("Not supported on non macOS builds")
}
