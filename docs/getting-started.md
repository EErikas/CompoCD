## Getting started

### Installation methods

CompoCD can be installed via:

- **Package managers**: APT, DNF, Zypper, APK (Linux), Homebrew (macOS)
- **Unraid plugin**: installed from the Unraid plugin manager
- **Direct download**: Binaries for Linux and macOS
- **From source**: Build yourself using the Go command

Complete installation steps are in the [installation guide](installation/index.md).

### Quick start example

CompoCD deploys what is in your Git repository, not local files. Create a configuration (see [Configuration](configuration.md)) with `git.repoPath: stacks`, then add a stack directory under `stacks/` in your repository.

Most basic example is a simple static website using Nginx on port 8080, in `stacks/web/compose.yaml`:

```yaml
# stacks/web/compose.yaml
services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"
    volumes:
      - ./website:/usr/share/nginx/html
```

Create `stacks/web/website/index.html`, then commit and push:

```bash
mkdir -p stacks/web/website
echo '<h1> Hello from Docker!</h1>' > stacks/web/website/index.html
git add stacks/web
git commit -m "Add web stack"
git push
```

Now fetch the repository and launch your stack:

```bash
compocd fetch   # or run compocd run
```

Then visit http://localhost:8080 in your browser.

## Commands reference

To list all available commands:

```bash
compocd --help
compocd fetch --help
compocd run --help
```

## Basic concepts

### Project directory

CompoCD clones your repository into `project.dir`. There is no default in the configuration file; `compocd create-config` uses `/var/lib/compocd/remote` on Linux. All Docker Compose projects are managed from this location. Do not point `project.dir` at the lock-file directory (`/var/lib/compocd` itself), because each fetch deletes untracked files in the checkout.

### Stack discovery

CompoCD searches for files named `compose.yaml` (not `compose.yml`) in the directory specified by `git.repoPath` and its subdirectories. Each parent directory name becomes a Docker Compose project name. A `compose.yaml` directly in `git.repoPath` becomes the `compocd-shared` project.

### Reconciliation cycle

1. CompoCD fetches the latest changes from Git
2. It scans for Compose files in the repository
3. Each project is brought up, one at a time, through the built-in Docker Compose library (`compocd-shared` first)
4. Unused resources are pruned (if enabled)
5. The cycle repeats after `refreshInterval` seconds

If a project fails to start, the remaining projects and the prune step are skipped until the next cycle.

## Example configurations

### Simple web stack

```yaml
project:
  name: production
  dir: /var/lib/compocd/remote
  refreshInterval: 300

git:
  repo: https://github.com/example/production-stacks.git
  branch: main
  repoPath: services
```

Repository structure:

```text
services/
├── frontend/
│   └── compose.yaml  # React app
├── api/
│   └── compose.yaml  # Node.js API
└── database/
    ├── compose.yaml  # PostgreSQL
    └── init.sql
```

### Multi-service stack

Services can communicate over either a shared network or the default Docker bridge network:

```yaml
services:
  proxy:
    image: caddy:latest
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./caddy/Caddyfile:/etc/caddy/Caddyfile
      - caddy_data:/data
      - caddy_config:/config

  dashboard:
    image: gethomepage/dashboard
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
```

Services that need to communicate with each other over their internal network do not publish their ports to the outside host. They only expose ports to the rest of the application inside the internal network.

### Using external networks

Services can reference external networks created outside the Compose project:

```yaml
services:
  web:
    image: nginx:alpine
    networks:
      - proxy-net
    volumes:
      - ./config:/etc/nginx

networks:
  proxy-net:
    external: true
```

The external network must already exist before CompoCD runs. CompoCD does not create or remove external networks or volumes; it only references them by name.

### With private repository

```yaml
git:
  repo: git@github.com:company/private-stacks.git
  branch: production
  repoPath: k8s
  authType: ssh
  authSecret: /run/secrets/git_key
```

### With encrypted secrets

```yaml
project:
  name: app
  dir: /var/lib/compocd/remote
  refreshInterval: 300
  sops_age_key: AGE-SECRET-KEY-...

git:
  repo: https://github.com/company/app-config.git
  branch: main
  repoPath: stacks
```

See [Configuration](configuration.md) for all options.
See [Encrypted files](encrypted-files.md) for secret management.

## Running as a service

The Debian/Ubuntu and RPM packages include a systemd service for Linux:

```bash
# Enable and start
sudo systemctl enable --now compocd

# View logs (the packaged unit writes to log files, not the journal)
sudo tail -f /var/log/compocd.log /var/log/compocd.err

# Check status
systemctl status compocd
```

For macOS (`compocd install-service`) and manual setup, see the [manual installation guide](installation/manual.md#manual-service-setup-standalone-binaries).

## Docker cleanup

CompoCD can automatically prune unused Docker resources after each reconciliation. It is disabled by default:

```yaml
project:
  prune: true  # Default: false
```

To prune manually (no configuration file needed):

```bash
compocd prune
```

Pruning only touches resources CompoCD created: stopped containers, networks and volumes of stacks that are no longer in the repository, and images its containers no longer use. Containers and volumes you created yourself are never removed. See [Labels and pruning](operations.md#labels-and-pruning).

## Troubleshooting

### Check logs

```bash
# Packaged systemd/OpenRC service
sudo tail -f /var/log/compocd.log /var/log/compocd.err

# macOS launchd agent (compocd install-service)
tail -f ~/Library/Logs/compocd/stdout.log ~/Library/Logs/compocd/stderr.log

# Or run in foreground
compocd run
```

### Common issues

**Repository not found:**
- Verify GitHub access token if using private repo
- Check the repository URL in configuration
- Run `compocd validate` to check the configuration file

**Permission denied on Docker:**
- Add the user to the docker group
- Or ensure the service runs as a user with Docker access

**Images fail to pull:**
- Ensure `docker login` is configured before running
- Check registry credentials in your environment

## Next steps

- Learn about [stack organization](stacks.md)
- Configure [encrypted files](encrypted-files.md) for sensitive data
- Set up [continuous operation](operations.md) for production
- Explore advanced [configuration options](configuration.md)

## Getting help

- Review the [configuration reference](configuration.md)
- Check [deployment patterns](stacks.md) for different setups
- See the [operations guide](operations.md) for running CompoCD
