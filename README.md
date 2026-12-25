# WallTaTUI

A small terminal wallpaper picker.

- **Linux (KDE Plasma)**: written in Go, in [`app`](app). Described below.
- **macOS**: written in Swift, in [`app/mac-os`](app/mac-os/README.md).

## Run

```sh
go run ./app/cmd/walltatui
```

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
