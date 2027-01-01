# Operations

CompoCD runs as a series of subcommands. Each command performs a specific operation and then exits (except `run`, which loops continuously).

## Available commands

| Command | Description |
| --- | --- |
| `compocd fetch` | Check the repository once, reconcile its Compose projects, and exit. |
| `compocd offline` | Reconcile the existing local checkout without fetching from Git, then exit. |
| `compocd prune` | Prune unused Docker resources now, without fetching or reconciling Compose projects. |
| `compocd run` | Repeat the check and reconciliation, waiting `project.refreshInterval` seconds between runs. |
| `compocd destroy` | Stop and remove managed projects, including their volumes and images, then clear their entries from `compocd.lock`. |
| `compocd version` | Print the CompoCD version and exit. |
| `compocd validate` | Check the configuration file for YAML errors, unknown keys and missing required fields, then exit. |
| `compocd --help` | Show help for available commands. |
| `compocd create-config` | Create a new configuration file from command-line flags. |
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
1. Clones the configured branch into `project.dir` if no repository exists there yet (shallow, single branch)
2. Fetches `git.branch` from `origin` and resets the checkout to the fetched commit, checking out only `git.repoPath` (sparse checkout)
3. Deletes untracked files and directories in the checkout; local changes are discarded
4. Scans `git.repoPath` for `compose.yaml` files and applies them, one project at a time
5. Exits after successful reconciliation

If fetching or reconciling fails, `fetch` logs the error and exits with status 1. Under `run`, a failed cycle is logged and retried on the next interval.

### offline

The `offline` command:
1. Skips Git operations
2. Uses the existing local files
3. Applies the current local configuration to docker compose
4. Exits after reconciliation

Use `offline` when Git is unavailable or to test local changes before committing. The Docker daemon still needs network access to pull images. Local edits in the checkout are overwritten by the next `fetch` or `run` cycle.

### run

The `run` command:
1. Repeats the `fetch` cycle on an interval
2. Waits for the configured `project.refreshInterval` seconds before the next check
3. Continues running until interrupted

Send `SIGUSR1` to sync immediately instead of waiting for the interval (`kill -USR1 <pid>`). `SIGINT` and `SIGTERM` stop the loop; a sync that is already in progress finishes first.

Runs as a systemd service or daemon for continuous operation.

### prune

The `prune` command removes Docker resources that **this CompoCD instance created** and that no active stack uses any more. Anything CompoCD did not create is never touched. That includes containers you started by hand and containers from other tools, such as Unraid templates.

| Resource | Removed when |
| --- | --- |
| Containers | Stopped (exited, created or dead), and their Compose project is no longer an active stack. Exited containers of active stacks are kept, because a one-shot container (for example a migration job) would be recreated and run again on the next sync. |
| Networks | Their project is no longer an active stack, and no container uses them. |
| Volumes | Their project is no longer an active stack, and no container uses them. |
| Images | A CompoCD container used them earlier, and no container on the host uses them now. Images used by any other container, or tagged in several repositories, are kept. |

Resources labelled `io.github.eerikas.compocd.prune: "false"` are always kept (see [Labels](#labels-and-pruning)).

The command needs the configuration file, to know the instance name, and the lock file, to know the active stacks and previously used images. If there is no lock file yet, it refuses to run, because every stack would then look inactive. Run `fetch` or `run` first.

### destroy

The `destroy` command:
1. Stops all managed services
2. Removes their projects from Docker Compose, including the projects' volumes and images
3. Clears entries from `compocd.lock`

If no lock file exists, `destroy` removes the projects found in the current checkout instead.

!!! warning "destroy deletes data"
    `destroy` removes the projects' named and anonymous volumes and all images used by their services, not only the containers. Back up any data you need first. A running `compocd run` service deploys the stacks again on its next cycle, so stop it before running `destroy`.

This does not remove configuration files or Git checked-out directories.

### version

The `version` command prints the version:

```text
CompoCD 0.1.0
```

## Configuration file

The `fetch`, `offline`, `run`, `prune`, `destroy` and `validate` commands read the configuration from `--config` (or the default path: `/etc/compocd/config.yaml` on Linux, `~/compocd/config.yaml` on macOS):

```yaml
project:
  name: my-project
  dir: /var/lib/compocd/remote
  refreshInterval: 300
  prune: false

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
```

### Using the create-config command

The `create-config` command creates a new configuration file from flags. It writes to the `--config` path (or the default path):

```bash
compocd create-config \
  --config /etc/compocd/config.yaml \
  --repo-url https://github.com/example/stacks \
  --repo-path . \
  --remote-dir /var/lib/compocd/remote \
  --branch main \
  --name mystack \
  --refresh-interval 300
```

This sets up a project called `mystack` that will sync from the `example` repository's `.` path. See [Configuration](configuration.md#creating-the-configuration-with-the-cli) for all flags.

After each reconciliation with `project.prune: true`, CompoCD runs the same cleanup as [`prune`](#prune). Automatic pruning is disabled by default.

### Lock file

The lock file `compocd.lock` is stored in `/var/lib/compocd` (Linux) or `~/Library/Application Support/compocd` (macOS). Set `LOCKFILE_DIR` to use a different directory.

It is a JSON file listing the active stacks (`stacks`) and the images CompoCD's containers have used (`images`):

```json
{
  "stacks": ["app", "db"],
  "images": ["sha256:1d54…"]
}
``` Pruning uses the image list to clean up images after they are replaced, since images cannot carry labels.

## Labels and pruning

Every container, network and volume CompoCD creates gets two labels:

| Label | Value |
| --- | --- |
| `io.github.eerikas.compocd.managed` | `true` |
| `io.github.eerikas.compocd.instance` | `project.name` from the configuration (`default` if empty) |

The instance label keeps several CompoCD instances on one host, for example two repositories with different `project.name` values, from cleaning up each other's resources. If you change `project.name`, resources created under the old name are no longer recognized, and pruning leaves them alone.

External networks and volumes (`external: true`) are not labelled, because they are not CompoCD's.

**Your own labels are kept.** Labels in your Compose files (`labels:` on services, networks and volumes) are applied as usual. If one of your labels uses the same key as a CompoCD label, CompoCD's value wins, so a stack cannot mark itself as unmanaged.

Adding CompoCD's labels never recreates existing containers. Existing containers get the labels the next time Compose recreates them, for example on an image or configuration change. Docker cannot relabel existing networks and volumes, so ones created before this version stay unlabelled and are never pruned.

**Opting out.** To keep a resource out of pruning, label it in the Compose file. `"false"`, `"no"`, `"off"` and `"0"` are accepted:

```yaml
services:
  db:
    image: postgres:17
    labels:
      io.github.eerikas.compocd.prune: "false"
volumes:
  db-data:
    labels:
      io.github.eerikas.compocd.prune: "false"
```

!!! warning "The opt-out label only affects pruning"
    Removing a stack from Git, or running `destroy`, still deletes the stack's volumes and images, whatever their labels. See [destroy](#destroy).

## External networks and volumes

Compose projects can reference networks and volumes that were created outside the CompoCD reconciliation cycle. External resources must already exist on the Docker host before CompoCD runs.

```yaml
# In your compose.yaml
networks:
  proxy-net:
    external: true

volumes:
  caddy_data:
    external: true
```

CompoCD does not create or remove external networks or volumes. It only references them by name in your Compose configuration. Volumes that are not marked `external` are created by the project and removed with it.

## Common operational tasks

### Check current status

```sh
# Test with local configuration
compocd offline

# List all Compose projects on the host (managed projects are listed in compocd.lock)
docker compose ls
```

### Update configuration

Edit the configuration file, check it with `compocd validate`, and restart the service:

```bash
sudo systemctl restart compocd
```

### Manual image pulling

CompoCD does not pull images on every cycle; images that already exist locally are reused unless the service sets `pull_policy`. To update an image with an unchanged tag, pull it manually and trigger a sync:

```sh
# Pull images manually
docker compose -f /path/to/compose.yaml pull
```

### Restart a service

```sh
docker compose -f /path/to/compose.yaml restart <service>
```

### View logs

The packaged systemd and OpenRC services write to `/var/log/compocd.log` and `/var/log/compocd.err`. The macOS launchd agent writes to `~/Library/Logs/compocd/stdout.log` and `stderr.log`.

## Security considerations

- Configuration files may contain secrets (tokens, SSH key paths, age keys)
- Use appropriate permissions: `chmod 600 /etc/compocd/config.yaml`
- Monitor the configuration file for changes
- Ensure Docker daemon is secure

## Git credentials

CompoCD uses a built-in Git client and does not use Git credential helpers. For non-interactive access to a private repository, use an SSH key or an HTTPS token:

```yaml
git:
  repo: git@github.com:org/repository.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /etc/compocd/id_ed25519
```
