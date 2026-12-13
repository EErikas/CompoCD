# Installation

Docker Engine or Docker Desktop must be running, and the account running CompoCD must be able to access it.

## Linux packages

Download a `.deb` package for Debian or Ubuntu, an `.rpm` package for RPM-based distributions, or an `.apk` package for Alpine Linux from the [download page](index.md). Packages install the executable at `/usr/bin/compocd`.
To check which executable your shell resolves, run `which compocd`.

The Debian and RPM packages include a systemd unit, and the Alpine package includes an OpenRC service. These package-managed services run `/usr/bin/compocd` with `/etc/compocd/config.yaml`; the Alpine service is installed at `/etc/init.d/compocd`. After creating the configuration, enable and start the packaged service:

```sh
# Debian or RPM-based distribution
sudo systemctl enable --now compocd

# Alpine Linux
sudo rc-update add compocd default
sudo rc-service compocd start
```

Services are not enabled automatically. Ensure the service account can access Docker and write to the configured project directory.

## Standalone binary

Select your operating system and architecture on the [download page](index.md). If downloading in a browser, rename the file (for example, `compocd-linux-amd64`) to `compocd`. Then make it executable and check its version:

```sh
chmod +x compocd
./compocd -version
```

By default, CompoCD reads `config.yaml` from the current working directory. Set `COMPOCD_CONFIG` to use a different file; relative paths are resolved from the current working directory:

```sh
COMPOCD_CONFIG=/etc/compocd/config.yaml ./compocd -run
```

For service installations, a common layout is the executable in `/usr/local/bin`, configuration in `/etc/compocd/config.yaml`, and working data in `/var/lib/compocd`.

## Manual service setup

These steps are for standalone binaries installed at `/usr/local/bin/compocd`. Linux packages already install service files that use the package-managed executable at `/usr/bin/compocd`; use the package service instructions above instead.

Create the configuration and working directories, install the binary and configuration, then check that CompoCD can reconcile once:

```sh
sudo mkdir -p /etc/compocd /var/lib/compocd
sudo install -m 755 compocd /usr/local/bin/compocd
sudo install -m 600 config.yaml /etc/compocd/config.yaml
COMPOCD_CONFIG=/etc/compocd/config.yaml /usr/local/bin/compocd -fetch
```

Set `project.dir` in the configuration to `/var/lib/compocd`. The service account must be able to access Docker and write to that directory. Protect the configuration file, Git credentials, and age key from unauthorized access.

### Linux with systemd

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
ExecStart=/usr/local/bin/compocd -run
Restart=on-failure
RestartSec=10s

[Install]
WantedBy=multi-user.target
```

Enable and start the service:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now compocd
sudo systemctl status compocd
```

### Alpine Linux with OpenRC

Alpine uses OpenRC rather than systemd. Install and start Docker:

```sh
sudo apk add docker
sudo rc-update add docker default
sudo rc-service docker start
```

Create `/etc/init.d/compocd`:

```sh
#!/sbin/openrc-run

name="CompoCD"
description="CompoCD GitOps stack reconciler"
command="/usr/local/bin/compocd"
command_args="-run"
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

Stop the service with `sudo rc-service compocd stop`. To follow logs, use the system logging configured on your Alpine installation (for example, `logread -f` when using BusyBox syslog).
