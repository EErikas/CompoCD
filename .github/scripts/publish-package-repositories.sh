#!/usr/bin/env bash
set -euo pipefail
umask 077

packages_dir=${1:?Usage: publish-package-repositories.sh PACKAGES_DIR SITE_DIR}
site_dir=${2:?Usage: publish-package-repositories.sh PACKAGES_DIR SITE_DIR}

: "${APT_RPM_SIGNING_PRIVATE_KEY:?Set the APT_RPM_SIGNING_PRIVATE_KEY secret}"
: "${APT_RPM_SIGNING_PASSPHRASE?Set the APT_RPM_SIGNING_PASSPHRASE secret (it may be empty)}"
: "${APK_SIGNING_PRIVATE_KEY:?Set the APK_SIGNING_PRIVATE_KEY secret}"

packages_dir="$(cd "$packages_dir" && pwd)"
mkdir -p "$site_dir"
site_dir="$(cd "$site_dir" && pwd)"

assets=(
  compocd-linux-amd64.deb
  compocd-linux-arm64.deb
  compocd-linux-amd64.rpm
  compocd-linux-arm64.rpm
  compocd-linux-amd64.apk
  compocd-linux-arm64.apk
)

for asset in "${assets[@]}"; do
  if [[ ! -s "$packages_dir/$asset" ]]; then
    printf 'Missing package asset: %s\n' "$packages_dir/$asset" >&2
    exit 1
  fi
done

mkdir -p "$site_dir/keys"

apt_root="$site_dir/apt"
mkdir -p "$apt_root/pool/main"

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
    "$apt_root/pool/main/${package_name}_${package_version}_${package_arch}.deb"
}

install_deb "$packages_dir/compocd-linux-amd64.deb" amd64
install_deb "$packages_dir/compocd-linux-arm64.deb" arm64

for arch in amd64 arm64; do
  index_dir="$apt_root/dists/stable/main/binary-$arch"
  mkdir -p "$index_dir"
  (
    cd "$apt_root"
    dpkg-scanpackages --arch "$arch" pool > "$index_dir/Packages"
  )
  if ! grep -q '^Package: compocd$' "$index_dir/Packages"; then
    printf 'APT index for %s does not contain CompoCD\n' "$arch" >&2
    exit 1
  fi
  gzip --no-name --best --stdout "$index_dir/Packages" > "$index_dir/Packages.gz"
done

apt-ftparchive \
  -o APT::FTPArchive::Release::Origin=CompoCD \
  -o APT::FTPArchive::Release::Label=CompoCD \
  -o APT::FTPArchive::Release::Suite=stable \
  -o APT::FTPArchive::Release::Codename=stable \
  -o 'APT::FTPArchive::Release::Architectures=amd64 arm64' \
  -o APT::FTPArchive::Release::Components=main \
  release "$apt_root/dists/stable" > "$apt_root/dists/stable/Release"

gpg_home="$(mktemp -d "${TMPDIR:-/tmp}/compocd-gpg.XXXXXX")"
chmod 0700 "$gpg_home"
printf '%s' "$APT_RPM_SIGNING_PRIVATE_KEY" > "$gpg_home/private-key.asc"
gpg --batch --homedir "$gpg_home" --import "$gpg_home/private-key.asc"
gpg_fingerprint="$(
  gpg --batch --homedir "$gpg_home" --with-colons --list-secret-keys |
    awk -F: '$1 == "fpr" { print $10; exit }'
)"
if [[ -z "$gpg_fingerprint" ]]; then
  echo "No private GPG signing key was imported." >&2
  exit 1
fi

gpg_sign() {
  printf '%s\n' "$APT_RPM_SIGNING_PASSPHRASE" |
    gpg --batch --yes --homedir "$gpg_home" \
      --pinentry-mode loopback --passphrase-fd 0 \
      --local-user "$gpg_fingerprint" "$@"
}

gpg --batch --homedir "$gpg_home" --armor --export "$gpg_fingerprint" \
  > "$site_dir/keys/compocd-archive-key.asc"
gpg_sign --clearsign \
  --output "$apt_root/dists/stable/InRelease" \
  "$apt_root/dists/stable/Release"
gpg_sign --detach-sign --armor \
  --output "$apt_root/dists/stable/Release.gpg" \
  "$apt_root/dists/stable/Release"

rpm_root="$site_dir/rpm"
mkdir -p "$rpm_root"
install -m 0644 "$packages_dir"/compocd-linux-*.rpm "$rpm_root/"
createrepo_c "$rpm_root"
gpg_sign --detach-sign --armor \
  --output "$rpm_root/repodata/repomd.xml.asc" \
  "$rpm_root/repodata/repomd.xml"

apk_root="$site_dir/alpine/stable/main"
mkdir -p "$apk_root/x86_64" "$apk_root/aarch64"

install_apk() {
  local source=$1 arch=$2 metadata package_name package_version
  metadata="$(tar -xOzf "$source" .PKGINFO)"
  package_name="$(awk -F ' = ' '$1 == "pkgname" { print $2; exit }' <<< "$metadata")"
  package_version="$(awk -F ' = ' '$1 == "pkgver" { print $2; exit }' <<< "$metadata")"
  if [[ "$package_name" != compocd || ! "$package_version" =~ ^[A-Za-z0-9._+-]+$ ]]; then
    printf 'Invalid APK metadata in %s\n' "$source" >&2
    exit 1
  fi
  install -m 0644 "$source" "$apk_root/$arch/$package_name-$package_version.apk"
}

install_apk "$packages_dir/compocd-linux-amd64.apk" x86_64
install_apk "$packages_dir/compocd-linux-arm64.apk" aarch64

apk_key_dir="$(mktemp -d "${TMPDIR:-/tmp}/compocd-apk.XXXXXX")"
printf '%s' "$APK_SIGNING_PRIVATE_KEY" > "$apk_key_dir/compocd.rsa"
openssl pkey -in "$apk_key_dir/compocd.rsa" -pubout \
  -out "$apk_key_dir/compocd.rsa.pub"
install -m 0644 "$apk_key_dir/compocd.rsa.pub" "$site_dir/keys/"

docker run --rm \
  --volume "$site_dir/alpine:/repo" \
  --volume "$apk_key_dir:/keys:ro" \
  alpine:3.23 sh -eu -c '
    apk add --no-cache abuild
    install -m 0644 /keys/compocd.rsa.pub /etc/apk/keys/
    for arch in x86_64 aarch64; do
      repo="/repo/stable/main/$arch"
      apk index --allow-untrusted --arch "$arch" \
        --output "$repo/APKINDEX.tar.gz" "$repo"/*.apk
      abuild-sign -t RSA256 -k /keys/compocd.rsa -p /keys/compocd.rsa.pub \
        "$repo/APKINDEX.tar.gz"
    done
  '
