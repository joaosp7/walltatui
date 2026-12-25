package ui

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func writeImage(t *testing.T, dir, name string) {
	t.Helper()
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
}

func newModel(t *testing.T, set SetWallpaper, names ...string) Model {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		writeImage(t, dir, name)
	}
	return New(dir, set)
}

func send(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func key(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	}
	return tea.KeyPressMsg{Code: rune(name[0]), Text: name}
}

var window = tea.WindowSizeMsg{Width: 80, Height: 24}

func TestNavigationStopsAtEnds(t *testing.T) {
	m := newModel(t, nil, "a.png", "b.png")
	for _, step := range []struct {
		key  string
		want int
	}{{"up", 0}, {"down", 1}, {"down", 1}, {"up", 0}} {
		m, _ = send(m, key(step.key))
		if m.selected != step.want {
			t.Fatalf("after %s: selected %d, want %d", step.key, m.selected, step.want)
		}
	}
}

func TestFastScrollingLoadsOnlyTheLastImage(t *testing.T) {
	m := newModel(t, nil, "a.png", "b.png", "c.png")
	m, loadA := send(m, window)
	if loadA == nil {
		t.Fatal("no preview requested")
	}
	for range 2 {
		var cmd tea.Cmd
		if m, cmd = send(m, key("down")); cmd != nil {
			t.Fatal("a second preview was requested while one was loading")
		}
	}
	m, loadC := send(m, loadA())
	if view := m.View(); len(view.Images) != 0 {
		t.Error("the preview of another image is shown")
	}
	if loadC == nil {
		t.Fatal("the selected image was not requested")
	}
	m, cmd := send(m, loadC())
	if cmd != nil {
		t.Error("a cached preview was requested again")
	}
	if got := m.cache[len(m.cache)-1].key.file.Name(); got != "c.png" {
		t.Errorf("loaded %s, want c.png", got)
	}
	if view := m.View(); len(view.Images) != 1 {
		t.Error("the preview is not shown")
	}
}

func TestResizeKeepsPreviewUntilTheNewOneLoads(t *testing.T) {
	m := newModel(t, nil, "a.png")
	m, load := send(m, window)
	m, _ = send(m, load())
	m, reload := send(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	if reload == nil {
		t.Error("no preview requested for the new size")
	}
	if len(m.View().Images) != 1 {
		t.Error("the old preview disappeared")
	}
}

func TestCacheIsBounded(t *testing.T) {
	var m Model
	for i := range cacheSize * 2 {
		m.store(previewResult{key: previewKey{box: image.Pt(i, 0)}})
	}
	if len(m.cache) != cacheSize {
		t.Errorf("cache holds %d previews", len(m.cache))
	}
	if m.cached(previewKey{box: image.Pt(cacheSize*2-1, 0)}) < 0 {
		t.Error("the newest preview was dropped")
	}
}

func TestEnterSetsWallpaper(t *testing.T) {
	var got string
	var result error
	m := newModel(t, func(_ context.Context, path string) error {
		got = path
		return result
	}, "a.png", "b.png")
	m, _ = send(m, key("down"))

	m, cmd := send(m, key("enter"))
	if _, again := send(m, key("enter")); again != nil {
		t.Error("Enter was not ignored while setting the wallpaper")
	}
	m, _ = send(m, cmd())
	if filepath.Base(got) != "b.png" || m.status != "Set wallpaper: b.png" {
		t.Errorf("set %q, status %q", got, m.status)
	}

	result = errors.New("no session")
	m, cmd = send(m, key("enter"))
	m, _ = send(m, cmd())
	if m.status != "Could not set wallpaper: no session" {
		t.Errorf("status %q", m.status)
	}
}

func TestRefreshKeepsSelection(t *testing.T) {
	m := newModel(t, nil, "b.png", "c.png")
	m, _ = send(m, key("down"))
	writeImage(t, m.dir, "a.png")
	m, _ = send(m, key("r"))
	if len(m.images) != 3 || m.images[m.selected].Name() != "c.png" {
		t.Errorf("selected %d of %d", m.selected, len(m.images))
	}
	for _, img := range m.images {
		if err := os.Remove(img.Path); err != nil {
			t.Fatal(err)
		}
	}
	m, _ = send(m, key("r"))
	if len(m.images) != 0 || m.selected != 0 {
		t.Errorf("selected %d of %d", m.selected, len(m.images))
	}
	m, _ = send(m, window)
	if !strings.Contains(m.View().Content, "No images found") {
		t.Error("the empty folder is not reported")
	}
}

func TestViewFillsWindow(t *testing.T) {
	long := strings.Repeat("long name ", 20) + "\x1b[31m.png"
	for _, names := range [][]string{nil, {"a.png"}, {"a.png", long, "日本語の壁紙の名前がとても長い場合.png"}} {
		m := newModel(t, nil, names...)
		for width := range 100 {
			for _, height := range []int{0, 1, 11, 12, 24} {
				m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: height})
				view := m.View()
				if strings.Contains(view.Content, "\x1b[31m") {
					t.Fatal("a file name's escape sequence reached the terminal")
				}
				if !m.layout().fits {
					if ansi.StringWidth(view.Content) > width {
						t.Fatalf("%dx%d: content is too wide", width, height)
					}
					continue
				}
				if w, h := lipgloss.Size(view.Content); w != width || h != height {
					t.Fatalf("%dx%d window, %dx%d view", width, height, w, h)
				}
			}
		}
	}
}
