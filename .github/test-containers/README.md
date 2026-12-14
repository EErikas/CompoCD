# Package repository container tests

Each Dockerfile installs CompoCD from its published package source. Its `CMD`
runs `compocd --version`; the Pages workflow compares that output with the
latest release version after deploying the package repositories. The workflow
tests both amd64 and arm64 images and publishes a distro/architecture results
table in the GitHub Actions run summary.
