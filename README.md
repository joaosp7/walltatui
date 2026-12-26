# WallTaTUI

A small terminal wallpaper picker.

- **Linux (KDE Plasma)**: written in Go, in [`app`](app). Described below.
- **macOS**: written in Swift, in [`app/mac-os`](app/mac-os/README.md).

## Install

On Linux (amd64 or arm64):

```sh
curl -fsSL https://raw.githubusercontent.com/joaosp7/walltatui/main/install.sh | bash
```

Or run `./install.sh` from a checkout. It downloads the latest release, checks
it against the release's checksums and installs the `walltatui` command in
`~/.local/bin`, adding that folder to your `PATH` if needed. Run it again to
update.

Set `BIN_DIR` to install elsewhere, or `VERSION` to pick a release:

```sh
VERSION=v0.1.0 BIN_DIR=~/bin ./install.sh
```

## Run

```sh
walltatui
```

Or, from source with [Go](https://go.dev/doc/install),
`go run ./app/cmd/walltatui`.

The app creates `WallTaTui` in your Documents folder on startup. Put image
files directly in that folder, then press `r` to reload them. Use `--dir` to
pick from another folder.

Controls:

- Arrow keys or `j`/`k`: move between images
- Page Up/Page Down: move by a page
- Enter: set the selected image on every monitor
- `r`: refresh the image list
- `q` or Escape: quit

Supported formats are PNG, JPEG, GIF, TIFF and WebP. Previews are sharp in
terminals with a graphics protocol, such as Ghostty and Kitty, and drawn with
colored half blocks elsewhere.

## Test

```sh
go test ./app/...
```

## Release

With the [GitHub CLI](https://cli.github.com) logged in, from an up-to-date
`main`:

```sh
./release.sh v1.2.3
```

This runs the tests, builds the Linux binaries (amd64 and arm64) and publishes
them as a GitHub release. Add `--dry-run` to only build them into `dist/`.
