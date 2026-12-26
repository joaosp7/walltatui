#!/usr/bin/env bash
# Builds walltatui and installs it as a terminal command.
#
# Usage: ./install.sh
# Set BIN_DIR to install somewhere other than ~/.local/bin.
set -euo pipefail

die() {
	echo "install.sh: $*" >&2
	exit 1
}

[ "$(uname -s)" = Linux ] || die "this installs the Linux app; for macOS see app/mac-os/README.md"
command -v go >/dev/null || die "Go is required to build walltatui: https://go.dev/doc/install"

repo=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
bin_dir=${BIN_DIR:-$HOME/.local/bin}
mkdir -p -- "$bin_dir"
bin_dir=$(cd -- "$bin_dir" && pwd)

# Build to a temporary file so a failed build keeps the installed version, and
# an update works while walltatui is running.
tmp=$(mktemp -d "$bin_dir/.walltatui.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT

echo "Building walltatui..."
(cd -- "$repo" && go build -o "$tmp/walltatui" ./app/cmd/walltatui)
mv -fT -- "$tmp/walltatui" "$bin_dir/walltatui"
echo "Installed $bin_dir/walltatui"

case ":$PATH:" in
*":$bin_dir:"*)
	echo "Run it with: walltatui"
	exit 0
	;;
esac

# The folder is not on PATH yet, so add it to the login shell's config.
printf -v quoted '%q' "$bin_dir"
line="export PATH=$quoted:\$PATH"
case "$(basename -- "${SHELL:-}")" in
bash) rc=$HOME/.bashrc ;;
zsh) rc=${ZDOTDIR:-$HOME}/.zshrc ;;
fish)
	rc=${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish
	line="fish_add_path --path $quoted"
	;;
*)
	echo "Add $bin_dir to your PATH to run it with: walltatui"
	exit 0
	;;
esac

mkdir -p -- "$(dirname -- "$rc")"
if ! grep -qsxF -- "$line" "$rc"; then
	printf '\n# Added by the walltatui installer\n%s\n' "$line" >>"$rc"
	echo "Added $bin_dir to PATH in $rc"
fi
echo "Open a new terminal, then run: walltatui"
