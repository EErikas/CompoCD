#!/usr/bin/env bash
set -euo pipefail
umask 077

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "$script_dir/repository-common.sh"
repo_init "$@"

: "${APK_SIGNING_PRIVATE_KEY:?Set the APK_SIGNING_PRIVATE_KEY secret}"
repo_require_packages compocd-linux-amd64.apk compocd-linux-arm64.apk

apk_root="$REPO_SITE_DIR/alpine/stable/main"
mkdir -p "$apk_root/x86_64" "$apk_root/aarch64" "$REPO_SITE_DIR/keys"

install_apk() {
  local source=$1 arch=$2 metadata package_name package_version package_arch
  metadata="$(tar -xOzf "$source" .PKGINFO)"
  package_name="$(awk -F ' = ' '$1 == "pkgname" { print $2; exit }' <<< "$metadata")"
  package_version="$(awk -F ' = ' '$1 == "pkgver" { print $2; exit }' <<< "$metadata")"
  package_arch="$(awk -F ' = ' '$1 == "arch" { print $2; exit }' <<< "$metadata")"
  if [[ "$package_name" != compocd || "$package_arch" != "$arch" ||
    ! "$package_version" =~ ^[A-Za-z0-9._+-]+$ ]]; then
    printf 'Invalid APK metadata in %s\n' "$source" >&2
    exit 1
  fi
  install -m 0644 "$source" \
    "$REPO_RELEASE_ASSETS_DIR/$package_name-$package_version-$arch.apk"
}

install_apk "$REPO_PACKAGES_DIR/compocd-linux-amd64.apk" x86_64
install_apk "$REPO_PACKAGES_DIR/compocd-linux-arm64.apk" aarch64

apk_key_dir="$REPO_WORK_DIR/apk-key"
mkdir "$apk_key_dir"
printf '%s' "$APK_SIGNING_PRIVATE_KEY" > "$apk_key_dir/compocd.rsa"
openssl pkey -in "$apk_key_dir/compocd.rsa" -pubout \
  -out "$apk_key_dir/compocd.rsa.pub"
install -m 0644 "$apk_key_dir/compocd.rsa.pub" "$REPO_SITE_DIR/keys/compocd.rsa.pub"

docker run --rm \
  --volume "$REPO_SITE_DIR/alpine:/repo" \
  --volume "$REPO_RELEASE_ASSETS_DIR:/release-assets:ro" \
  --volume "$apk_key_dir:/keys:ro" \
  --env "RELEASE_BASE_URL=$REPO_RELEASE_BASE_URL" \
  alpine:3.23 sh -eu -c '
    for arch in x86_64 aarch64; do
      set -- /release-assets/compocd-*-"$arch".apk
      if [ "$#" -ne 1 ] || [ ! -s "$1" ]; then
        echo "Expected one aliased APK for $arch" >&2
        exit 1
      fi
      repo="/repo/stable/main/$arch"
      apk mkndx --allow-untrusted --arch "$arch" \
        --pkgname-spec "$RELEASE_BASE_URL/\${name}-\${version}-\${arch}.apk" \
        --sign-key /keys/compocd.rsa \
        --output "$repo/Packages.adb" \
        "$1"
    done
  '
