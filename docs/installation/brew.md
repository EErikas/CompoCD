# macOS (via Homebrew)

**Note:** Homebrew is only available for macOS. Linux users should use the distribution-specific instructions above or download a binary directly.

Install from the custom tap:

```sh
brew install --cask EErikas/tap/compocd
```

## Installation paths

Homebrew installs the executable at:

- **Executable**: `/opt/homebrew/bin/compocd` (Apple Silicon) or `/usr/local/bin/compocd` (Intel)

### Configuration and data directories

CompoCD uses these directories on macOS:

- **Configuration**: `~/compocd/config.yaml` (override with `--config`)
- **Data directory** (lock file): `~/Library/Application Support/compocd/`
- **Default checkout** (`project.dir` written by `create-config`): `~/Library/Application Support/compocd/remote`

Homebrew does not install a service. To run CompoCD as a macOS service, run `compocd install-service` (see [Operations](../operations.md#available-commands)). It installs a launchd agent to `~/Library/LaunchAgents/io.github.eerikas.compocd.plist`, loads it, and writes logs to `~/Library/Logs/compocd/stdout.log` and `stderr.log`. The agent runs `compocd run` with the default configuration path.

To manually create the configuration file (`project.dir` must be an absolute path; `~` is not expanded, and it must not be the lock-file directory itself):

```sh
mkdir -p ~/compocd
cat > ~/compocd/config.yaml <<EOF
project:
  name: myproject
  dir: $HOME/Library/Application Support/compocd/remote
  refreshInterval: 300

git:
  repo: https://github.com/org/myproject
  branch: main
  repoPath: .
EOF
```


## Update

To update CompoCD to the latest version:

```sh
brew update
brew upgrade --cask compocd
```

## Uninstall

To uninstall CompoCD:

```sh
brew uninstall --cask compocd
```
