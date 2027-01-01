# Fedora, Rocky Linux, AlmaLinux

The DNF instructions below are for Fedora and DNF-based RHEL-compatible distributions, including Rocky Linux and AlmaLinux. They should also apply to RHEL 8+, CentOS Stream, and Oracle Linux 8+. They were tested in containers on Fedora 45 and AlmaLinux 9.

openSUSE users can use the same repository with Zypper; see the [openSUSE guide](opensuse.md).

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

The repository metadata is GPG-signed. DNF verifies package checksums against that signed metadata.

The repository, including the RPM packages, is hosted on GitHub Pages and contains the latest release.

After installing, verify the installation:

```sh
compocd version
```

## Update

To update CompoCD to the latest version:

```sh
sudo dnf update compocd
```

## Uninstall

To uninstall CompoCD:

```sh
sudo dnf remove compocd
```
