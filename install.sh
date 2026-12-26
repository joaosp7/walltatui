#!/usr/bin/env bash
# Downloads the latest walltatui release and installs it as a terminal command.
#
# Usage: ./install.sh
# Set BIN_DIR to install somewhere other than ~/.local/bin, and VERSION (such
# as v0.1.0) to install a specific release.
set -euo pipefail

releases=https://github.com/joaosp7/walltatui/releases

die() {
	echo "install.sh: $*" >&2
	exit 1
}

fetch() {
	curl -fsSL --proto '=https' --retry 3 "$@"
}

# Everything runs from main, called on the last line, so that a partly
# downloaded script does nothing when piped into bash.
main() {
	[ "$(uname -s)" = Linux ] || die "this installs the Linux app; for macOS see app/mac-os/README.md"
	local tool
	for tool in curl tar sha256sum; do
		command -v "$tool" >/dev/null || die "$tool is required"
	done

	local arch
	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) die "no release for $(uname -m); build from source with Go instead" ;;
	esac

	local version=${VERSION:-}
	if [ -z "$version" ]; then
		# The latest release page redirects to the page of its tag.
		version=$(fetch -o /dev/null -w '%{url_effective}' "$releases/latest") ||
			die "could not find the latest release"
		version=${version##*/}
	fi
	[[ $version =~ ^v[0-9][0-9A-Za-z.-]*$ ]] || die "unexpected version: $version"

	local bin_dir=${BIN_DIR:-$HOME/.local/bin}
	mkdir -p -- "$bin_dir"
	bin_dir=$(cd -- "$bin_dir" && pwd)

	# Download next to the destination so that the final move is atomic: a failed
	# install keeps the current version, and updating a running one works.
	# Global, because the trap runs after main returns.
	tmp=$(mktemp -d "$bin_dir/.walltatui.XXXXXX")
	trap 'rm -rf -- "$tmp"' EXIT

	local name=walltatui_${version}_linux_$arch
	echo "Downloading walltatui $version ($arch)..."
	fetch -o "$tmp/$name.tar.gz" "$releases/download/$version/$name.tar.gz" ||
		die "could not download $name.tar.gz"
	fetch -o "$tmp/checksums.txt" "$releases/download/$version/checksums.txt" ||
		die "could not download checksums.txt"
	(cd -- "$tmp" && grep -F "  $name.tar.gz" checksums.txt | sha256sum --check --status) ||
		die "checksum mismatch for $name.tar.gz"

	tar -xzf "$tmp/$name.tar.gz" -C "$tmp" --no-same-owner "$name/walltatui"
	mv -fT -- "$tmp/$name/walltatui" "$bin_dir/walltatui"
	echo "Installed $bin_dir/walltatui"

	add_to_path "$bin_dir"
}

# add_to_path makes sure the login shell finds commands in the folder $1.
add_to_path() {
	local bin_dir=$1 quoted line rc
	case ":$PATH:" in
	*":$bin_dir:"*)
		echo "Run it with: walltatui"
		return
		;;
	esac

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
		return
		;;
	esac

	mkdir -p -- "$(dirname -- "$rc")"
	if ! grep -qsxF -- "$line" "$rc"; then
		printf '\n# Added by the walltatui installer\n%s\n' "$line" >>"$rc"
		echo "Added $bin_dir to PATH in $rc"
	fi
	echo "Open a new terminal, then run: walltatui"
}

main "$@"
