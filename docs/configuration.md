# Configuration

Create a `config.yaml` file:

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
| `project.name` | No | Optional project label. |
| `project.dir` | Yes | Local directory where CompoCD checks out the repository and stores `compocd.lock`. |
| `project.refreshInterval` | Yes for `-run` | Seconds to wait between repository checks. |
| `project.prune` | No | Automatically prune unused Docker resources after reconciliation. Defaults to `true`; set to `false` to disable automatic pruning. |
| `project.sops_age_key` | No | Age private key used to decrypt encrypted files. |
| `git.repo` | Yes | Git HTTPS or SSH repository URL. |
| `git.branch` | Yes | Branch to fetch and check out. |
| `git.repoPath` | Yes | Directory inside the repository to scan for Compose files. |
| `git.authType` | No | Set to `https` or `ssh` for a private repository; omit it for a public repository. |
| `git.authSecret` | For private repositories | HTTPS access token or path to an SSH private key file. |

## Public repository

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
```

## HTTPS access token

```yaml
git:
  repo: https://github.com/example/homelab.git
  branch: main
  repoPath: stacks
  authType: https
  authSecret: YOUR_ACCESS_TOKEN
```

CompoCD sends the token as HTTP basic authentication with username `oauth2`. Replace the placeholder with your token, and do not commit real credentials.

## SSH private key

```yaml
git:
  repo: git@github.com:example/homelab.git
  branch: main
  repoPath: stacks
  authType: ssh
  authSecret: /run/secrets/compocd_git_ed25519
```

Use an Ed25519 or RSA private key without a passphrase. Keep the key outside source control and protect it from unauthorized access.
