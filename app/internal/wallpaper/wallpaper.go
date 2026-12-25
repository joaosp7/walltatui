// Package wallpaper sets the KDE Plasma desktop wallpaper.
package wallpaper

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	tool    = "plasma-apply-wallpaperimage"
	timeout = 15 * time.Second
)

// Set shows the image at path, which must be absolute, on every monitor.
func Set(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	output, err := exec.CommandContext(ctx, tool, path).CombinedOutput()
	switch {
	case err == nil:
		return nil
	case errors.Is(err, exec.ErrNotFound):
		return fmt.Errorf("%s not found, KDE Plasma is required", tool)
	case ctx.Err() != nil:
		return fmt.Errorf("%s: %w", tool, ctx.Err())
	}
	// Plasma explains failures on stdout.
	if message := strings.TrimSpace(string(output)); message != "" {
		return errors.New(message)
	}
	return fmt.Errorf("%s: %w", tool, err)
}
