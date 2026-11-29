# CompoCD

CompoCD is a small Go GitOps agent for Docker Compose. It:

- clones or fetches a Git repository;
- checks out a configured path from the repository;
- discovers `compose.yaml` and `compose.sops.yaml` files;
- starts each Compose project with Docker Compose;
- removes projects that are no longer present;
- optionally decrypts SOPS files with an age key;
- prunes unused Docker containers, images, volumes, and networks.

## Requirements

- Docker Engine or Docker Desktop with a running Docker daemon
- Access to the Docker CLI context used by CompoCD
- Go 1.27 or later when building from source
- SOPS encryption support only when using `*.sops.yaml` or `*.sops.yml`

## Installation

### Download a release

Release binaries are built for Linux and macOS on `amd64` and `arm64`.

```bash
chmod +x compocd-linux-amd64
./compocd-linux-amd64 -run
```

### Build from source

```bash
git clone https://github.com/EErikas/CompoCD.git
cd CompoCD
go build -o compocd ./cmd
./compocd -run
```

CompoCD reads `stack.yaml` from the current working directory. Run the binary from the directory containing that file.

## Configuration

Create `stack.yaml`:

```yaml
project:
  name: homelab
  dir: /srv/compocd
  refreshInterval: 300

git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

### Configuration fields

| Field | Required | Description |
| --- | --- | --- |
| `project.name` | No | Logical project name. It is not used by the Git or Docker discovery logic. |
| `project.dir` | Yes | Local directory used for the Git checkout and `compocd.lock`. |
| `project.refreshInterval` | Yes for `-run` | Seconds between repository checks. |
| `project.sops_age_key` | No | Age private key used to decrypt SOPS Compose files. |
| `git.repo` | Yes | Git HTTPS or SSH repository URL. |
| `git.branch` | Yes | Branch to fetch and check out. |
| `git.repoPath` | Yes | Repository-relative directory to checkout and scan for Compose files. |
| `git.authType` | No | Authentication mode: `https`, `ssh`, or omitted for no authentication. |
| `git.authSecret` | For authentication | HTTPS access token or path to an SSH private key file. |

## Repository layout

Set `git.repoPath` to the directory containing the stacks. CompoCD recursively searches it for files named exactly `compose.yaml`, `compose.sops.yaml`, or `compose.sops.yml`.

The parent directory name becomes the Docker Compose project name:

```text
stacks/
├── traefik/
│   └── compose.yaml
├── media/
│   ├── compose.yaml
│   └── compose.sops.yaml
└── monitoring/
    └── compose.yaml
```

This layout produces Docker Compose projects named `traefik`, `media`, and `monitoring`.

The local checkout is:

```text
/srv/compocd/
├── .git/
├── stacks/
└── compocd.lock
```

`compocd.lock` records the project names that CompoCD most recently deployed. When a project disappears or is removed from the repository, CompoCD uses the lock file to run `docker compose down` for it.

## Usage

Choose exactly one mode:

```bash
./compocd -fetch
./compocd -run
./compocd -destroy
```

| Option | Behavior |
| --- | --- |
| `-fetch` | Fetch once, start or update discovered stacks, prune Docker resources, then exit. |
| `-run` | Run continuously: fetch, reconcile stacks, wait `refreshInterval`, and repeat. |
| `-destroy` | Stop and remove projects recorded in `compocd.lock`, then exit. |

Run a one-time reconciliation:

```bash
./compocd -fetch
```

Run CompoCD continuously:

```bash
./compocd -run
```

Stop all managed projects:

```bash
./compocd -destroy
```

Running `-destroy` also writes an empty stack list to `compocd.lock`.

## Authentication examples

### Public repository

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
  authType: ""
```

### HTTPS access token

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
  authType: https
  authSecret: ghp_example_personal_access_token
```

CompoCD sends the token as HTTP basic authentication with username `oauth2`.

### SSH private key

```yaml
git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/compocd_git_ed25519
```

The SSH key must use the default Ed25519/RSA format supported by the Go SSH library. CompoCD loads the key without a passphrase.

## SOPS examples

Keep the age key out of source control. Either set `project.sops_age_key` from a secret-managed `stack.yaml`, or export `SOPS_AGE_KEY` before starting CompoCD:

```bash
export SOPS_AGE_KEY="AGE-SECRET-KEY-..."
./compocd -fetch
```

CompoCD automatically sets `SOPS_AGE_KEY` from `project.sops_age_key` when that field is configured.

An encrypted Compose file can be placed alongside a normal Compose file:

```text
stacks/
└── app/
    ├── compose.yaml
    └── compose.sops.yaml
```

For each project, CompoCD decrypts SOPS files into temporary YAML files and removes those temporary files after Docker Compose loads the project.

Example age configuration in `stack.yaml`:

```yaml
project:
  dir: /srv/compocd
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

## Docker pruning

After starting the discovered projects, CompoCD asks Docker to prune:

- stopped containers;
- unused images;
- unused volumes;
- unused networks.

Review Docker pruning settings before running CompoCD on a host that uses volumes or images shared outside Compose.

## Running as a service

Run once manually:

```bash
/opt/compocd/compocd -fetch
```

Run continuously:

```bash
/opt/compocd/compocd -run
```

### Linux with systemd

Create `/etc/systemd/system/compocd.service`:

```ini
[Unit]
Description=CompoCD Docker Compose reconciliation
After=docker.service
Requires=docker.service

[Service]
Type=simple
WorkingDirectory=/opt/compocd
ExecStart=/opt/compocd/compocd -run
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Start it with:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now compocd
sudo systemctl status compocd
```

### Alpine Linux with OpenRC

Alpine uses OpenRC rather than systemd. Install and start Docker, then place the CompoCD binary and `stack.yaml` in `/opt/compocd`:

```sh
sudo apk add docker
sudo rc-update add docker default
sudo rc-service docker start
```

Create `/etc/init.d/compocd`:

```sh
#!/sbin/openrc-run

name="CompoCD Docker Compose reconciliation"
command="/opt/compocd/compocd"
command_args="-run"
command_background="yes"
directory="/opt/compocd"
pidfile="/run/${RC_SVCNAME}.pid"

depend() {
    need docker
}
```

Make the script executable and enable/start the service:

```sh
sudo chmod +x /etc/init.d/compocd
sudo rc-update add compocd default
sudo rc-service compocd start
sudo rc-service compocd status
```

To follow logs, use the system logging configured on your Alpine installation (for example, `logread -f` when using BusyBox syslog). Stop the service with `sudo rc-service compocd stop`.

Both service examples run CompoCD in continuous `-run` mode. Ensure the service account can access the Docker daemon and that `/opt/compocd/stack.yaml` contains the correct configuration. Keep Git credentials and SOPS age keys protected; avoid storing secrets in world-readable configuration files.
