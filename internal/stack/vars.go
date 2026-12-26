package stack

import (
	"log"
	"os"
	"path"
	"runtime"
)

const (
	LockFileName           = "compocd.lock"
	DefaultConfigStackName = "compocd-shared"
)

var (
	DefaultLockFileDir        = getLibDir()
	DefaultConfigFileLocation = path.Join(getConfigDir(), "config.yaml")
	DefaultRemoteRepoLocation = path.Join(getLibDir(), "remote")
)

func getConfigDir() string {
	switch runtime.GOOS {
	case "darwin":
		configDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("Unable to fetch user config directory")
		}
		return path.Join(configDir, "compocd")
	case "linux":
		return "/etc/compocd/"
	default:
		log.Fatalf("Unsupported OS!")
		return ""
	}
}

func getLibDir() string {
	switch runtime.GOOS {
	case "darwin":
		configDir, err := os.UserConfigDir()
		if err != nil {
			log.Fatalf("Unable to fetch user config directory")
		}
		return path.Join(configDir, "compocd")
	case "linux":
		return "/var/lib/compocd/"
	default:
		log.Fatalf("Unsupported OS!")
		return ""
	}
}
