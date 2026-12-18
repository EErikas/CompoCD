# Linux package repositories

CompoCD publishes signed package repositories for Debian/Ubuntu, DNF-based RPM distributions, and Alpine Linux. openSUSE can install the RPM directly from GitHub Releases. The repositories contain the latest stable release and are updated after a release is published.

## Debian and Ubuntu

Add the repository signing key and source:

```sh
curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd-archive-key.asc \
  | sudo gpg --dearmor --yes -o /usr/share/keyrings/compocd-archive-keyring.gpg

echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/compocd-archive-keyring.gpg] https://github.com/EErikas/CompoCD/releases/latest/download ./" \
  | sudo tee /etc/apt/sources.list.d/compocd.list

sudo apt update
sudo apt install compocd
```

APT metadata is published as small assets on each GitHub Release. APT downloads the `.deb` files directly from the same release.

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

RPM repository metadata is hosted on GitHub Pages; its package links point directly to the matching GitHub Release.

## openSUSE

Zypper currently cannot download the release-hosted RPMs through the RPM
repository metadata. Install the release asset directly with Zypper instead:

```sh
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

sudo zypper --no-gpg-checks install \
  "https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-${arch}.rpm"
compocd --version
```

The RPM is downloaded over HTTPS directly from the latest GitHub Release. The
RPM itself is not signed, so Zypper's package-signature check is disabled for
this install. This does not configure a repository for automatic updates;
repeat the command to install a later release. Omit `sudo` when running as root.

## Alpine Linux

Install the repository signing key and add the repository:

```sh
sudo install -d -m 0755 /etc/apk/keys
sudo curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd.rsa.pub \
  -o /etc/apk/keys/compocd.rsa.pub
echo "v3 https://eerikas.github.io/CompoCD/alpine/stable/main" \
  | sudo tee -a /etc/apk/repositories

sudo apk update
sudo apk add compocd
```

The Alpine repository uses signed v3 indexes and requires Alpine 3.23 or later (apk-tools 3). The APK packages are downloaded directly from GitHub Releases. After the repository publishing workflow has completed, update an existing installation with:

```sh
sudo apk update
sudo apk upgrade compocd
```

The signing key only needs to be reinstalled if it is rotated. When running as root inside a Docker container, omit `sudo`.

## Brew

Install from custom repository using the following command:

```sh
brew install --cask EErikas/tap/compocd
```
