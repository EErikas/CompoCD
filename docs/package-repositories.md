# Linux package repositories

CompoCD publishes signed package repositories for Debian/Ubuntu, RPM-based distributions, and Alpine Linux. The repositories contain the latest stable release and are updated after a release is published.

## Debian and Ubuntu

Add the repository signing key and source:

```sh
curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc \
  | sudo gpg --dearmor --yes -o /usr/share/keyrings/compocd-archive-keyring.gpg

echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/compocd-archive-keyring.gpg] https://eerikas.github.io/CompoCD/apt stable main" \
  | sudo tee /etc/apt/sources.list.d/compocd.list

sudo apt update
sudo apt install compocd
```

## Fedora, Rocky Linux, AlmaLinux, and DNF-based distributions

The DNF instructions below are for Fedora and DNF-based RHEL-compatible distributions, including Rocky Linux and AlmaLinux. They should also apply to RHEL 8+, CentOS Stream, and Oracle Linux 8+. They were tested in containers on Fedora 45, Rocky Linux 9, and AlmaLinux 9.

```sh
sudo tee /etc/yum.repos.d/compocd.repo >/dev/null <<'EOF'
[compocd]
name=CompoCD
baseurl=https://eerikas.github.io/CompoCD/rpm/
enabled=1
gpgcheck=0
repo_gpgcheck=1
gpgkey=https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc
EOF

sudo dnf install compocd
```

The repository metadata is GPG-signed. DNF verifies package checksums against that signed metadata.

## openSUSE

On openSUSE, import the repository signing key before adding the repository:

```sh
sudo curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc \
  -o /tmp/compocd-archive-key.asc
sudo rpm --import /tmp/compocd-archive-key.asc
sudo zypper addrepo --refresh --gpgcheck \
  https://eerikas.github.io/CompoCD/rpm/ compocd
sudo zypper --gpg-auto-import-keys refresh compocd
sudo zypper --non-interactive install compocd
```

The openSUSE Leap container test succeeded after importing the key. If running as root in a container, omit `sudo`.

## Alpine Linux

Install the repository signing key and add the repository:

```sh
sudo install -d -m 0755 /etc/apk/keys
sudo curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd.rsa.pub \
  -o /etc/apk/keys/compocd.rsa.pub
echo "https://eerikas.github.io/CompoCD/alpine/stable/main" \
  | sudo tee -a /etc/apk/repositories

sudo apk update
sudo apk add compocd
```

Alpine repository indexes are signed and contain checksums for the packages they list. After a new release has been published and the Pages deployment has completed, update an existing installation with:

```sh
sudo apk update
sudo apk upgrade compocd
```

The signing key only needs to be reinstalled if it is rotated. When running as root inside a Docker container, omit `sudo`.
