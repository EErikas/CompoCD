# Compose stacks

Set `git.repoPath` to the directory containing your stacks. CompoCD searches it and its subdirectories for files named `compose.yaml`. The parent directory name becomes the Docker Compose project name.

```text
stacks/
├── traefik/
│   └── compose.yaml
├── media/
│   ├── compose.yaml
│   └── appsettings.sops.json
└── monitoring/
    └── compose.yaml
```

This layout produces Docker Compose projects named `traefik`, `media`, and `monitoring`. A stack can contain regular Compose files and other supporting files:

```text
stacks/my-app/compose.yaml
```

```yaml
services:
  web:
    image: nginx:latest
    ports:
      - "8080:80"
```

CompoCD checks out the repository into `project.dir`, alongside its lock file:

```text
/var/lib/compocd/
├── .git/
├── stacks/
└── compocd.lock
```

`compocd.lock` records the project names most recently deployed. When a project disappears from the repository, CompoCD uses the lock file to run `docker compose down` for it.

See [encrypted files](encrypted-files.md) for how to provide secrets to a stack.
