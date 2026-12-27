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

CompoCD follows the standard macOS directories:

- **Configuration**: `~/Library/Preferences/compocd/config.yaml`
- **Data directory**: `~/Library/Application Support/compocd/`

The macOS service installation via Homebrew is not yet available. To run CompoCD as a macOS service, use the [`install-service` command](../operations.md#service-management) which installs a launchd agent to `~/Library/LaunchAgents/io.github.eerikas.compocd.plist`.

To manually create the configuration file:

```sh
mkdir -p ~/Library/Preferences/compocd
cat > ~/Library/Preferences/compocd/config.yaml <<EOF
project:
  name: myproject
  dir: ~/Library/Application Support/compocd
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
brew upgrade compocd
```

## Uninstall

To uninstall CompoCD:

```sh
brew uninstall compocd
```
