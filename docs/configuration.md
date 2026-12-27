# Configuration

CompoCD uses a YAML configuration file to set up the repository and local directory. You can create it with the CLI or by editing the file directly.

## Creating the configuration with the CLI

Use the `create-config` command to generate an initial configuration:

```bash
compocd create-config --config /path/to/config.yaml --repo-url https://github.com/example/homelab.git --repo-path stacks
```

The `create-config` command requires the `--repo-url` and `--repo-path` flags. Optional flags include `--name` for the project label, `--remote-dir` for the local directory, and `--refresh-interval` for the sync interval.


## Creating the configuration by editing

You can also create the configuration file manually. CompoCD follows the XDG base directory specifications for configuration locations.

Create the configuration file at:

```text
~/.config/compocd/config.yaml
```

Or, if you installed via Homebrew on macOS:

```text
~/Library/Preferences/compocd/config.yaml
```

## Configuration file layout

The configuration file should begin with the `project` section which defines any directories and paths,

```yaml
project:
  name: homelab
  dir: /var/lib/compocd
  refreshInterval: 300
  prune: true
```

| Field | Required | Description |
| --- | --- | --- |
| `project.name` | No | Optional project label. |
| `project.dir` | Yes | Local directory where CompoCD checks out the repository and stores `compocd.lock`. |
| `project.refreshInterval` | Yes for `run` | Seconds to wait between repository checks. |
| `project.prune` | No | Automatically prune unused Docker resources after reconciliation. Defaults to `true`; set to `false` to disable automatic pruning. |
| `project.sops_age_key` | No | Age private key used to decrypt encrypted files. |

## Git configuration

The `git` section defines the repository and authentication options.

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

| Field | Required | Description |
| --- | --- | --- |
| `git.repo` | Yes | Git HTTPS or SSH repository URL. |
| `git.branch` | Yes | Branch to fetch and check out. |
| `git.repoPath` | Yes | Directory inside the repository to scan for Compose files. |
| `git.authType` | No | Set to `https` or `ssh` for a private repository; omit it for a public repository. |
| `git.authSecret` | For private repositories | HTTPS access token or path to an SSH private key file. |

## Authentication examples

### Public repository

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

### HTTPS access token

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
  authType: https
  authSecret: YOUR_ACCESS_TOKEN
```

### SSH private key

```yaml
git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/compocd_git_ed25519
```

Use an Ed25519 or RSA private key without a passphrase. Keep the key outside source control and protect it from unauthorized access.
