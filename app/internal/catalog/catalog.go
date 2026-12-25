// Package catalog finds the wallpaper images in a folder.
package catalog

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// FolderName is the folder created inside the user's Documents folder.
const FolderName = "WallTaTui"

var extensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".tif": true, ".tiff": true, ".webp": true,
}

// Image is a wallpaper file. It is comparable, and changes when the file does.
type Image struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// Name returns the image's file name.
func (i Image) Name() string { return filepath.Base(i.Path) }

// EnsureDefaultDir creates the default wallpaper folder if needed and returns
// its path.
func EnsureDefaultDir() (string, error) {
	documents, err := documentsDir()
	if err != nil {
		return "", fmt.Errorf("locate the Documents folder: %w", err)
	}
	dir := filepath.Join(documents, FolderName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create the wallpaper folder: %w", err)
	}
	return dir, nil
}

// documentsDir follows xdg-user-dirs, whose folder names depend on the locale.
func documentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if config, err := os.UserConfigDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(config, "user-dirs.dirs")); err == nil {
			if dir := parseDocumentsDir(string(data), home); dir != "" {
				return dir, nil
			}
		}
	}
	return filepath.Join(home, "Documents"), nil
}

// parseDocumentsDir returns "" when the setting is missing or is not a path
// that the user-dirs.dirs format allows: absolute, or relative to $HOME.
func parseDocumentsDir(config, home string) string {
	for line := range strings.Lines(config) {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "XDG_DOCUMENTS_DIR=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"`)
		if rest, ok := strings.CutPrefix(value, "$HOME"); ok && (rest == "" || rest[0] == '/') {
			return filepath.Join(home, rest)
		}
		if filepath.IsAbs(value) {
			return filepath.Clean(value)
		}
	}
	return ""
}

// Load returns the supported images directly inside dir, in natural order.
func Load(dir string) ([]Image, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var images []Image
	for _, entry := range entries {
		if !extensions[strings.ToLower(filepath.Ext(entry.Name()))] {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		// Stat rather than entry.Info, so symlinks to images are listed.
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		images = append(images, Image{Path: path, Size: info.Size(), ModTime: info.ModTime()})
	}
	slices.SortFunc(images, func(a, b Image) int { return naturalCompare(a.Name(), b.Name()) })
	return images, nil
}

// naturalCompare ignores case and orders digit runs by value, so that "2"
// comes before "10".
func naturalCompare(a, b string) int {
	x, y := strings.ToLower(a), strings.ToLower(b)
	for x != "" && y != "" {
		dx, dy := digits(x), digits(y)
		if dx == "" || dy == "" {
			if x[0] != y[0] {
				return cmp.Compare(x[0], y[0])
			}
			x, y = x[1:], y[1:]
			continue
		}
		// Compared as text, since a run may be too long for an integer.
		nx, ny := strings.TrimLeft(dx, "0"), strings.TrimLeft(dy, "0")
		if c := cmp.Or(cmp.Compare(len(nx), len(ny)), cmp.Compare(nx, ny)); c != 0 {
			return c
		}
		x, y = x[len(dx):], y[len(dy):]
	}
	return cmp.Or(cmp.Compare(len(x), len(y)), cmp.Compare(a, b))
}

// digits returns the run of ASCII digits s starts with.
func digits(s string) string {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	return s[:end]
}
