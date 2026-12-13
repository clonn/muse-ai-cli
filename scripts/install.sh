#!/bin/sh
# Install the v0.2.0 Apple Silicon release using only tools included in macOS.
set -eu

main() {
    version=0.2.0
    archive=muse-ai-macos-arm64.tar.gz
    checksum=27f62ed0d76fbb85d0dfcdd8964bc151b26b86feff703d0e94618c8a626b1bbf
    url="https://github.com/clonn/muse-ai-cli/releases/download/v$version/$archive"

    if [ "$(/usr/bin/uname -s)" != Darwin ] || [ "$(/usr/sbin/sysctl -n hw.optional.arm64 2>/dev/null || true)" != 1 ]; then
        echo "This release requires an Apple Silicon Mac." >&2
        exit 1
    fi
    os_version=$(/usr/bin/sw_vers -productVersion)
    if [ "${os_version%%.*}" -lt 15 ]; then
        echo "This release requires macOS 15 or later (found $os_version)." >&2
        exit 1
    fi

    bin_dir=${MUSE_AI_BIN_DIR:-"$HOME/.local/bin"}
    work=$(/usr/bin/mktemp -d)
    pending=
    trap 'if [ -n "$pending" ]; then /bin/rm -f "$pending"; fi; /bin/rm -rf "$work"' 0
    trap 'exit 1' HUP INT TERM

    /usr/bin/curl --fail --silent --show-error --location --retry 2 --output "$work/$archive" "$url"
    (cd "$work" && printf '%s  %s\n' "$checksum" "$archive" | /usr/bin/shasum -a 256 -c -)
    helper=muse-ai-native-$version
    /usr/bin/tar -xzf "$work/$archive" -C "$work" muse-ai "$helper"
    /bin/mkdir -p "$bin_dir"
    if [ -d "$bin_dir/muse-ai" ]; then
        echo "A directory already exists at $bin_dir/muse-ai." >&2
        exit 1
    fi
    pending=$(/usr/bin/mktemp "$bin_dir/.muse-ai.XXXXXXXX")
    /usr/bin/install -m 755 "$work/$helper" "$pending"
    /bin/mv -f "$pending" "$bin_dir/$helper"
    pending=$(/usr/bin/mktemp "$bin_dir/.muse-ai.XXXXXXXX")
    /usr/bin/install -m 755 "$work/muse-ai" "$pending"
    "$pending" --version
    /bin/mv -f "$pending" "$bin_dir/muse-ai"
    pending=
    printf 'Installed %s/muse-ai\n' "$bin_dir"
}

main "$@"
