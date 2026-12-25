# WallTaTUI

A small macOS terminal wallpaper picker built with SwiftTUI.

## Run

```sh
swift run
```

The app creates `~/Documents/WallTaTui` on startup. Put image files directly
in that folder, then press `r` to reload them.

Controls:

- Arrow keys: move between images
- Enter: set the selected image on every connected display
- `r`: refresh the image list
- `q` or Escape: quit

Preview output uses Kitty graphics in Kitty/WezTerm, iTerm2 inline images in
iTerm2, and SwiftTUI ANSI truecolor cells elsewhere.

Supported extensions are PNG, JPG/JPEG, HEIC, GIF, TIFF, WebP, and Nikon NEF
RAW files when the macOS image APIs can decode them.
