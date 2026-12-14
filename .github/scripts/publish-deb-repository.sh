#!/usr/bin/env bash
set -euo pipefail
umask 077

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "$script_dir/repository-common.sh"
repo_init "$@"

: "${APT_RPM_SIGNING_PRIVATE_KEY:?Set the APT_RPM_SIGNING_PRIVATE_KEY secret}"
: "${APT_RPM_SIGNING_PASSPHRASE?Set the APT_RPM_SIGNING_PASSPHRASE secret (it may be empty)}"
repo_require_packages compocd-linux-amd64.deb compocd-linux-arm64.deb

apt_packages_dir="$REPO_WORK_DIR/apt-packages"
apt_repo_dir="$REPO_WORK_DIR/apt-repository"
mkdir "$apt_packages_dir" "$apt_repo_dir"

install_deb() {
  local source=$1 expected_arch=$2 package_name package_version package_arch
  package_name="$(dpkg-deb -f "$source" Package)"
  package_version="$(dpkg-deb -f "$source" Version)"
  package_arch="$(dpkg-deb -f "$source" Architecture)"
  if [[ "$package_name" != compocd || "$package_arch" != "$expected_arch" ||
    ! "$package_version" =~ ^[A-Za-z0-9.+:~_-]+$ ]]; then
    printf 'Invalid DEB metadata in %s\n' "$source" >&2
    exit 1
  fi
  install -m 0644 "$source" \
    "$apt_packages_dir/${package_name}_${package_version}_${package_arch}.deb"
}

install_deb "$REPO_PACKAGES_DIR/compocd-linux-amd64.deb" amd64
install_deb "$REPO_PACKAGES_DIR/compocd-linux-arm64.deb" arm64

(
  cd "$apt_packages_dir"
  dpkg-scanpackages --arch amd64 . /dev/null
  dpkg-scanpackages --arch arm64 . /dev/null
) | awk '
  $1 == "Architecture:" { arch = $2 }
  $1 == "Filename:" {
    if (arch == "amd64") {
      $0 = "Filename: compocd-linux-amd64.deb"
    } else if (arch == "arm64") {
      $0 = "Filename: compocd-linux-arm64.deb"
    } else {
      print "Unexpected DEB architecture: " arch > "/dev/stderr"
      exit 1
    }
  }
  { print }
' > "$apt_repo_dir/Packages"

package_count="$(
  awk '$1 == "Package:" && $2 == "compocd" { count++ } END { print count + 0 }' \
    "$apt_repo_dir/Packages"
)"
if [[ "$package_count" != 2 ]]; then
  printf 'APT index contains %s CompoCD packages; expected 2\n' "$package_count" >&2
  exit 1
fi
gzip --no-name --best --stdout "$apt_repo_dir/Packages" > "$apt_repo_dir/Packages.gz"

apt-ftparchive \
  -o APT::FTPArchive::Release::Origin=CompoCD \
  -o APT::FTPArchive::Release::Label=CompoCD \
  -o APT::FTPArchive::Release::Suite=stable \
  -o APT::FTPArchive::Release::Codename=stable \
  -o 'APT::FTPArchive::Release::Architectures=amd64 arm64' \
  release "$apt_repo_dir" > "$apt_repo_dir/Release"

repo_setup_gpg_signer
mkdir -p "$REPO_SITE_DIR/keys"
gpg --batch --homedir "$REPO_GPG_HOME" --armor --export "$REPO_GPG_FINGERPRINT" \
  > "$REPO_SITE_DIR/keys/compocd-archive-key.asc"
repo_gpg_sign --clearsign \
  --output "$apt_repo_dir/InRelease" \
  "$apt_repo_dir/Release"
repo_gpg_sign --detach-sign --armor \
  --output "$apt_repo_dir/Release.gpg" \
  "$apt_repo_dir/Release"
install -m 0644 \
  "$apt_repo_dir/InRelease" \
  "$apt_repo_dir/Packages" \
  "$apt_repo_dir/Packages.gz" \
  "$apt_repo_dir/Release" \
  "$apt_repo_dir/Release.gpg" \
  "$REPO_RELEASE_ASSETS_DIR/"
