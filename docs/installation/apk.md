# Alpine Linux

Install the repository signing key and add the repository:

```sh
install -d -m 0755 /etc/apk/keys
curl -fsSL https://eerikas.github.io/CompoCD/keys/compocd.rsa.pub -o /etc/apk/keys/compocd.rsa.pub
echo "v3 https://eerikas.github.io/CompoCD/alpine/stable/main" >> /etc/apk/repositories
apk update
apk add compocd
```

The Alpine repository uses signed v3 indexes and requires Alpine 3.23 or later (apk-tools 3). The APK packages are downloaded directly from GitHub Releases. After the repository publishing workflow has completed, update an existing installation with:

```sh
apk update
apk upgrade compocd
```

The signing key only needs to be reinstalled if it is rotated. When running as root inside a Docker container, omit `sudo`.

The package includes an OpenRC service and adds it to the `default` runlevel on install. Start it:

```sh
sudo rc-service compocd start
```

After installing, verify the installation:

```sh
compocd version
```

## Update

To update CompoCD to the latest version:

```sh
sudo apk update
sudo apk upgrade compocd
```

## Uninstall

To uninstall CompoCD:

```sh
sudo apk del compocd
```
