# Unraid

CompoCD ships as an Unraid plugin. It installs the `compocd` binary, a service that starts and stops together with Docker, and a CompoCD page on the WebGUI's Docker tab.

Requirements: Unraid 6.12 or later (x86_64) with the Docker service enabled.

## Install

### Via GUI
1. In the Unraid WebGUI, open **Plugins → Install Plugin**.
2. Paste the plugin URL and click **Install**:
    ```
      https://github.com/EErikas/CompoCD/releases/latest/download/compocd.plg
    ```
  ![Plugin View](../img/plugin.jpg)
3. Open the **Docker** tab. CompoCD appears as a section below the container list, or as its own sub-tab if the WebGUI uses tabbed display (*Settings → Display Settings → Page view*).
![Docker Tabbed View](../img/docker-view-tabbed.jpg)

The Docker tab only appears while Docker is enabled (*Settings → Docker*).

## Configure

The CompoCD page edits two files on the flash drive, so they survive reboots:

| File | Purpose |
| --- | --- |
| `/boot/config/plugins/compocd/config.yaml` | The regular CompoCD [configuration](../configuration.md). |
| `/boot/config/plugins/compocd/compocd.cfg` | Service settings: autostart and data directory. |

1. Set `git.repo`, `git.branch` and `git.repoPath` in the configuration.
2. Keep `project.dir` on the array or cache, for example `/mnt/user/appdata/compocd/repo`. Unraid's root filesystem lives in RAM, so a checkout there is lost on reboot. Relative bind mounts such as `./data` would also end up in memory. Do not set `project.dir` to the data directory itself: each fetch removes untracked files from the checkout, which would delete `compocd.lock`.
3. Set **Start automatically with Docker** to **Yes** and click **Save and apply**.

The configuration editor highlights YAML syntax and flags tabs used for indentation. **Validate** runs `compocd validate`, which reports YAML errors, unknown keys and missing required fields. Errors that name a line, such as YAML syntax errors and unknown keys, are marked in the editor. **Save and apply** runs the same check and refuses to save a configuration that fails it.

The data directory must be an absolute path under `/mnt/`. The lock file (`compocd.lock`) is stored there; the default is `/mnt/user/appdata/compocd`.

If you use SSH authentication, store the key on the flash drive or the array, for example `/boot/config/plugins/compocd/id_ed25519`, and point `git.authSecret` at it.

## Actions

| Button | What it does |
| --- | --- |
| **Fetch now** | Pulls the latest commit and applies every stack immediately. If the service is running it is signalled to sync now; otherwise a single `compocd fetch` runs in the background. |
| **Prune Docker** | Runs `compocd prune` in the background. It removes only unused resources CompoCD created. |
| **Delete all stacks** | Stops the service, turns autostart off and runs `compocd destroy`. You must type `delete` to confirm. |

!!! note "Pruning only touches CompoCD's resources"
    `compocd prune`, and `project.prune: true`, remove only what CompoCD created: stopped containers, networks and volumes of stacks that are no longer in the repository, and images its containers no longer use. Containers created from Unraid templates, and anything else CompoCD did not create, are never touched. Label a volume `io.github.eerikas.compocd.prune: "false"` to keep it anyway. See [Labels and pruning](../operations.md#labels-and-pruning).

!!! warning "Deleting removes data"
    **Delete all stacks** removes the stacks' volumes and images as well as their containers. Autostart is turned off so the next sync does not redeploy them.

Only one background job runs at a time. While **Follow log** is ticked and the browser tab is visible, the status, the managed stacks and the log refresh every 5 seconds.
