# Encrypted files

CompoCD can decrypt stack files with SOPS and an age key. Keep the private key out of source control. Configure it with `project.sops_age_key` or export `SOPS_AGE_KEY` before starting CompoCD:

```sh
export SOPS_AGE_KEY="AGE-SECRET-KEY-..."
compocd fetch
```

CompoCD sets `SOPS_AGE_KEY` from `project.sops_age_key` when that field is configured.

Encrypted auxiliary files can be placed anywhere inside a stack directory:

```text
stacks/
└── app/
    ├── compose.yaml
    ├── appsettings.sops.json
    └── secrets.sops.env
```

## Which files are decrypted

A file is decrypted when all of the following are true:

- Its filename contains `sops` (case-insensitive).
- Its filename does **not** end in `.sops.yaml` or `.sops.yml`. Those files are skipped and left encrypted; for encrypted YAML auxiliary files use a name such as `values-sops.yaml`.
- Its content looks SOPS-encrypted (contains `ENC[` or SOPS metadata). Files that do not are left unchanged.

The SOPS format is chosen from the file extension: `.yaml`/`.yml` as YAML, `.json` as JSON, `.ini` as INI, `.env` as dotenv, and anything else as binary.

Keep the Compose service definitions in a plain `compose.yaml`; `compose.sops.yaml` is not discovered as a Compose file.

## How decryption works

During reconciliation, for each stack, CompoCD recursively finds matching files in the stack directory. For the root `compocd-shared` stack this is the whole `git.repoPath`, including the other stacks' directories.

Each file is decrypted and the plaintext is written **to disk in place** of the encrypted file while Docker Compose loads and starts the project. After `up` returns, CompoCD restores the original encrypted bytes and file modes, including when loading or startup fails.

This works for files that Compose reads while loading the project, such as `env_file`. A file that is bind-mounted into a container contains the encrypted content again once `up` has finished, so containers that read it later see ciphertext. If CompoCD is killed during `up`, the plaintext stays on disk until the next fetch resets the checkout.

Example configuration:

```yaml
project:
  dir: /var/lib/compocd/remote
  refreshInterval: 300
  sops_age_key: AGE-SECRET-KEY-...

git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/git_key
```

Protect the configuration file, the age key and the checkout directory from unauthorized access.
