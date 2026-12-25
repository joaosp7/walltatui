// Package ui is the terminal interface of the wallpaper picker.
package ui

import (
	"context"
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/joaosp7/walltatui/app/internal/catalog"
	"github.com/joaosp7/walltatui/app/internal/preview"
)

// cacheSize is how many previews are kept. Each is about as large as the
// preview pane, so a few MB with sharp graphics.
const cacheSize = 24

// SetWallpaper applies the image at path to the desktop.
type SetWallpaper func(ctx context.Context, path string) error

// previewKey identifies a preview: a changed file or pane needs a new one.
type previewKey struct {
	file catalog.Image
	box  image.Point // in pixels
}

type previewResult struct {
	key   previewKey
	image image.Image
	err   error
}

type previewMsg previewResult

type appliedMsg struct {
	name string
	err  error
}

// Model is the Bubble Tea model of the app.
type Model struct {
	dir          string
	setWallpaper SetWallpaper

	images   []catalog.Image
	selected int
	loadErr  error
	status   string
	applying bool

	width, height int         // the window, in cells
	cell          image.Point // a cell, in pixels

	cache   []previewResult // most recently used last
	loading bool            // a preview is being decoded
}

// New returns a model that picks from the images in dir.
func New(dir string, setWallpaper SetWallpaper) Model {
	// Bubble Tea assumes the same cell size until the terminal reports its own.
	m := Model{dir: dir, setWallpaper: setWallpaper, cell: image.Pt(10, 20)}
	m.reload()
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return tea.RequestImageSupport }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ImageSupportMsg:
		m.cell = image.Pt(msg.CellWidth, msg.CellHeight)
	case previewMsg:
		m.loading = false
		m.store(previewResult(msg))
	case appliedMsg:
		m.applying = false
		if msg.err != nil {
			m.status = "Could not set wallpaper: " + msg.err.Error()
		} else {
			m.status = "Set wallpaper: " + msg.name
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "pgup":
			m.move(-m.layout().bodyHeight)
		case "pgdown":
			m.move(m.layout().bodyHeight)
		case "r":
			m.status = ""
			m.reload()
		case "enter":
			cmd = m.apply()
		}
	}
	// Any message may change which preview is wanted.
	return m, tea.Batch(cmd, m.loadPreview())
}

// reload reads the folder again, keeping the same file selected if it's there.
func (m *Model) reload() {
	var path string
	if len(m.images) > 0 {
		path = m.images[m.selected].Path
	}
	m.images, m.loadErr = catalog.Load(m.dir)
	if i := slices.IndexFunc(m.images, func(i catalog.Image) bool { return i.Path == path }); i >= 0 {
		m.selected = i
	}
	m.move(0)
}

// move changes the selection by delta, stopping at the ends of the list.
func (m *Model) move(delta int) {
	m.selected = max(min(m.selected+delta, len(m.images)-1), 0)
}

func (m *Model) apply() tea.Cmd {
	if len(m.images) == 0 || m.applying {
		return nil
	}
	m.applying = true
	file := m.images[m.selected]
	m.status = "Setting wallpaper: " + file.Name()
	setWallpaper := m.setWallpaper
	return func() tea.Msg {
		return appliedMsg{name: file.Name(), err: setWallpaper(context.Background(), file.Path)}
	}
}

// wanted returns the key of the preview to show, if there is one to show.
func (m Model) wanted() (previewKey, bool) {
	l := m.layout()
	if len(m.images) == 0 || !l.fits {
		return previewKey{}, false
	}
	box := image.Pt(l.previewWidth*m.cell.X, l.bodyHeight*m.cell.Y)
	return previewKey{file: m.images[m.selected], box: box}, true
}

// loadPreview decodes the wanted preview unless it's cached. Only one is
// decoded at a time: when it's done, whatever is wanted by then is next, so
// scrolling fast skips the images in between.
func (m *Model) loadPreview() tea.Cmd {
	key, ok := m.wanted()
	if !ok || m.loading {
		return nil
	}
	if i := m.cached(key); i >= 0 {
		m.store(m.cache[i])
		return nil
	}
	m.loading = true
	return func() tea.Msg {
		img, err := preview.Load(key.file.Path, key.box)
		return previewMsg{key: key, image: img, err: err}
	}
}

func (m Model) cached(key previewKey) int {
	return slices.IndexFunc(m.cache, func(r previewResult) bool { return r.key == key })
}

// store puts a preview at the recently used end of the cache.
func (m *Model) store(result previewResult) {
	// A new slice, since copies of the model share the old one.
	cache := make([]previewResult, 0, len(m.cache)+1)
	for _, r := range m.cache {
		if r.key != result.key {
			cache = append(cache, r)
		}
	}
	cache = append(cache, result)
	m.cache = cache[max(len(cache)-cacheSize, 0):]
}

// currentPreview returns the preview to show for the selected image. While a
// resized one loads, it's the newest one at another size.
func (m Model) currentPreview() (previewResult, bool) {
	key, ok := m.wanted()
	if !ok {
		return previewResult{}, false
	}
	if i := m.cached(key); i >= 0 {
		return m.cache[i], true
	}
	for _, r := range slices.Backward(m.cache) {
		if r.key.file == key.file {
			return r, true
		}
	}
	return previewResult{}, false
}
