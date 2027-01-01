# openSUSE

Import the repository signing key and add the repository:

```sh
sudo rpm --import https://eerikas.github.io/CompoCD/rpm/repodata/repomd.xml.key
sudo zypper addrepo --refresh https://eerikas.github.io/CompoCD/rpm/ compocd
sudo zypper install compocd
```

This is the same RPM repository DNF uses. The repository metadata and the packages are GPG-signed, and Zypper checks both against the imported key. The repository was tested in containers on openSUSE Leap 16.1. Omit `sudo` when running as root.

The package includes a systemd unit. Enable and start the service:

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
sudo zypper refresh compocd
sudo zypper update compocd
```

## Uninstall

To uninstall CompoCD and remove the repository:

```sh
sudo zypper remove compocd
sudo zypper removerepo compocd
```
