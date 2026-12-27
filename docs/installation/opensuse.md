# openSUSE 

Zypper currently cannot download the release-hosted RPMs through the RPM repository metadata. Install the release asset directly with Zypper instead:

```sh
rpm --import https://eerikas.github.io/CompoCD/rpm/repodata/repomd.xml.key

case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

zypper --no-gpg-checks install \
  "https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-${arch}.rpm"
```

The RPM is downloaded over HTTPS directly from the latest GitHub Release. The RPM itself is not signed, so Zypper's package-signature check is disabled for this install. This does not configure a repository for automatic updates; repeat the command to install a later release. Omit `sudo` when running as root.

After installing, verify the installation:

```sh
compocd version
```

## Update

To update CompoCD to the latest version:

```sh
sudo zypper update compocd
```

## Uninstall

To uninstall CompoCD:

```sh
sudo zypper remove compocd
```
