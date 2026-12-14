repo_init() {
  if [[ $# -ne 3 ]]; then
    printf 'Usage: %s PACKAGES_DIR SITE_DIR RELEASE_ASSETS_DIR\n' "$0" >&2
    exit 2
  fi

  : "${RELEASE_TAG:?Set RELEASE_TAG to the release tag}"
  : "${GITHUB_REPOSITORY:?Set GITHUB_REPOSITORY to owner/repository}"

  if [[ ! "$RELEASE_TAG" =~ ^v[A-Za-z0-9._+-]+$ ]]; then
    printf 'Invalid release tag: %s\n' "$RELEASE_TAG" >&2
    exit 1
  fi
  if [[ ! "$GITHUB_REPOSITORY" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]; then
    printf 'Invalid repository name: %s\n' "$GITHUB_REPOSITORY" >&2
    exit 1
  fi

  REPO_RELEASE_BASE_URL="https://github.com/$GITHUB_REPOSITORY/releases/download/$RELEASE_TAG"
  REPO_PACKAGES_DIR="$(cd "$1" && pwd)"
  mkdir -p "$2" "$3"
  REPO_SITE_DIR="$(cd "$2" && pwd)"
  REPO_RELEASE_ASSETS_DIR="$(cd "$3" && pwd)"
  REPO_WORK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/compocd-repository.XXXXXX")"
  chmod 0700 "$REPO_WORK_DIR"
  trap 'rm -rf -- "$REPO_WORK_DIR"' EXIT
}

repo_require_packages() {
  local asset
  for asset in "$@"; do
    if [[ ! -s "$REPO_PACKAGES_DIR/$asset" ]]; then
      printf 'Missing package asset: %s\n' "$REPO_PACKAGES_DIR/$asset" >&2
      exit 1
    fi
  done
}

repo_setup_gpg_signer() {
  REPO_GPG_HOME="$REPO_WORK_DIR/gpg"
  mkdir -m 0700 "$REPO_GPG_HOME"
  printf '%s' "$APT_RPM_SIGNING_PRIVATE_KEY" > "$REPO_GPG_HOME/private-key.asc"
  gpg --batch --homedir "$REPO_GPG_HOME" --import "$REPO_GPG_HOME/private-key.asc"
  REPO_GPG_FINGERPRINT="$(
    gpg --batch --homedir "$REPO_GPG_HOME" --with-colons --list-secret-keys |
      awk -F: '$1 == "fpr" { print $10; exit }'
  )"
  if [[ -z "$REPO_GPG_FINGERPRINT" ]]; then
    echo "No private GPG signing key was imported." >&2
    exit 1
  fi
}

repo_gpg_sign() {
  printf '%s\n' "$APT_RPM_SIGNING_PASSPHRASE" |
    gpg --batch --yes --homedir "$REPO_GPG_HOME" \
      --pinentry-mode loopback --passphrase-fd 0 \
      --local-user "$REPO_GPG_FINGERPRINT" "$@"
}
