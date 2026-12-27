# Compose stacks

Set `git.repoPath` to the directory containing your stacks. CompoCD searches it and its subdirectories for files named `compose.yaml`. The parent directory name becomes the Docker Compose project name.

```text
stacks/
├── web-stack/
│   ├── compose.yaml
│   └── homer-config/
│       └── config.json
├── monitoring/
│   └── compose.yaml
└── media/
    ├── compose.yaml
    └── appsettings.sops.json
```

This layout produces Docker Compose projects named `web-stack`, `monitoring`, and `media`. A stack can contain regular Compose files and other supporting files.

If the `compose.yaml` file is in the root of the repository (directly in `git.repoPath`), CompoCD uses the default project name `compocd-shared`.

## Repository directory and lock file

CompoCD checks out the repository into `project.dir`, alongside its lock file. The lock file is stored in the system library directory, not in the repository itself:

- Linux: `/var/lib/compocd/compocd.lock`
- macOS: `~/Library/Application Support/compocd/compocd.lock`

The lock file records the project names most recently deployed. When a project disappears from the repository, CompoCD uses the lock file to run `docker compose down` for it.

## Configuration

The configuration file uses YAML format and must include both `project` and `git` sections.

```yaml
project:
  name: homelab
  dir: /var/lib/compocd
  refreshInterval: 300
  prune: true

git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

| Field | Required | Description |
| --- | --- | --- |
| `project.dir` | Yes | Local directory where CompoCD checks out the repository and stores the lock file. |
| `project.refreshInterval` | Yes | Seconds to wait between repository checks. |
| `git.repoPath` | Yes | Directory inside the repository to scan for Compose files. |

See [encrypted files](encrypted-files.md) for how to provide secrets to a stack.
