# Operations

CompoCD runs as a series of subcommands. Each command performs a specific operation and then exits (except `run`, which loops continuously).

## Available commands

| Command | Description |
| --- | --- |
| `compocd fetch` | Check the repository once, reconcile its Compose projects, and exit. |
| `compocd offline` | Reconcile the existing local checkout without fetching from Git, then exit. |
| `compocd prune` | Prune unused Docker resources now, without fetching or reconciling Compose projects. |
| `compocd run` | Repeat the check and reconciliation, waiting `project.refreshInterval` seconds between runs. |
| `compocd destroy` | Stop and remove managed projects, then clear their entries from `compocd.lock`. |
| `compocd version` | Print the CompoCD version and exit. |
| `compocd --help` | Show help for available commands. |
| `compocd create-config` | Create a new configuration file interactively. |
| `compocd install-service` | Install launchd service (macOS only). |

## Running commands

For example:

```sh
compocd fetch
compocd offline
compocd run
```

## Command details

### fetch

The `fetch` command:
1. Clones the configured repository into `project.dir`
2. Runs `git fetch` and fast-forwards to the latest commit
3. Scans `git.repoPath` for Compose files
4. Applies the changes to docker compose
5. Exits after successful reconciliation

A failed fetch doesn't crash the service - it logs and retries on the next interval.

### offline

The `offline` command:
1. Skips Git operations
2. Uses the existing local files
3. Applies the current local configuration to docker compose
4. Exits after reconciliation

Use `offline` when Git is unavailable or to test local changes before committing. The Docker daemon still needs network access to pull images.

### run

The `run` command:
1. Repeats the `fetch` cycle on a interval
2. Waits for the configured `project.refreshInterval` seconds before the next check
3. Continues running until interrupted

Runs as a systemd service or daemon for continuous operation.

### prune

The `prune` command:
1. Removes stopped containers, unused images, networks, and volumes
2. Does not require a repository checkout
3. Runs with no configuration file or Git access
4. Exits after pruning

Use when Docker disk space becomes tight. Be careful - it removes resources also used by other projects.

### destroy

The `destroy` command:
1. Stops all managed services
2. Removes their projects from Docker Compose
3. Clears entries from `compocd.lock`

This does not remove configuration files or Git checked-out directories. Only the Docker Compose projects managed by CompoCD are removed.

### version

The `version` command prints version information in standard format:

```text
CompoCD 0.1.0 abc123def, built 2025-01-15T10:30:00Z
```

## Configuration file

Each command reads the configuration from `--config` (or the default path):

```yaml
project:
  name: my-project
  dir: /var/lib/compocd
  refreshInterval: 300
  prune: true

git:
  repo: https://github.com/example/project
  branch: main
  repoPath: stacks
```

### Using the --config flag

You can specify a custom configuration file path with the `--config` (or `-c`) flag:

```bash
# Using absolute path
compocd --config /etc/compocd/config.yaml fetch

# Using relative path (resolved from current working directory)
compocd --config ./my-config.yaml fetch

# Using environment variable
COMPOCD_CONFIG=/path/to/config.yaml compocd fetch
```

### Using the create-config command

The `create-config` command creates a new configuration file with the specified settings interactively or via flags:

```bash
# Create non-interactively with flags
compocd create-config \
  --repo-url https://github.com/example/stacks \
  --repo-path . \
  --remote-dir /var/lib/compocd \
  --branch main \
  --name mystack \
  --refresh-interval 300
```

This sets up a project called `mystack` that will sync from the `example` repository's `.` path.

### Git for systemd

Use an SSH key or credential helper for non-interactive Git:

```yaml
git:
  repo: git@github.com:org/repository.git
  authType: ssh
  authSecret: /etc/compocd/git-credentials
```

After each reconciliation, CompoCD asks Docker to remove stopped containers and unused images, volumes, and networks. Set `project.prune: false` to disable this automatic cleanup.

## External networks and volumes

Compose projects can reference networks and volumes that were created outside the CompoCD reconciliation cycle. External resources must already exist on the Docker host before CompoCD runs.

```yaml
# In your compose.yaml
networks:
  proxy-net:
    external: true

volumes:
  caddy_data:
```

CompoCD does not create or remove external networks or volumes. It only references them by name in your Compose configuration.

## Common operational tasks

### Check current status

```sh
# Test with local configuration
compocd offline

# List all managed projects
docker compose ls
```

### Update configuration

Edit the configuration file and restart the service:

```bash
sudo systemctl restart compocd
```

### Manual image pulling

```sh
# Pull images manually
docker compose -f /path/to/compose.yaml pull
```

### Restart a service

```sh
docker compose -f /path/to/compose.yaml restart <service>
```

### Alternative method: Manual PID file removal

If the PID file doesn't clean up:

```bash
rm /var/run/compocd.pid
```

## Security considerations

- Configuration files may contain secrets (tokens, SSH keys)
- Use appropriate permissions: `chmod 600 /etc/compocd/config.yaml`
- Monitor the configuration file for changes
- Ensure Docker daemon is secure

## Git credentials

Use an SSH key or credential helper for non-interactive Git:

```yaml
git:
  repo: git@github.com:org/repository.git
  authType: ssh
  authSecret: /etc/compocd/git-credentials
```
