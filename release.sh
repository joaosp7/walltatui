#!/usr/bin/env bash
# Builds the Linux binaries and publishes them as a GitHub release.
#
# Usage: ./release.sh v1.2.3 [--dry-run]
# With --dry-run, only tests and builds into dist/; nothing is published.
set -euo pipefail

die() {
	echo "release.sh: $*" >&2
	exit 1
}

usage="usage: ./release.sh v1.2.3 [--dry-run]"
[ $# -ge 1 ] && [ $# -le 2 ] || die "$usage"
version=$1
dry_run=false
if [ $# -eq 2 ]; then
	[ "$2" = --dry-run ] || die "$usage"
	dry_run=true
fi
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] ||
	die "version must look like v1.2.3 or v1.2.3-beta.1, got: $version"

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
command -v go >/dev/null || die "Go is required: https://go.dev/doc/install"

# Only release what is on GitHub's main, so the tag matches the binaries.
if ! $dry_run; then
	command -v gh >/dev/null || die "the GitHub CLI is required: https://cli.github.com"
	gh auth status >/dev/null 2>&1 || die "not logged in to GitHub; run: gh auth login"
	[ "$(git branch --show-current)" = main ] || die "switch to main first"
	[ -z "$(git status --porcelain)" ] || die "commit or stash your changes first"
	git fetch --quiet origin main
	[ "$(git rev-parse HEAD)" = "$(git rev-parse FETCH_HEAD)" ] ||
		die "main differs from GitHub; pull or push first"
	remote_tag=$(git ls-remote --tags origin "refs/tags/$version")
	[ -z "$remote_tag" ] || die "tag $version already exists on GitHub"
fi

echo "Testing..."
go test ./app/...

rm -rf dist
mkdir dist
for arch in amd64 arm64; do
	name=walltatui_${version}_linux_$arch
	echo "Building $name..."
	mkdir "dist/$name"
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch \
		go build -trimpath -ldflags="-s -w" -o "dist/$name/walltatui" ./app/cmd/walltatui
	cp README.md "dist/$name/"
	tar -C dist --owner=0 --group=0 -czf "dist/$name.tar.gz" "$name"
	rm -r "dist/$name"
done
(cd dist && sha256sum -- *.tar.gz >checksums.txt)

if $dry_run; then
	echo "Dry run: built these files, published nothing:"
	ls dist
	exit 0
fi

flags=()
if [[ $version == *-* ]]; then flags+=(--prerelease); fi

echo "Publishing $version..."
gh release create "$version" dist/*.tar.gz dist/checksums.txt \
	--target "$(git rev-parse HEAD)" --title "$version" --generate-notes "${flags[@]}"
