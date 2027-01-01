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

Only files named exactly `compose.yaml` are discovered; `compose.yml`, `docker-compose.yml` and other names are ignored. Nested directories are searched too, and the project name is always the name of the directory that contains `compose.yaml`. Two stack directories with the same name (for example `a/app/` and `b/app/`) are merged into one project, so keep directory names unique.

If the `compose.yaml` file is in the root of `git.repoPath`, CompoCD uses the default project name `compocd-shared`. This project is applied first; the other projects follow one at a time in no particular order. If a project fails to start, CompoCD stops the cycle, skipping the remaining projects and pruning, and tries again on the next cycle.

## Repository directory and lock file

CompoCD checks out the repository into `project.dir`. Only `git.repoPath` is checked out (sparse checkout), and each fetch resets the checkout to the latest commit of `git.branch` and deletes untracked files in it.

The lock file is stored in the system library directory, not in `project.dir`:

- Linux: `/var/lib/compocd/compocd.lock`
- macOS: `~/Library/Application Support/compocd/compocd.lock`

Set the `LOCKFILE_DIR` environment variable to use a different directory.

!!! warning "`project.dir` must not be the lock-file directory"
    Because each fetch deletes untracked files in the checkout, setting `project.dir` to the lock-file directory (for example `/var/lib/compocd`) deletes `compocd.lock` on every fetch. Use a subdirectory such as `/var/lib/compocd/remote`.

The lock file records the project names most recently deployed. When a project disappears from the repository, CompoCD uses the lock file to stop and remove it, the equivalent of `docker compose down --volumes --rmi all`.

!!! warning "Removing a stack deletes its data"
    When a stack directory is removed from the repository, CompoCD removes the project's containers **and its volumes and images**. Back up named volumes before removing or renaming a stack directory; renaming a directory also renames the project, so the old project is removed.

## Configuration

The configuration file uses YAML format and must include both `project` and `git` sections.

```yaml
project:
  name: homelab
  dir: /var/lib/compocd/remote
  refreshInterval: 300
  prune: false

git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

| Field | Required | Description |
| --- | --- | --- |
| `project.dir` | Yes | Local directory where CompoCD checks out the repository. Must not be the lock-file directory. |
| `project.refreshInterval` | Yes | Seconds to wait between repository checks. |
| `git.repoPath` | Yes | Directory inside the repository to scan for Compose files. |

See [Configuration](configuration.md) for all fields and [encrypted files](encrypted-files.md) for how to provide secrets to a stack.
