package wallpaper

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeTool puts a shell script in place of Plasma's tool, so the tests never
// change the real wallpaper.
func fakeTool(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tool), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestSetPassesPath(t *testing.T) {
	out := filepath.Join(t.TempDir(), "args")
	t.Setenv("OUT", out)
	fakeTool(t, `printf '%s|' "$@" > "$OUT"`)
	if err := Set(context.Background(), "/walls/my $photo.png"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "/walls/my $photo.png|" {
		t.Errorf("got arguments %q", got)
	}
}

func TestSetReportsToolMessage(t *testing.T) {
	fakeTool(t, "echo 'cannot identify it as a wallpaper'; exit 1")
	err := Set(context.Background(), "/a.png")
	if err == nil || err.Error() != "cannot identify it as a wallpaper" {
		t.Errorf("got %v", err)
	}
}

func TestSetWithoutPlasma(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := Set(context.Background(), "/a.png")
	if err == nil || !strings.Contains(err.Error(), "KDE Plasma is required") {
		t.Errorf("got %v", err)
	}
}
