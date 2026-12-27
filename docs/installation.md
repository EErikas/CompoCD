# Installation

Docker Engine or Docker Desktop must be running, and the account running CompoCD must be able to access it.

## Linux

For Linux users, we recommend using your distribution's package manager to install CompoCD.

### Debian and Ubuntu (APT)

Add the repository signing key and source:

```sh
curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc \
  | gpg --dearmor --yes -o /usr/share/keyrings/compocd-archive-keyring.gpg

echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/compocd-archive-keyring.gpg] https://github.com/EErikas/CompoCD/releases/latest/download ./" \
  > /etc/apt/sources.list.d/compocd.list

apt update
apt install compocd
```

The package includes a systemd unit that runs `/usr/bin/compocd` with `/etc/compocd/config.yaml`. Enable and start the service:

```sh
sudo systemctl enable --now compocd
```

### Fedora, Rocky Linux, AlmaLinux (DNF)

```sh
tee /etc/yum.repos.d/compocd.repo >/dev/null <<'EOF'
[compocd]
name=CompoCD
baseurl=https://eerikas.github.io/CompoCD/rpm/
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc
EOF

dnf install compocd
```

The package includes a systemd unit. Enable and start the service:

```sh
sudo systemctl enable --now compocd
```

### Alpine Linux (APK)

```sh
install -d -m 0755 /etc/apk/keys
curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd.rsa.pub -o /etc/apk/keys/compocd.rsa.pub
echo "v3 https://eerikas.github.io/CompoCD/alpine/stable/main" >> /etc/apk/repositories
apk update
apk add compocd
```

The package includes an OpenRC service:

```sh
sudo rc-update add compocd default
sudo rc-service compocd start
```

## macOS

### Homebrew

**Note:** Homebrew is only available for macOS. Linux users should use the distribution-specific instructions above.

```sh
brew install --cask EErikas/tap/compocd
```

## Standalone binary

If your distribution is not listed, or you prefer a standalone binary, download it from the [download page](index.md).

Select your operating system and architecture on the download page. Rename the file to `compocd`, make it executable, and verify:

```sh
chmod +x compocd
./compocd version
```

By default, CompoCD reads `config.yaml` from the current working directory. Set `COMPOCD_CONFIG` to use a different file:

```sh
COMPOCD_CONFIG=/etc/compocd/config.yaml ./compocd run
```

## Service setup

For production deployments, run CompoCD as a system service. Linux package installations (APT, DNF, APK) include service files that run `/usr/bin/compocd` with `/etc/compocd/config.yaml`.

### Linux with systemd

The package manager installs a systemd unit automatically. After creating your configuration, enable and start the service:

```sh
sudo systemctl enable --now compocd
sudo systemctl status compocd
```

### Alpine Linux with OpenRC

The package manager installs an OpenRC service automatically. After creating your configuration, enable and start the service:

```sh
sudo rc-update add compocd default
sudo rc-service compocd start
```

### Manual service setup (standalone binaries)

If you installed a standalone binary to `/usr/local/bin/compocd`, create the service files manually.

#### Linux with systemd

Create `/etc/systemd/system/compocd.service`:

```ini
[Unit]
Description=CompoCD GitOps stack reconciler
Requires=docker.service
After=docker.service

[Service]
Type=simple
WorkingDirectory=/var/lib/compocd
Environment=COMPOCD_CONFIG=/etc/compocd/config.yaml
ExecStart=/usr/local/bin/compocd run
Restart=on-failure
RestartSec=10s

[Install]
WantedBy=multi-user.target
```

Enable and start the service:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now compocd
```

#### Alpine Linux with OpenRC

Create `/etc/init.d/compocd`:

```sh
#!/sbin/openrc-run

name="CompoCD"
description="CompoCD GitOps stack reconciler"
command="/usr/local/bin/compocd"
command_args="run"
command_background=true
directory="/var/lib/compocd"
pidfile="/run/${RC_SVCNAME}.pid"
export COMPOCD_CONFIG="/etc/compocd/config.yaml"

depend() {
    need docker
}
```

Enable and start it:

```sh
sudo chmod +x /etc/init.d/compocd
sudo rc-update add compocd default
sudo rc-service compocd start
sudo rc-service compocd status
```

Set `project.dir` in the configuration to `/var/lib/compocd`. The service account must be able to access Docker and write to that directory. Protect the configuration file, Git credentials, and age key from unauthorized access.