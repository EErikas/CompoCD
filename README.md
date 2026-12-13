# CompoCD

CompoCD keeps Docker Compose applications on a server in sync with a Git repository. It checks out the configured repository, starts the Compose projects it finds, and removes projects that are no longer configured.

## Before you start

- Docker Engine or Docker Desktop must be running, and the account running CompoCD must be able to access it.
- Published binaries are available for Linux and macOS on `amd64` and `arm64`; Linux packages are available as `.deb`, `.rpm`, and Alpine `.apk`.
- If you use encrypted Compose files, you will also need an age key. See [Encrypted Compose files](#encrypted-compose-files).

See the [CompoCD documentation](https://eerikas.github.io/CompoCD/) for installation, configuration, and usage guides.

## Installation

[Download CompoCD](https://eerikas.github.io/CompoCD/) and select your operating system and architecture. The page may detect them automatically; check the selections before downloading. It also links to Debian, RPM, and Alpine packages and provides a ready-to-copy `curl` or `wget` command for standalone binaries. For package-manager updates, see the [Linux package repositories](https://eerikas.github.io/CompoCD/package-repositories/) guide.

The terminal command saves the binary as `compocd`. If you download it in a browser, rename the downloaded file (for example, `compocd-linux-amd64`) to `compocd`. Then make it executable and check its version:

```bash
chmod +x compocd
./compocd -version
```

For source builds and release details, see the [developer guide](https://eerikas.github.io/CompoCD/development/).

## Building the documentation site

Install [mise](https://mise.jdx.dev/), then run:

```sh
mise install
mise run docs-setup
mise run docs-serve
```

Open the local URL printed by MkDocs. To build the deployable site into `site/`, run `mise run docs-build`.
Run `mise run go-lint`, `mise run go-build`, and `mise run yaml-lint` for the corresponding project checks.

By default, CompoCD reads `config.yaml` from the current working directory. Set `COMPOCD_CONFIG` to use a different file; relative paths are resolved from the current working directory:

```bash
COMPOCD_CONFIG=/etc/compocd/config.yaml ./compocd -run
```

Linux packages include a systemd unit for Debian/RPM distributions and an OpenRC service for Alpine. After creating `/etc/compocd/config.yaml`, enable and start the service with the command for your distribution:

```bash
# Debian or RPM-based distribution
sudo systemctl enable --now compocd

# Alpine Linux
sudo rc-update add compocd default
sudo rc-service compocd start
```

## Configuration

Create `config.yaml`:

```yaml
project:
  name: homelab
  dir: /var/lib/compocd
  refreshInterval: 300
  prune: true

git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

### Configuration fields

| Field | Required | Description |
| --- | --- | --- |
| `project.name` | No | Optional project label. |
| `project.dir` | Yes | Local directory where CompoCD checks out the repository and stores `compocd.lock`. |
| `project.refreshInterval` | Yes for `-run` | Seconds to wait between repository checks. |
| `project.prune` | No | Automatically prune unused Docker resources after reconciliation. Defaults to `true`; set to `false` to disable automatic pruning. |
| `project.sops_age_key` | No | Age private key used to decrypt encrypted Compose files. |
| `git.repo` | Yes | Git HTTPS or SSH repository URL. |
| `git.branch` | Yes | Branch to fetch and check out. |
| `git.repoPath` | Yes | Directory inside the repository to scan for Compose files. |
| `git.authType` | No | Set to `https` or `ssh` for a private repository; omit it for a public repository. |
| `git.authSecret` | For private repositories | HTTPS access token or path to an SSH private key file. |

## Repository layout

Set `git.repoPath` to the directory containing your stacks. CompoCD searches it and its subdirectories for files named `compose.yaml`.

The parent directory name becomes the Docker Compose project name:

```text
stacks/
├── traefik/
│   └── compose.yaml
├── media/
│   ├── compose.yaml
│   └── appsettings.sops.json
└── monitoring/
    └── compose.yaml
```

This layout produces Docker Compose projects named `traefik`, `media`, and `monitoring`.

The local checkout is:

```text
/var/lib/compocd/
├── .git/
├── stacks/
└── compocd.lock
```

`compocd.lock` records the project names that CompoCD most recently deployed. When a project disappears or is removed from the repository, CompoCD uses the lock file to run `docker compose down` for it.

## Usage

Choose one operation:

| Option | What it does |
| --- | --- |
| `-fetch` | Check the repository once, reconcile its Compose projects, and exit. |
| `-offline` | Reconcile the existing local checkout without fetching from Git, then exit. |
| `-prune` | Prune unused Docker resources now, without fetching or reconciling Compose projects. |
| `-run` | Repeat the check and reconciliation, waiting `project.refreshInterval` seconds between runs. |
| `-destroy` | Stop and remove managed projects, then clear their entries from `compocd.lock`. |
| `-version` | Print the CompoCD version and exit. |
| `-h` | Show help. |

For example, run one check with `./compocd -fetch`, reconcile the local checkout with `./compocd -offline`, or keep CompoCD running with `./compocd -run`.

`-offline` requires the repository to have already been checked out locally. Docker Compose may still need network access to pull images that are not available locally.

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

CompoCD sends the token as HTTP basic authentication with username `oauth2`. Replace the placeholder with your token, and do not commit real credentials to a repository.

### SSH private key

```yaml
git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/compocd_git_ed25519
```

Use an Ed25519 or RSA private key without a passphrase. Do not commit the key to a repository.

## Encrypted stack files

CompoCD can decrypt files using an age key. Keep the key out of source control. Either set `project.sops_age_key` in `config.yaml` or export `SOPS_AGE_KEY` before starting CompoCD:

```bash
export SOPS_AGE_KEY="AGE-SECRET-KEY-..."
./compocd -fetch
```

CompoCD automatically sets `SOPS_AGE_KEY` from `project.sops_age_key` when that field is configured.

Encrypted auxiliary files can be placed anywhere inside a stack directory:

```text
stacks/
└── app/
    ├── compose.yaml
    └── appsettings.sops.json
```

Keep service definitions and Compose structure in plain `compose.yaml` files. CompoCD does not decrypt `compose.sops.yaml` files.

During reconciliation, CompoCD recursively finds auxiliary files whose names contain `sops` inside the stack directory. Encrypted files are temporarily replaced with plaintext while Docker Compose loads and starts the project. After Compose applies the stack, CompoCD restores the original encrypted bytes and file modes, including when loading or startup fails.

Example age configuration in `config.yaml`:

```yaml
project:
  dir: /var/lib/compocd
  refreshInterval: 300
  sops_age_key: AGE-SECRET-KEY-...

git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/git_key
```

## Docker Compose example

The following repository entry:

```text
stacks/my-app/compose.yaml
```

with this content:

```yaml
services:
  web:
    image: nginx:latest
    ports:
      - "8080:80"
```

is reconciled by:

```bash
./compocd -fetch
docker ps
docker compose -p my-app ps
```

Use `-run` for automatic reconciliation after pushes:

```bash
./compocd -run
```

## Docker cleanup

After each reconciliation, CompoCD asks Docker to remove stopped containers and unused images, volumes, and networks. Set `project.prune: false` to disable this automatic cleanup. Run `compocd -prune` to prune manually, even when automatic pruning is disabled; this command does not need a configuration file or fetch from Git.

Cleanup can affect unused resources created by other applications on the same Docker daemon, not only resources managed by CompoCD. Back up important data and review Docker's pruning behavior before enabling it. This setting does not change the explicit cleanup performed by `-destroy`.

## Running as a service

For package and manual service setup on systemd or OpenRC, see the [installation guide](https://eerikas.github.io/CompoCD/installation/).
