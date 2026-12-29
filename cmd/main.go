package main

import (
	"fmt"
	"log/slog"
	"os"
	"runtime"

	"github.com/EErikas/CompoCD/internal/repo"
	"github.com/EErikas/CompoCD/internal/stack"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", stack.DefaultConfigFileLocation,
		"Set custom path for config file")

	createConfigCmd.Flags().StringVar(&config.Name, "name", "CompoCD",
		"Name of the newly created project")

	createConfigCmd.Flags().StringVar(&config.SopsAgeKey, "sops-age-key", "",
		"Add private SOPS AGE key to decrypt your secrets")

	createConfigCmd.Flags().StringVar(&config.Dir, "remote-dir", stack.DefaultRemoteRepoLocation,
		"Location to where your repository will be cloned")

	createConfigCmd.Flags().IntVar(&config.RefreshInterval, "refresh-interval", 300,
		"Refresh interval in seconds")

	createConfigCmd.Flags().BoolVar(&config.PruneEnabled, "prune", false,
		"Enable pruning ")

	createConfigCmd.Flags().StringVar(&config.Repo, "repo-url", "",
		"URL of your repo")
	_ = createConfigCmd.MarkFlagRequired("repo-url")

	createConfigCmd.Flags().StringVar(&config.Branch, "branch", "main",
		"Branch of the repo you are targetting")

	createConfigCmd.Flags().StringVar(&config.RepoPath, "repo-path", "",
		"Path on the repo you want to sync")
	_ = createConfigCmd.MarkFlagRequired("repo-path")

	createConfigCmd.Flags().StringVar(&config.AuthSecret, "auth-secret", "", fmt.Sprintf(
		"Set auth secret, if your type is %s, it should be your personal token, if %s, then a path to your SSH key",
		repo.AuthHTTPS, repo.AuthSSH))

	createConfigCmd.Flags().Var(&config.AuthType, "auth-type",
		fmt.Sprintf("Set auth type, which can be %s/%s or empty", repo.AuthHTTPS, repo.AuthSSH))

	_ = createConfigCmd.RegisterFlagCompletionFunc("auth-type",
		func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return []string{
				string(repo.AuthSSH) + "\tUse SSH authentication",
				string(repo.AuthHTTPS) + "\tUse HTTPS authentication",
			}, cobra.ShellCompDirectiveNoFileComp
		})

	createConfigCmd.MarkFlagsRequiredTogether("auth-type", "auth-secret")

	rootCmd.AddCommand(versionCmd, fetchCmd, offlineCmd, pruneCmd, destroyCmd, runCmd, createConfigCmd, validateCmd)

	if runtime.GOOS == "darwin" {

		launchdCmd := &cobra.Command{
			Use:   "install-service",
			Short: "Install launchd service",
			Run:   installService,
		}

		rootCmd.AddCommand(launchdCmd)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("Launch failed", "launch_error", err)
		os.Exit(1)
	}
}
