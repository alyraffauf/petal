package tui

import (
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"bloomfx.dev/bloom"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type artifactPane struct {
	body                   artifactBodyGeometry
	path, source           string
	viewport               viewport.Model
	markdown               markdownCache
	dirty, focused, hidden bool
}

func readArtifact(cwd, path string) (string, error) {
	if !filepath.IsLocal(path) || !strings.EqualFold(filepath.Ext(path), ".md") {
		return "", errors.New("expected a workspace-relative .md file")
	}
	root, err := os.OpenRoot(cwd)
	if err != nil {
		return "", err
	}
	defer root.Close()
	file, err := root.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	const limit = 1 << 20
	if !info.Mode().IsRegular() || info.Size() > limit {
		return "", errors.New("expected a regular Markdown file up to 1 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if len(data) > limit {
		return "", errors.New("artifact exceeds 1 MiB")
	}
	return string(data), err
}

// A completed assistant reply can select a document with its final line.
// Subsequent turns refresh it even when the reply only describes the edit.
func (m *terminal) refreshArtifact(rows []entry) {
	a := &m.artifact
	path := a.path
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Role == "user" {
			break
		}
		if rows[i].Role != "assistant" {
			continue
		}
		reply := strings.TrimSpace(rows[i].Text)
		last := reply[strings.LastIndexByte(reply, '\n')+1:]
		if value, ok := strings.CutPrefix(last, "Artifact: "); ok {
			path = strings.TrimSpace(value)
			a.hidden = false
		}
		break
	}
	if path == "" {
		return
	}
	source, err := readArtifact(m.Cwd, path)
	if err != nil {
		source = "Could not open document · " + err.Error()
	}
	if a.path != path {
		*a = artifactPane{path: path, viewport: viewport.New(), dirty: true}
	}
	if a.source != source {
		a.dirty = true
		a.source = source
	}
}

func (m *terminal) artifactAvailable() bool {
	return m.artifact.path != "" && m.ask == nil && !m.reading && !m.showURL && m.launch == nil
}

// Bloom measures the space left after the session controls are laid out.
type artifactBodyLayout struct{ focused bool }

func (b artifactBodyLayout) View() string { return "" }
func (b artifactBodyLayout) Layout(ctx bloom.Context) bloom.Child {
	chat := bloom.Text("").ID("chat")
	document := bloom.Text("").ID("document")
	if ctx.Width >= 88 && ctx.Height >= 5 {
		return bloom.Row(bloom.Fill(chat), bloom.Fill(document)).Gap(2)
	}
	if b.focused {
		return document
	}
	return chat
}

type artifactBodyGeometry struct {
	size           image.Point
	focused        bool
	chat, document image.Rectangle
}

func (a *artifactPane) measureBody(w, h int) artifactBodyGeometry {
	size := image.Pt(w, h)
	if a.body.size != size || a.body.focused != a.focused {
		layout := bloom.New()
		layout.View(w, h, artifactBodyLayout{a.focused})
		chat, _ := layout.Frame().Rect("chat")
		document, _ := layout.Frame().Rect("document")
		a.body = artifactBodyGeometry{size, a.focused, chat, document}
	}
	return a.body
}

func (m *terminal) artifactView(v screen) tea.View {
	view := tea.NewView(renderChatWithArtifact(v, &m.chatHits, &m.artifact))
	if !m.artifact.focused {
		view.Cursor = m.chatHits.cursor
	}
	return view
}

func (a *artifactPane) render(w, height int, background string) string {
	// The outer frame already supplies the screen margins. Leave breathing
	// room on either side of the text and separate the document from its controls.
	inset := min(2, (w-1)/2)
	w -= 2 * inset
	gap := 0
	if height >= 12 {
		gap = 1
	}
	bodyHeight := max(0, height-2-2*gap)
	a.viewport.SetHeight(bodyHeight)
	if a.dirty || a.viewport.Width() != w {
		a.viewport.SetWidth(w)
		a.viewport.SetContentLines(a.markdown.renderLines(a.source, w))
		a.dirty = false
	}
	a.viewport.SetYOffset(a.viewport.YOffset())
	help := "F7 read · Esc hide"
	if a.focused {
		help = "↑↓ scroll · F7 chat"
	}
	rows := []string{richBand(clean(a.path), w, petalMuted, background, true)}
	if gap > 0 {
		rows = append(rows, "")
	}
	if bodyHeight > 0 {
		rows = append(rows, a.viewport.View())
	}
	if gap > 0 {
		rows = append(rows, "")
	}
	if height > 1 {
		rows = append(rows, richBand(help, w, petalMuted, background, false))
	}
	return lipgloss.NewStyle().Padding(0, inset).Render(strings.Join(rows, "\n"))
}
