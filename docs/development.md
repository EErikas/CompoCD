# Developer guide

## Build from source

Install the Go version specified in `go.mod`, then build the CLI:

```bash
git clone https://github.com/EErikas/CompoCD.git
cd CompoCD
go build -o compocd ./cmd
./compocd -version
```

Local builds report `dev` unless a version is injected at build time. To set one manually:

```bash
go build -ldflags "-X main.version=1.2.3" -o compocd ./cmd
```

## Release builds

The GitHub Actions release workflow runs GoReleaser when a `v*` tag is pushed. It builds Linux and macOS binaries for `amd64` and `arm64`, creates Debian, RPM, and Alpine packages for Linux, and attaches the artifacts to the GitHub Release. Run `goreleaser check` to validate the release configuration or `goreleaser release --snapshot --clean` to preview a local release.
