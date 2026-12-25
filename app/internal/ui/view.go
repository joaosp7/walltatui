package ui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	frameX    = 2 // border and padding, on each side
	frameY    = 1 // border, on each side
	bodyTop   = 2 // the title and a blank line
	bodyBelow = 3 // a blank line, the status and the help
	columnGap = 2
	minWidth  = 36
	minHeight = 12
	maxList   = 40
	help      = "↑/↓ navigate  Enter set  r refresh  q/Esc quit"
)

var (
	frameStyle    = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1)
	titleStyle    = lipgloss.NewStyle().Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	statusStyle   = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
)

// layout is the size of each pane, in cells.
type layout struct {
	fits         bool // the window is large enough to draw in
	innerWidth   int
	listWidth    int
	previewWidth int
	bodyHeight   int
}

func (m Model) layout() layout {
	inner := m.width - 2*frameX
	list := min(inner/3, maxList)
	return layout{
		fits:         m.width >= minWidth && m.height >= minHeight,
		innerWidth:   inner,
		listWidth:    list,
		previewWidth: inner - list - columnGap,
		bodyHeight:   m.height - 2*frameY - bodyTop - bodyBelow,
	}
}

// View implements tea.Model.
func (m Model) View() tea.View {
	l := m.layout()
	if !l.fits {
		view := tea.NewView("")
		if m.width > 0 {
			view.SetContent(ansi.Truncate("Window too small", m.width, ""))
		}
		view.AltScreen = true
		return view
	}

	line := func(s string) string { return ansi.Truncate(printable(s), l.innerWidth, "…") }
	list := lipgloss.NewStyle().Width(l.listWidth + columnGap).Height(l.bodyHeight).Render(m.list(l))
	pane, images := m.preview(l)
	content := strings.Join([]string{
		titleStyle.Render(line("WallTaTUI - " + m.dir)),
		"",
		lipgloss.JoinHorizontal(lipgloss.Top, list, pane),
		"",
		statusStyle.Render(line(m.statusText())),
		helpStyle.Render(line(help)),
	}, "\n")

	view := tea.NewView(frameStyle.Render(lipgloss.NewStyle().Width(l.innerWidth).Render(content)))
	view.Images = images
	view.AltScreen = true
	view.WindowTitle = "WallTaTUI"
	return view
}

// list renders the page of file names that holds the selected one.
func (m Model) list(l layout) string {
	start := m.selected / l.bodyHeight * l.bodyHeight
	end := min(start+l.bodyHeight, len(m.images))
	var rows []string
	for i := start; i < end; i++ {
		name := ansi.Truncate(printable(m.images[i].Name()), l.listWidth-2, "…")
		if i == m.selected {
			rows = append(rows, selectedStyle.Render("> "+name))
		} else {
			rows = append(rows, "  "+name)
		}
	}
	return strings.Join(rows, "\n")
}

// preview returns the text of the preview pane and the picture over it.
func (m Model) preview(l layout) (string, []tea.Image) {
	if len(m.images) == 0 {
		return "No images found", nil
	}
	result, ok := m.currentPreview()
	switch {
	case !ok:
		return "Loading…", nil
	case result.err != nil:
		return ansi.Truncate("Preview unavailable", l.previewWidth, "…"), nil
	}
	return "", []tea.Image{{
		Image:  result.image,
		X:      frameX + l.listWidth + columnGap,
		Y:      frameY + bodyTop,
		Width:  l.previewWidth,
		Height: l.bodyHeight,
	}}
}

func (m Model) statusText() string {
	switch {
	case m.loadErr != nil:
		return "Could not read the folder: " + m.loadErr.Error()
	case m.status == "" && len(m.images) == 0:
		return "Place images in " + m.dir
	}
	return m.status
}

// printable replaces control characters, which file names may contain and
// which would otherwise reach the terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}
