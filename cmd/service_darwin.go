//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"
)

const macPlistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>io.github.eerikas.compocd</string>
    <key>EnvironmentVariables</key>
    <dict>
	    {{- range $key, $value := .EnvVars }}
	    <key>{{ $key }}</key>
	    <string>{{ $value }}</string>
	    {{- end }}
    </dict>
    <key>ProgramArguments</key>
    <array>
        <string>{{ .ExePath }}</string>
        <string>run</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>

    <key>StandardOutPath</key>
    <string>{{ .LogDir }}/stdout.log</string>
    <key>StandardErrorPath</key>
    <string>{{ .LogDir }}/stderr.log</string>
</dict>
</plist>`

type PlistConfig struct {
	ExePath string
	LogDir  string
	EnvVars map[string]string
}

func installService(cmd *cobra.Command, args []string) {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("Failed to locate executable: %e\n", err)
		return
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Failed to locate a home driectory: %e\n", err)
		return
	}

	agentDir := filepath.Join(home, "Library", "LaunchAgents")
	plistPath := filepath.Join(agentDir, "io.github.eerikas.compocd.plist")
	logDir := filepath.Join(home, "Library", "Logs", "compocd")

	// Create directories
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		fmt.Printf("Failed to create a driectory: %e\n", err)
		return
	}
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Failed to create a driectory: %e\n", err)
		return
	}

	// Prepare template
	tmpl, err := template.New("plist").Parse(macPlistTemplate)
	if err != nil {
		fmt.Printf("Failed to prepare service template: %e\n", err)
		return
	}

	// Create plist file
	f, err := os.Create(plistPath)
	if err != nil {
		fmt.Printf("Failed to create service service file: %e\n", err)
		return
	}
	defer f.Close()

	config := PlistConfig{
		ExePath: exePath,
		LogDir:  logDir,
		EnvVars: map[string]string{
			"HOMEBREW_PREFIX": os.Getenv("HOMEBREW_PREFIX"),
		},
	}

	if err := tmpl.Execute(f, config); err != nil {
		fmt.Printf("Failed to create service template: %e\n", err)
		return
	}

	// Unload service if exist
	exec.Command("launchctl", "unload", plistPath).Run()

	// Load the service into launchd
	launchctlCmd := exec.Command("launchctl", "load", plistPath)
	if err := launchctlCmd.Run(); err != nil {
		fmt.Printf("Failed to load service via launchctl: %e\n", err)
	}
}
