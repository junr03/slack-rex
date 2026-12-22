#!/bin/sh
# slack-rex installer — downloads the latest (or requested) prebuilt binary from
# GitHub Releases, verifies its release signature and SHA-256 checksum, and installs it atomically.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/kvkenyon/slack-rex/main/install.sh | sh
#   SLACK_REX_VERSION=v0.6.1 INSTALL_DIR=~/.local/bin sh install.sh
#
# Checking the signature needs ssh-keygen (OpenSSH 8.1+) or OpenSSL 3. Releases before v0.5.0
# are unsigned; set SLACK_REX_SKIP_SIGNATURE=1 to install one anyway.

set -eu

REPO="kvkenyon/slack-rex"
BIN_NAME="slack-rex"
# Ed25519 key that signs checksums.txt. Must match the RELEASE_PUBLIC_KEY repository variable.
RELEASE_PUBLIC_KEY="9d4d8ad1b10b380e62f90b0eaa0aff76e99bbe1c0a56edf25b9d037799174809"
SIGNER="slack-rex-release"

say() {
  printf '%s\n' "$*"
}

err() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || err "required command not found: $1"
}

fetch() {
  url="$1"
  dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dest"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dest" "$url"
  else
    err "either curl or wget is required"
  fi
}

sha256_file() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{print $1}'
  else
    err "sha256sum or shasum is required to verify checksums"
  fi
}

# Writes the bytes for a string of hex digits.
hex_to_bin() {
  octal="$(printf '%s' "$1" | awk '{
    s = tolower($0)
    for (i = 1; i < length(s); i += 2)
      printf "\\%03o", (index("0123456789abcdef", substr(s, i, 1)) - 1) * 16 + index("0123456789abcdef", substr(s, i + 1, 1)) - 1
  }')"
  # shellcheck disable=SC2059 # the format is octal escapes built above
  printf "$octal"
}

hex_to_base64() {
  hex_to_bin "$1" | base64 | tr -d '\n'
}

ssh_can_verify() {
  command -v ssh-keygen >/dev/null 2>&1 &&
    ! ssh-keygen -Y verify 2>&1 </dev/null | grep -Eiq 'unknown option|illegal option|invalid option'
}

# Prints an OpenSSL that can verify Ed25519 (macOS's own LibreSSL cannot).
find_openssl() {
  for candidate in openssl /opt/homebrew/opt/openssl@3/bin/openssl /usr/local/opt/openssl@3/bin/openssl; do
    if command -v "$candidate" >/dev/null 2>&1 && "$candidate" pkeyutl -help 2>&1 | grep -q -- '-rawin'; then
      printf '%s' "$candidate"
      return
    fi
  done
}

# Exits unless checksums.txt in directory $2 was signed with RELEASE_PUBLIC_KEY.
verify_signature() {
  base_url="$1"
  dir="$2"
  if [ "${SLACK_REX_SKIP_SIGNATURE:-}" = "1" ]; then
    say "WARNING: skipping release signature verification (SLACK_REX_SKIP_SIGNATURE=1)."
    return
  fi

  if ssh_can_verify && fetch "${base_url}/checksums.txt.sshsig" "${dir}/checksums.txt.sshsig" 2>/dev/null; then
    # SSH public key blob: length-prefixed "ssh-ed25519", then the length-prefixed key.
    blob="$(hex_to_base64 "0000000b7373682d6564323535313900000020${RELEASE_PUBLIC_KEY}")"
    printf '%s ssh-ed25519 %s\n' "$SIGNER" "$blob" >"${dir}/allowed_signers"
    ssh-keygen -Y verify -f "${dir}/allowed_signers" -I "$SIGNER" -n "$SIGNER" \
      -s "${dir}/checksums.txt.sshsig" <"${dir}/checksums.txt" >/dev/null 2>&1 ||
      err "release signature is INVALID; not installing"
    say "Verified release signature."
    return
  fi

  openssl_bin="$(find_openssl)"
  if [ -n "$openssl_bin" ] && fetch "${base_url}/checksums.txt.sig" "${dir}/checksums.txt.sig" 2>/dev/null; then
    # The hex prefix is the fixed DER header of an Ed25519 public key.
    {
      printf '%s\n' '-----BEGIN PUBLIC KEY-----'
      hex_to_base64 "302a300506032b6570032100${RELEASE_PUBLIC_KEY}"
      printf '\n%s\n' '-----END PUBLIC KEY-----'
    } >"${dir}/release.pem"
    hex_to_bin "$(tr -d '[:space:]' <"${dir}/checksums.txt.sig")" >"${dir}/checksums.sig.bin"
    "$openssl_bin" pkeyutl -verify -pubin -inkey "${dir}/release.pem" -rawin \
      -in "${dir}/checksums.txt" -sigfile "${dir}/checksums.sig.bin" >/dev/null 2>&1 ||
      err "release signature is INVALID; not installing"
    say "Verified release signature."
    return
  fi

  err "could not check the release signature. Install OpenSSL 3 (e.g. \`brew install openssl@3\`) and retry, or set SLACK_REX_SKIP_SIGNATURE=1 to rely on the checksum alone. Releases before v0.5.0 are unsigned."
}

detect_os() {
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  case "$os" in
    darwin) printf 'darwin' ;;
    linux)  printf 'linux' ;;
    *)      err "unsupported operating system: $os (supported: darwin, linux)" ;;
  esac
}

detect_arch() {
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64)  printf 'amd64' ;;
    arm64|aarch64) printf 'arm64' ;;
    *)             err "unsupported architecture: $arch (supported: amd64, arm64)" ;;
  esac
}

resolve_version() {
  if [ -n "${SLACK_REX_VERSION:-}" ]; then
    case "$SLACK_REX_VERSION" in
      v*) printf '%s' "$SLACK_REX_VERSION" ;;
      *)  printf 'v%s' "$SLACK_REX_VERSION" ;;
    esac
    return
  fi
  api_tmp="$(mktemp)"
  fetch "https://api.github.com/repos/${REPO}/releases/latest" "$api_tmp"
  tag="$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$api_tmp" | head -n1)"
  rm -f "$api_tmp"
  [ -n "$tag" ] || err "failed to determine latest release from GitHub"
  printf '%s' "$tag"
}

choose_install_dir() {
  if [ -n "${INSTALL_DIR:-}" ]; then
    printf '%s' "$INSTALL_DIR"
    return
  fi
  if [ -d "/usr/local/bin" ] && [ -w "/usr/local/bin" ]; then
    printf '/usr/local/bin'
  elif [ -d "/opt/homebrew/bin" ] && [ -w "/opt/homebrew/bin" ]; then
    printf '/opt/homebrew/bin'
  else
    printf '%s/.local/bin' "$HOME"
  fi
}

main() {
  need_cmd tar
  need_cmd awk
  need_cmd sed
  need_cmd base64

  os="$(detect_os)"
  arch="$(detect_arch)"
  version="$(resolve_version)"
  install_dir="$(choose_install_dir)"

  asset="${BIN_NAME}_${version}_${os}_${arch}.tar.gz"
  base_url="https://github.com/${REPO}/releases/download/${version}"

  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' EXIT INT TERM

  say "Downloading ${BIN_NAME} ${version} (${os}/${arch})..."
  fetch "${base_url}/${asset}" "${tmp_dir}/${asset}"
  fetch "${base_url}/checksums.txt" "${tmp_dir}/checksums.txt"
  verify_signature "$base_url" "$tmp_dir"

  expected="$(awk -v f="$asset" '$2 == f {print $1}' "${tmp_dir}/checksums.txt" | head -n1)"
  [ -n "$expected" ] || err "checksum for ${asset} not found in checksums.txt"
  actual="$(sha256_file "${tmp_dir}/${asset}")"
  [ "$expected" = "$actual" ] || err "SHA-256 mismatch for ${asset} (expected ${expected}, got ${actual})"
  say "Verified SHA-256 checksum."

  tar -xzf "${tmp_dir}/${asset}" -C "$tmp_dir"
  [ -f "${tmp_dir}/${BIN_NAME}" ] || err "binary ${BIN_NAME} not found inside archive"

  mkdir -p "$install_dir"
  # Install via atomic rename so macOS code-signing never kills a running daemon/TUI.
  cp "${tmp_dir}/${BIN_NAME}" "${install_dir}/${BIN_NAME}.new"
  chmod 0755 "${install_dir}/${BIN_NAME}.new"
  mv "${install_dir}/${BIN_NAME}.new" "${install_dir}/${BIN_NAME}"

  say ""
  say "Installed ${BIN_NAME} ${version} -> ${install_dir}/${BIN_NAME}"
  case ":${PATH}:" in
    *":${install_dir}:"*) ;;
    *)
      say ""
      say "Add ${install_dir} to your PATH:"
      say "  export PATH=\"${install_dir}:\$PATH\""
      ;;
  esac
  say ""
  say "Next steps:"
  say "  1. Authenticate:   slack-rex auth"
  say "  2. Start daemon:   slack-rex service install"
  say "  3. Launch TUI:     slack-rex"
}

main "$@"
