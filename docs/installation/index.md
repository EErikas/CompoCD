# Overview

You can use the following package managers to install CompoCD. Each guide describes how to add the repositories to your package manager. Once the repositories have been added, CompoCD can be updated together with your system.

| Operating System | Package Manager | Guide |
| :--- | :--- | :--- |
| Debian, Ubuntu | APT | [APT Installation](apt.md) |
| Fedora, Rocky Linux, AlmaLinux, RHEL | DNF | [DNF Installation](dnf.md) |
| openSUSE | Zypper | [openSUSE Installation](opensuse.md) |
| Alpine Linux | APK | [APK Installation](apk.md) |
| macOS | Homebrew | [Homebrew Installation](brew.md) |


The package managers listed above are the recommended ways to install CompoCD. Each method installs the executable at `/usr/bin/compocd` and bundles the service installation:

- **Debian/Ubuntu, Fedora/Rocky/AlmaLinux**: systemd service installed automatically
- **Alpine Linux**: OpenRC service installed automatically
- **macOS**: launchd service via Homebrew (if available)

Package managers also enable automatic updates, so you can upgrade CompoCD together with your system packages.

For other installation methods, including manual binary installation, see the [main installation guide](../installation.md#standalone-binary).
