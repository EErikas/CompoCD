# CompoCD Troubleshooting

This guide covers common issues and their solutions when running CompoCD.

## Commands reference

To list all available commands:

```bash
compocd --help
compocd fetch --help
compocd run --help
```

## Docker issues

### Docker permission denied

**Problem:** `permission denied while trying to connect to Docker daemon`

**Solution:**
```bash
# Add user to docker group
sudo usermod -aG docker $USER

# Apply changes (logout/login or new shell)
newgrp docker

# Or restart Docker service
sudo systemctl restart docker
```

### Docker daemon not running

**Problem:** Cannot connect to Docker daemon.

**Solution:**
```bash
# Check Docker status
sudo systemctl status docker

# Start Docker
sudo systemctl start docker

# Enable at boot
sudo systemctl enable docker
```

## Configuration issues

### Configuration file not found

**Problem:** CompoCD can't find your configuration.

**Solution:**
```bash
# Check default location
ls -la config.yaml

# Specify custom location
COMPOCD_CONFIG=/etc/compocd/config.yaml compocd fetch

# Or use absolute path
compocd --config /etc/compocd/config.yaml fetch
```

## Git and repository issues

### Repository clone fails

**Problem:** `failed to clone repository`

**Solution:**
```bash
# Test Git access manually
git clone https://github.com/youruser/yourrepo.git /tmp/test-clone

# For private repositories, check authentication
git ls-remote https://github.com/youruser/private-repo.git
```

## Stack deployment issues

### Services fail to start

**Problem:** Compose stacks fail to deploy.

**Solution:**
```bash
# Check service logs
docker compose -f /var/lib/compocd/stacks/web-app/compose.yaml logs

# Verify configuration
docker compose -f /var/lib/compocd/stacks/web-app/compose.yaml config

# Test manually
cd /var/lib/compocd/stacks/web-app
docker compose up
```

## Encrypted files

CompoCD can decrypt stack files with SOPS and an age key. Keep the private key out of source control. Configure it with `project.sops_age_key` or export `SOPS_AGE_KEY` before starting CompoCD:

```sh
export SOPS_AGE_KEY="AGE-SECRET-KEY-..."
compocd fetch
```

## Operational issues

### Partial deployment

**Problem:** Some services updated but others not.

**Solution:**
```bash
# Reconcile again
compocd fetch

# Check logs for errors
sudo journalctl -u compocd -f

# Manually step through deployment
cd /var/lib/compocd/stacks/your-stack
docker compose down
docker compose up -d
```

## Getting help

If you need help, gather this information:

```bash
# Version
compocd version

# Configuration
cat /etc/compocd/config.yaml

# Logs
sudo journalctl -u compocd -n 100

# Docker state
docker system df
docker ps -a

# Repository state
cd /var/lib/compocd
git status
git log --oneline -10
```

### Reporting issues

When reporting issues, include:
- CompoCD version (`compocd version`)
- Your configuration (secrets redacted)
- Docker version (`docker --version`)
- Complete error output from logs
- System information (`uname -a`)