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

- **Clone/Pull**: Uses `git` commands to clone or pull the repository
- **Authentication**: Supports HTTPS tokens and SSH keys
- **Branch tracking**: Monitors the specified branch for changes

The repository is checked out to `project.dir` specified in the configuration.

### Stack discovery

CompoCD scans the repository for Compose files:

- **File naming**: Looks for files named `compose.yaml` (and optionally `compose.yml`)
- **Recursive search**: Searches `git.repoPath` and all subdirectories
- **Project naming**: Uses the parent directory name as the Compose project name

### Composition engine

The core reconciliation logic:

1. **Discovery**: Find all `compose.yaml` files in the repository
2. **Planning**: Determine which services need update/create/destroy
3. **Execution**: Run appropriate `docker compose` commands
4. **Cleanup**: Remove resources from deleted compose files

### Docker integration

CompoCD shells out to Docker Compose for all operations:

- `docker compose up` - Start/update services
- `docker compose down` - Stop and remove services
- `docker compose pull` - Pull container images
- Standard Docker CLI commands for advanced operations

### Encryption support

For sensitive configuration files:

- **SOPS integration**: Decrypts files at startup using age keys
- **Selective encryption**: Only files with `sops` in name are decrypted
- **Temporary plaintext**: Decrypted files exist only in memory/during execution

## Configuration system

Configuration is read from YAML:

- **Location**: Defaults to `config.yaml` in current directory
- **Override**: Set `COMPOCD_CONFIG` environment variable
- **Validation**: Required fields are checked at startup

## Command structure

CompoCD uses a CLI with subcommands:

- `fetch` - Single fetch and reconcile, then exit
- `offline` - Parse local files without Git
- `run` - Continuous reconciliation mode
- `prune` - Clean up unused Docker resources
- `destroy` - Remove all managed projects
- `version` - Print version information

## State management

### Lock file

CompoCD maintains a lock file to track deployed projects:

- **Location**: `compocd.lock` in the working directory
- **Purpose**: Records which projects are managed
- **Usage**: Helps clean up when projects are removed from Git

## Service modes

### One-shot mode (`fetch`)

1. Fetches latest changes
2. Reconciles once
3. Exits

### Daemon mode (`run`)

1. Runs reconciliation loop
2. Waits `refreshInterval` seconds
3. Repeats continuously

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

- SOPS age keys are decrypted at startup
- Decrypted files exist in temporary memory
- Original encrypted files remain in Git

### Docker access

CompoCD requires access to the Docker daemon, which means:

- Root or docker group membership needed
- Equivalent to root access on the host

## Performance considerations

### Large repositories

- Shallow clones (`--depth=1`) reduce download time
- Local caching reduces network traffic
- Parallel operations for multiple services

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

See the [Development guide](development.md) for more information.