#!/usr/bin/env bash
set -euo pipefail
umask 077

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "$script_dir/repository-common.sh"
repo_init "$@"

: "${APT_RPM_SIGNING_PRIVATE_KEY:?Set the APT_RPM_SIGNING_PRIVATE_KEY secret}"
: "${APT_RPM_SIGNING_PASSPHRASE?Set the APT_RPM_SIGNING_PASSPHRASE secret (it may be empty)}"
repo_require_packages compocd-linux-amd64.rpm compocd-linux-arm64.rpm

# Packages sit next to the metadata: zypper ignores xml:base and absolute hrefs,
# so they must be reachable relative to the repository URL.
rpm_repo_dir="$REPO_SITE_DIR/rpm"
mkdir "$rpm_repo_dir"
install -m 0644 \
  "$REPO_PACKAGES_DIR/compocd-linux-amd64.rpm" \
  "$REPO_PACKAGES_DIR/compocd-linux-arm64.rpm" \
  "$rpm_repo_dir/"

createrepo_c "$rpm_repo_dir"

repo_setup_gpg_signer
repo_gpg_sign --detach-sign --armor \
  --output "$rpm_repo_dir/repodata/repomd.xml.asc" \
  "$rpm_repo_dir/repodata/repomd.xml"

repo_gpg_sign --export --armor > "$rpm_repo_dir/repodata/repomd.xml.key"
