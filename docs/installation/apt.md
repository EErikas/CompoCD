# Debian and Ubuntu

Add the repository signing key and source:

```sh
curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc \
  | gpg --dearmor --yes -o /usr/share/keyrings/compocd-archive-keyring.gpg

echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/compocd-archive-keyring.gpg] https://github.com/EErikas/CompoCD/releases/latest/download ./" \
  > /etc/apt/sources.list.d/compocd.list

apt update
apt install compocd
```

The package includes a systemd unit that runs `/usr/bin/compocd run` with the default configuration file `/etc/compocd/config.yaml`. It writes logs to `/var/log/compocd.log` and `/var/log/compocd.err`. Enable and start the service:

```sh
sudo systemctl enable --now compocd
```

After installing, verify the installation:

```sh
compocd version
```

## Update

To update CompoCD to the latest version:

```sh
sudo apt update
sudo apt install compocd
```

## Uninstall

To uninstall CompoCD:

```sh
sudo apt remove compocd
```
