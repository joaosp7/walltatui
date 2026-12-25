// Command walltatui is a terminal wallpaper picker for KDE Plasma.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/joaosp7/walltatui/app/internal/catalog"
	"github.com/joaosp7/walltatui/app/internal/ui"
	"github.com/joaosp7/walltatui/app/internal/wallpaper"
)

func main() {
	dir := flag.String("dir", "", "folder with the images (default: WallTaTui in your Documents folder)")
	flag.Parse()
	if err := run(*dir); err != nil {
		fmt.Fprintln(os.Stderr, "walltatui:", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	var err error
	if dir == "" {
		dir, err = catalog.EnsureDefaultDir()
	} else {
		// Plasma needs absolute image paths.
		dir, err = filepath.Abs(dir)
	}
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(ui.New(dir, wallpaper.Set)).Run()
	return err
}
