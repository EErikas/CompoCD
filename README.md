# CompoCD

CompoCD keeps Docker Compose applications on a server in sync with a Git repository. It checks out your configured repository and reconciles the Compose projects it finds.

## Requirements

- Docker Engine or Docker Desktop, accessible to the account running CompoCD.
- Access to the Git repository containing your Compose stacks.
- An age key if you use encrypted auxiliary files.

## Get started

Download a binary or install CompoCD with your Linux package manager from the [download page](https://eerikas.github.io/CompoCD/). Then follow the [installation guide](https://eerikas.github.io/CompoCD/installation/).

## Available builds

- **Linux binaries:** amd64 and arm64.
- **macOS binaries:** amd64 and arm64.
- **Debian/Ubuntu packages:** `.deb` for amd64 and arm64.
- **RPM packages:** `.rpm` for Fedora, Rocky Linux, AlmaLinux, openSUSE, and compatible distributions; amd64 and arm64.
- **Alpine Linux packages:** `.apk` for amd64 and arm64.

See the [package repository guide](https://eerikas.github.io/CompoCD/package-repositories/) for package-manager setup.

## Documentation

The [CompoCD documentation](https://eerikas.github.io/CompoCD/) contains the user and developer guides, including:

- [Linux package repositories](https://eerikas.github.io/CompoCD/package-repositories/)
- [Configuration](https://eerikas.github.io/CompoCD/configuration/)
- [Stack layout](https://eerikas.github.io/CompoCD/stacks/)
- [Encrypted files](https://eerikas.github.io/CompoCD/encrypted-files/)
- [Operations](https://eerikas.github.io/CompoCD/operations/)
- [Development and releases](https://eerikas.github.io/CompoCD/development/)
