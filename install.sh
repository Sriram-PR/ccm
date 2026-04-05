#!/bin/sh
set -eu

REPO="Sriram-PR/ccm"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

info()  { printf '\033[34minfo\033[0m  %s\n' "$1"; }
done_() { printf '\033[32mdone\033[0m  %s\n' "$1"; }
fail()  { printf '\033[31merror\033[0m %s\n' "$1" >&2; exit 1; }

detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    case "$OS" in
        linux|darwin) ;;
        *) fail "Unsupported OS: $OS (only linux and macOS are supported)" ;;
    esac

    ARCH=$(uname -m)
    case "$ARCH" in
        x86_64|amd64)  ARCH="amd64" ;;
        aarch64|arm64) ARCH="arm64" ;;
        *) fail "Unsupported architecture: $ARCH" ;;
    esac
}

get_latest_version() {
    URL="https://api.github.com/repos/${REPO}/releases/latest"
    RESPONSE=$(curl -fsSL "$URL" 2>/dev/null) || fail "Could not fetch latest release from GitHub"
    # Extract tag_name without jq
    VERSION=$(printf '%s' "$RESPONSE" | grep '"tag_name"' | head -1 | sed 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/')
    if [ -z "$VERSION" ]; then
        fail "Could not determine latest version"
    fi
    # Strip v prefix for asset URL
    VERSION_NUM="${VERSION#v}"
}

download_and_install() {
    ASSET="ccm_${VERSION_NUM}_${OS}_${ARCH}.tar.gz"
    ASSET_URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"

    TMPDIR=$(mktemp -d)
    trap 'rm -rf "$TMPDIR"' EXIT

    info "Downloading ccm ${VERSION} for ${OS}/${ARCH}..."
    curl -fsSL "$ASSET_URL" -o "${TMPDIR}/${ASSET}" || fail "Download failed: ${ASSET_URL}"

    info "Extracting..."
    tar -xzf "${TMPDIR}/${ASSET}" -C "$TMPDIR"

    if [ ! -f "${TMPDIR}/ccm" ]; then
        fail "Binary not found in archive"
    fi

    # Try installing to INSTALL_DIR
    if [ -w "$INSTALL_DIR" ]; then
        install -m 755 "${TMPDIR}/ccm" "${INSTALL_DIR}/ccm"
    elif command -v sudo >/dev/null 2>&1; then
        info "Installing to ${INSTALL_DIR} (requires sudo)..."
        sudo install -m 755 "${TMPDIR}/ccm" "${INSTALL_DIR}/ccm"
    else
        # Fall back to ~/.local/bin
        INSTALL_DIR="$HOME/.local/bin"
        mkdir -p "$INSTALL_DIR"
        install -m 755 "${TMPDIR}/ccm" "${INSTALL_DIR}/ccm"
        printf '\n%s\n' "Installed to ${INSTALL_DIR}/ccm — make sure ${INSTALL_DIR} is in your PATH"
    fi
}

detect_platform
get_latest_version
download_and_install
done_ "ccm ${VERSION} installed to ${INSTALL_DIR}/ccm"
