# Configuration

CompoCD uses a YAML configuration file to set up the repository and local directory. You can create it with the CLI or by editing the file directly.

## Creating the configuration with the CLI

Use the `create-config` command to generate an initial configuration:

```bash
compocd create-config --config /path/to/config.yaml --repo-url https://github.com/example/homelab.git --repo-path stacks
```

The `create-config` command requires the `--repo-url` and `--repo-path` flags and writes the file to the path given by `--config` (or the default path below) with mode `0600`. Optional flags:

| Flag | Default | Description |
| --- | --- | --- |
| `--name` | `CompoCD` | Project label. |
| `--remote-dir` | `/var/lib/compocd/remote` (Linux), `~/Library/Application Support/compocd/remote` (macOS) | Local directory where the repository is checked out (`project.dir`). |
| `--refresh-interval` | `300` | Sync interval in seconds. |
| `--prune` | `false` | Enable automatic pruning. |
| `--branch` | `main` | Branch to track. |
| `--sops-age-key` | empty | Age private key for encrypted files. |
| `--auth-type`, `--auth-secret` | empty | `https` or `ssh` and the matching token or key path. Must be used together. |


## Creating the configuration by editing

You can also create the configuration file manually. By default, CompoCD reads it from:

- Linux: `/etc/compocd/config.yaml`
- macOS: `~/compocd/config.yaml`

Every command accepts `--config` (or `-c`) to use a different file:

```sh
compocd --config /path/to/config.yaml run
```

## Validating the configuration

Run `compocd validate` (with `--config` if needed) to check the file without applying it. It reports YAML syntax errors, unknown keys (for example a misspelled `repoPth`), missing required fields, a `refreshInterval` that is not greater than 0, and an `authType` without `authSecret`. It exits with a non-zero status if a problem is found.

Other commands do not validate the file: unknown keys are silently ignored and missing fields only fail when they are used.

## Configuration file layout

The configuration file should begin with the `project` section which defines any directories and paths,

```yaml
project:
  name: homelab
  dir: /var/lib/compocd/remote
  refreshInterval: 300
  prune: false
```

| Field | Required | Description |
| --- | --- | --- |
| `project.name` | No | Optional project label. |
| `project.dir` | Yes | Local directory where CompoCD checks out the repository. Use an absolute path; `~` is not expanded. |
| `project.refreshInterval` | Yes | Seconds to wait between repository checks in `run`. Must be greater than 0. |
| `project.prune` | No | Automatically prune unused Docker resources after reconciliation. Defaults to `false`. Only resources this CompoCD instance created are removed; see [Labels and pruning](operations.md#labels-and-pruning). |
| `project.sops_age_key` | No | Age private key used to decrypt encrypted files. |

!!! warning "Keep `project.dir` separate from the lock file"
    Each fetch resets the checkout and deletes untracked files in it. Do not set `project.dir` to the lock-file directory (`/var/lib/compocd` on Linux, `~/Library/Application Support/compocd` on macOS), or `compocd.lock` is deleted on every fetch and removed stacks are no longer torn down. Use a subdirectory such as `/var/lib/compocd/remote` (macOS: `/Users/<you>/Library/Application Support/compocd/remote`).

## Lock file location

CompoCD records the deployed project names in `compocd.lock`. It is stored in the library directory, independent of `project.dir`:

- Linux: `/var/lib/compocd/compocd.lock`
- macOS: `~/Library/Application Support/compocd/compocd.lock`

Set the `LOCKFILE_DIR` environment variable to store the lock file in a different directory.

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
| `git.repoPath` | Yes | Directory inside the repository to scan for Compose files. Only this directory is checked out (sparse checkout); use `.` for the whole repository. |
| `git.authType` | No | Set to `https` or `ssh` for a private repository; omit it for a public repository. |
| `git.authSecret` | For private repositories | HTTPS access token or path to an SSH private key file. |

CompoCD uses a built-in Git client (no `git` binary needed). It does not use Git credential helpers or `~/.gitconfig`.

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

The token is sent with HTTP basic authentication using the username `oauth2`.

### SSH private key

```yaml
git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/compocd_git_ed25519
```

Use an Ed25519 or RSA private key without a passphrase. CompoCD connects as the SSH user `git`. Keep the key outside source control and protect it from unauthorized access.
