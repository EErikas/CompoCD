# Operations

Choose one operation when starting CompoCD:

| Option | What it does |
| --- | --- |
| `-fetch` | Check the repository once, reconcile its Compose projects, and exit. |
| `-offline` | Reconcile the existing local checkout without fetching from Git, then exit. |
| `-prune` | Prune unused Docker resources now, without fetching or reconciling Compose projects. |
| `-run` | Repeat the check and reconciliation, waiting `project.refreshInterval` seconds between runs. |
| `-destroy` | Stop and remove managed projects, then clear their entries from `compocd.lock`. |
| `-version` | Print the CompoCD version and exit. |
| `-h` | Show help. |

For example:

```sh
./compocd -fetch
./compocd -offline
./compocd -run
```

`-offline` requires the repository to have already been checked out locally. Docker Compose may still need network access to pull images that are not available locally.

## Docker cleanup

After each reconciliation, CompoCD asks Docker to remove stopped containers and unused images, volumes, and networks. Set `project.prune: false` to disable this automatic cleanup. Run `compocd -prune` to prune manually, even when automatic pruning is disabled; this command does not need a configuration file or fetch from Git.

Cleanup can affect unused resources created by other applications on the same Docker daemon, not only resources managed by CompoCD. Back up important data and review Docker's pruning behavior before enabling it. This setting does not change the explicit cleanup performed by `-destroy`.
