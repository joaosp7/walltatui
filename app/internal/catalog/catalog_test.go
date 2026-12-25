package catalog

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadFiltersAndSorts(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"img10.png", "IMG2.JPG", "img1.webp", "notes.txt", "raw.nef", "photo.heic"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "img1.webp"), filepath.Join(dir, "link.gif")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "broken.png")); err != nil {
		t.Fatal(err)
	}

	images, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, image := range images {
		names = append(names, image.Name())
	}
	want := []string{"img1.webp", "IMG2.JPG", "img10.png", "link.gif"}
	if !slices.Equal(names, want) {
		t.Errorf("got %q, want %q", names, want)
	}
}

func TestLoadMissingFolder(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected an error")
	}
}

func TestNaturalCompare(t *testing.T) {
	ordered := []string{"1.png", "2.png", "10.png", "99999999999999999999998.png", "99999999999999999999999.png", "a.png", "B.png", "b1.png", "b01x.png", "c.png"}
	for i := range ordered {
		for j := range ordered {
			got := naturalCompare(ordered[i], ordered[j])
			if (got < 0) != (i < j) || (got > 0) != (i > j) {
				t.Errorf("compare(%q, %q) = %d", ordered[i], ordered[j], got)
			}
		}
	}
}

func TestParseDocumentsDir(t *testing.T) {
	tests := map[string]string{
		"# comment\nXDG_DOCUMENTS_DIR=\"$HOME/Documentos\"\n": "/home/me/Documentos",
		`XDG_DOCUMENTS_DIR="/data/docs/"`:                     "/data/docs",
		`XDG_DOCUMENTS_DIR="$HOME/"`:                          "/home/me",
		`XDG_DOCUMENTS_DIR="relative"`:                        "",
		`XDG_DOWNLOAD_DIR="$HOME/Downloads"`:                  "",
	}
	for config, want := range tests {
		if got := parseDocumentsDir(config, "/home/me"); got != want {
			t.Errorf("parse(%q) = %q, want %q", config, got, want)
		}
	}
}

func TestEnsureDefaultDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	dir, err := EnsureDefaultDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Documents", FolderName); dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("folder was not created: %v", err)
	}
}
