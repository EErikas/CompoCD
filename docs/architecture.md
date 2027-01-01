# Architecture

This document describes the internal architecture of CompoCD and its key components.

## Overview

CompoCD is a GitOps tool that reconciles Docker Compose projects from a Git repository. It follows a simple pull-based model:

1. Fetch changes from Git
2. Parse Compose files
3. Deploy or update services
4. Prune unused resources

## Core components

### Repository management

CompoCD uses Git to maintain a local clone of your configuration repository:

- **Clone/Fetch**: Uses the built-in [go-git](https://github.com/go-git/go-git) library; no `git` binary is needed
- **Clone**: Shallow (depth 1), single-branch clone of `git.branch` on first run
- **Fetch**: Force-fetches `git.branch`, resets the checkout to the fetched commit and deletes untracked files
- **Sparse checkout**: Only `git.repoPath` is checked out
- **Authentication**: Supports HTTPS tokens (sent with username `oauth2`) and SSH keys (user `git`)

The repository is checked out to `project.dir` specified in the configuration.

### Stack discovery

CompoCD scans the repository for Compose files:

- **File naming**: Looks only for files named `compose.yaml` (`compose.yml` is not supported)
- **Recursive search**: Searches `git.repoPath` and all subdirectories
- **Project naming**: Uses the parent directory name as the Compose project name; a `compose.yaml` directly in `git.repoPath` becomes `compocd-shared`

### Composition engine

The core reconciliation logic:

1. **Discovery**: Find all `compose.yaml` files in the repository
2. **Cleanup**: Remove projects recorded in the lock file that are no longer in the repository (containers, volumes and images), then write the new lock file
3. **Execution**: Bring every project up, one at a time, with `compocd-shared` first; Compose itself decides which containers need to be recreated
4. **Prune**: If `project.prune` is enabled, remove resources this instance created that no active stack uses

Projects are applied sequentially. The first project that fails stops the cycle: the remaining projects and the prune step are skipped until the next cycle.

### Docker integration

CompoCD embeds the Docker Compose library and talks to the Docker daemon in-process; it does not run the `docker` or `docker compose` CLIs:

- **Up**: equivalent to `docker compose up -d --remove-orphans` - start/update services
- **Down**: equivalent to `docker compose down --volumes --rmi all --remove-orphans` - used for removed stacks and `destroy`
- **Labels**: Before `Up`, every service, network and volume gets `io.github.eerikas.compocd.managed=true` and `io.github.eerikas.compocd.instance=<project.name>`. These go into Compose's `CustomLabels`, so user labels are kept, the config hash is unchanged and nothing is recreated.
- **Prune**: Lists only resources carrying this instance's labels and removes them one by one. It never calls Docker's host-wide prune endpoints. Images are matched through the image IDs recorded in the lock file. See [Labels and pruning](operations.md#labels-and-pruning).

There is no explicit pull step; images are pulled when they are missing locally (or as set by `pull_policy`).

### Encryption support

For sensitive configuration files:

- **SOPS integration**: Decrypts files per stack during each reconciliation using age keys
- **Selective encryption**: Only files with `sops` in the name (excluding `*.sops.yaml`/`*.sops.yml`) that look SOPS-encrypted are decrypted
- **Temporary plaintext**: Decrypted content is written to disk in place of the encrypted file and restored after `up` returns

## Configuration system

Configuration is read from YAML:

- **Location**: Defaults to `/etc/compocd/config.yaml` (Linux) or `~/compocd/config.yaml` (macOS)
- **Override**: Use the `--config` (`-c`) flag
- **Validation**: `compocd validate` checks required fields and unknown keys; other commands do not validate the file

## Command structure

CompoCD uses a CLI with subcommands:

- `fetch` - Single fetch and reconcile, then exit
- `offline` - Parse local files without Git
- `run` - Continuous reconciliation mode
- `prune` - Clean up unused Docker resources
- `destroy` - Remove all managed projects
- `version` - Print version information
- `validate` - Check the configuration file without applying it
- `create-config` - Write a configuration file from flags
- `install-service` - Install a launchd agent (macOS only)

## State management

### Lock file

CompoCD maintains a lock file to track deployed projects:

- **Location**: `compocd.lock` in `/var/lib/compocd` (Linux) or `~/Library/Application Support/compocd` (macOS), or in `$LOCKFILE_DIR` if set
- **Purpose**: Records which projects are managed
- **Usage**: Helps clean up when projects are removed from Git

## Service modes

### One-shot mode (`fetch`)

1. Fetches latest changes
2. Reconciles once
3. Exits

### Daemon mode (`run`)

1. Runs reconciliation loop
2. Waits `refreshInterval` seconds (`SIGUSR1` skips the wait)
3. Repeats until `SIGINT`/`SIGTERM`, finishing the sync in progress first

### Offline mode (`offline`)

1. Skips Git operations
2. Works with local files only
3. Useful for testing changes

## Security considerations

### Credentials

- Git credentials are stored in the configuration
- SSH keys should have appropriate permissions (600)
- Configuration files should be root-owned

### Encryption

- The age key is passed to SOPS through `SOPS_AGE_KEY`
- Decrypted files exist on disk in the checkout while a project starts
- Original encrypted files remain in Git and are restored afterwards

### Docker access

CompoCD requires access to the Docker daemon, which means:

- Root or docker group membership needed
- Equivalent to root access on the host

## Performance considerations

### Large repositories

- Shallow clones (depth 1) reduce download time
- Sparse checkout limits the working tree to `git.repoPath`
- Projects are applied sequentially, one at a time

### Memory usage

CompoCD itself is lightweight, but Docker Compose projects consume memory based on their workloads.

## Extension points

The current architecture is monolithic, but potential extension points include:

- **Webhook support**: Trigger on Git pushes
- **Multi-node**: Coordinate across multiple Docker hosts
- **Health checks**: Wait for services to be ready
- **Notifications**: Alert on failures or changes

## Development

### Building from source

```bash
git clone https://github.com/EErikas/CompoCD
cd CompoCD
go build -o compocd ./cmd
```

### Project structure

- `cmd/` - CLI commands and main entry point
- `internal/repo/` - Git repository management
- `internal/stack/` - Stack resolution and orchestration
- `internal/sops/` - Encryption/decryption
- `internal/docker/` - Docker composition operations
