## Getting started

### Installation methods

CompoCD can be installed via:

- **Package managers**: APT, DNF, APK (Linux), Homebrew (macOS)
- **Direct download**: Binary archives for Linux and macOS
- **From source**: Build yourself using the Go command

Complete installation steps are in the installation guide.

### Quick start example

Most basic example is a simple static website using Nginx on port 8080:

```yaml
# stack.yaml
services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"
    volumes:
      - ./website:/usr/share/nginx/html
```

Create `./website/index.html`:

```bash
mkdir website
echo '<h1> Hello from Docker!</h1>' > website/index.html
```

Now build, run, and launch your stack:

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

CompoCD clones your repository into `project.dir` (default: `/var/lib/compocd`). All Docker Compose projects are managed from this location.

### Stack discovery

CompoCD searches for files named `compose.yaml` in the directory specified by `git.repoPath`. Each parent directory becomes a Docker Compose project name.

### Reconciliation cycle

1. CompoCD fetches the latest changes from Git
2. It scans for Compose files in the repository
3. Docker Compose commands are run to deploy/update services
4. Unused resources are pruned (if enabled)
5. The cycle repeats after `refreshInterval` seconds

## Example configurations

### Simple web stack

```yaml
project:
  name: production
  dir: /var/lib/compocd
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
  dir: /var/lib/compocd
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

The installation package includes a systemd service for Linux:

```bash
# Enable and start
sudo systemctl enable --now compocd

# View logs
sudo journalctl -u compocd -f

# Check status
systemctl status compocd
```

For macOS and manual setup, see the [Installation guide](installation.md#manual-service-setup).

## Docker cleanup

CompoCD can automatically prune unused Docker resources after each reconciliation:

```yaml
project:
  prune: true  # Default
```

To prune manually:

```bash
compocd prune
```

The built-in auto-prune removes stopped containers, unused images, and orphaned networks.

## Troubleshooting

### Check logs

```bash
# Systemd service
sudo journalctl -u compocd -f

# Or run in foreground
compocd run
```

### Common issues

**Repository not found:**
- Verify GitHub access token if using private repo
- Check the repository URL in configuration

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
