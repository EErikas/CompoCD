# Encrypted files

CompoCD can decrypt stack files with SOPS and an age key. Keep the private key out of source control. Configure it with `project.sops_age_key` or export `SOPS_AGE_KEY` before starting CompoCD:

```sh
export SOPS_AGE_KEY="AGE-SECRET-KEY-..."
./compocd -fetch
```

CompoCD sets `SOPS_AGE_KEY` from `project.sops_age_key` when that field is configured.

Encrypted auxiliary files can be placed anywhere inside a stack directory. Their filenames must contain `sops`:

```text
stacks/
└── app/
    ├── compose.yaml
    └── appsettings.sops.json
```

Keep the Compose service definitions in a plain `compose.yaml`; `compose.sops.yaml` is not discovered as a Compose file.

During reconciliation, CompoCD recursively finds auxiliary files whose names contain `sops` in the stack directory. It temporarily replaces them with plaintext while Docker Compose loads and starts the project, then restores the original encrypted bytes and file modes, including when loading or startup fails.

Example configuration:

```yaml
project:
  dir: /var/lib/compocd
  refreshInterval: 300
  sops_age_key: AGE-SECRET-KEY-...

git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/git_key
```

Protect the configuration file and age key from unauthorized access.
