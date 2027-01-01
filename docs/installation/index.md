# Overview

You can use the following package managers to install CompoCD. Each guide describes how to add the repositories to your package manager. Once the repositories have been added, CompoCD can be updated together with your system.

| Operating System | Package Manager | Guide |
| :--- | :--- | :--- |
| Debian, Ubuntu | APT | [APT Installation](apt.md) |
| Fedora, Rocky Linux, AlmaLinux, RHEL | DNF | [DNF Installation](dnf.md) |
| openSUSE | Zypper | [openSUSE Installation](opensuse.md) |
| Alpine Linux | APK | [APK Installation](apk.md) |
| macOS | Homebrew | [Homebrew Installation](brew.md) |
| Unraid | Plugin manager | [Unraid Installation](unraid.md) |


The package managers listed above are the recommended ways to install CompoCD. They install the executable and, where available, a service:

- **Debian/Ubuntu, Fedora/Rocky/AlmaLinux, openSUSE**: executable at `/usr/bin/compocd`; systemd service installed automatically
- **Alpine Linux**: executable at `/usr/bin/compocd`; OpenRC service installed and added to the `default` runlevel automatically
- **macOS**: executable in the Homebrew prefix; no service is installed, run `compocd install-service` to install a launchd agent
- **Unraid**: plugin with a CompoCD page on the Docker tab; the binary is installed at `/usr/local/bin/compocd`

The APT, DNF, Zypper and APK repositories enable automatic updates, so you can upgrade CompoCD together with your system packages.

For other installation methods, including manual binary installation, see the [manual installation guide](manual.md#standalone-binary).
