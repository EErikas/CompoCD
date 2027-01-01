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

**Problem:** CompoCD can't find your configuration (`Failed to find config file`).

**Solution:**
```bash
# Check default location (Linux)
ls -la /etc/compocd/config.yaml

# Check default location (macOS)
ls -la ~/compocd/config.yaml

# Or specify a custom location
compocd --config /path/to/config.yaml fetch
```

### Configuration errors

**Problem:** A setting seems to be ignored, or CompoCD fails with an unclear error.

**Solution:** Run `compocd validate` (add `--config` if needed). Other commands silently ignore unknown keys such as a misspelled `repoPth`; `validate` reports them along with YAML syntax errors and missing required fields:

```bash
compocd validate --config /etc/compocd/config.yaml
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

CompoCD uses a built-in Git client, so Git credential helpers and `~/.gitconfig` are not used. Use `git.authType`/`git.authSecret` instead. For SSH, the private key must not have a passphrase, and the Git server's host key must be in the `known_hosts` file of the account running CompoCD (for example `/root/.ssh/known_hosts` for the packaged service):

```bash
ssh-keyscan github.com | sudo tee -a /root/.ssh/known_hosts
```

## Stack deployment issues

### Services fail to start

**Problem:** Compose stacks fail to deploy.

**Solution:**
```bash
# Check service logs
docker compose -f /var/lib/compocd/remote/stacks/web-app/compose.yaml logs

# Verify configuration
docker compose -f /var/lib/compocd/remote/stacks/web-app/compose.yaml config

# Test manually
cd /var/lib/compocd/remote/stacks/web-app
docker compose up
```

Paths assume `project.dir: /var/lib/compocd/remote` and `git.repoPath: stacks`. Running `docker compose` manually does not decrypt SOPS files.

## Encrypted files

CompoCD can decrypt stack files with SOPS and an age key. Keep the private key out of source control. Configure it with `project.sops_age_key` or export `SOPS_AGE_KEY` before starting CompoCD:

```sh
export SOPS_AGE_KEY="AGE-SECRET-KEY-..."
compocd fetch
```

If a file is not decrypted, check its name: it must contain `sops`, and names ending in `.sops.yaml` or `.sops.yml` are skipped. See [Encrypted files](encrypted-files.md#which-files-are-decrypted).

## Operational issues

### Partial deployment

**Problem:** Some services updated but others not.

**Cause:** Projects are applied one at a time. When one project fails to start, CompoCD stops the cycle; the remaining projects and pruning are skipped until the next cycle.

**Solution:**
```bash
# Check logs for the failing project
sudo tail -n 100 /var/log/compocd.log /var/log/compocd.err

# Fix it in Git, then reconcile again
compocd fetch
```

### Removed stacks are not torn down

**Problem:** A stack directory was removed from Git, but its containers keep running.

**Solution:** Check that `project.dir` is not the lock-file directory (`/var/lib/compocd` on Linux). Each fetch deletes untracked files in the checkout, which would delete `compocd.lock`. Use a subdirectory such as `/var/lib/compocd/remote`.

## Getting help

If you need help, gather this information:

```bash
# Version
compocd version

# Configuration
cat /etc/compocd/config.yaml

# Logs (packaged systemd/OpenRC service)
sudo tail -n 100 /var/log/compocd.log /var/log/compocd.err

# Docker state
docker system df
docker ps -a

# Repository state (project.dir)
cd /var/lib/compocd/remote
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