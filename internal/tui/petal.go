package tui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"
)

const (
	terminalBackground = ""
	roseHex            = "#ffaed3"
	petalInk           = "19;17;23"
	petalText          = "244;238;244"
	petalRose          = "255;174;211"
	petalAmber         = "255;203;104"
	petalMuted         = "177;163;181"
	petalSurface       = "49;38;51"
)

// The ribbon and interactive accents use the same perceptual gradient.
var ribbonPalette = func() [256]string {
	var colors []colorful.Color
	for _, hex := range []string{"#131117", "#573e72", roseHex, "#fff0ef"} {
		c, err := colorful.Hex(hex)
		if err != nil {
			panic(err)
		}
		colors = append(colors, c)
	}
	var palette [256]string
	for i := range palette {
		t := float64(i) * float64(len(colors)-1) / float64(len(palette)-1)
		start := min(int(t), len(colors)-2)
		r, g, b := colors[start].BlendLab(colors[start+1], t-float64(start)).Clamped().RGB255()
		palette[i] = fmt.Sprintf("%d;%d;%d", r, g, b)
	}
	return palette
}()
var selectionBand = ribbonPalette[40]

var wordmark = func() string {
	var mark strings.Builder
	for i, letter := range "petal" {
		fmt.Fprintf(&mark, "\x1b[38;2;%sm%c", ribbonPalette[132+i*28], letter)
	}
	mark.WriteString("\x1b[39m")
	return mark.String()
}()

func canvasBackground(transparent bool) string {
	if transparent {
		return terminalBackground
	}
	return petalInk
}

func petalMasthead(w, frame int, title, status string, working bool, background string, limitedColor bool) string {
	label := "  " + wordmark + "  " + title
	lw := w * 31 / 100
	rw := w - lw - w*53/100
	if w < 80 {
		lw = w * 40 / 100
		rw = w / 4
		lw = max(lw, min(w/2, ansi.StringWidth(label)+1))
	}
	left := ansi.Truncate(label, max(0, lw-1), "…")
	right := ansi.Truncate(status, max(0, rw-2), "…")
	right = strings.Repeat(" ", max(0, rw-ansi.StringWidth(right)-1)) + right
	if limitedColor {
		color := petalRose
		if status == "needs input" {
			color = petalAmber
		}
		return richBand(left, lw, petalText, background, true) + richBand("", w-lw-rw, petalText, background, false) + richBand(right, rw, color, background, false)
	}
	phase := float64(frame) * .07
	statusColor := petalRose
	if status == "needs input" {
		statusColor = petalAmber
	} else if working {
		statusColor = ribbonPalette[195+int(26*math.Sin(phase*2))]
	}
	sample := func(x, y float64) string {

		center := .51 + .46*math.Sin(8*x+phase) + .18*math.Sin(17*x-phase*.55)
		edge := y - center
		envelope := math.Exp(-13 * (x - .55) * (x - .55))
		pearl := envelope * math.Exp(-edge*edge*11)
		blush := envelope * math.Exp(-math.Pow(edge+.48, 2)*3)
		violet := envelope * math.Exp(-math.Pow(edge-.45, 2)*4)
		return ribbonPalette[min(255, int(190*pearl+53*blush+40*violet))]
	}
	var band strings.Builder
	for x := lw; x < w-rw; x++ {
		t := float64(x) / float64(max(1, w-1))
		bottom, top := sample(t, .75), sample(t, .25)
		if working {
			pos := float64(x-lw) / float64(max(1, w-rw-lw))
			top, bottom = tideColor(pos, frame), tideColor(pos+.17, frame)
		}
		fmt.Fprintf(&band, "\x1b[38;2;%s;48;2;%sm▄", bottom, top)
	}
	return richBand(left, lw, petalText, background, true) + band.String() + "\x1b[0m" + richBand(right, rw, statusColor, background, false)
}

func petalLabel(s string) string {
	return strings.ReplaceAll(clean(s), "\n", " ")
}

func petal(v screen) string {
	return renderChat(v, &chatHitTargets{})
}

func renderChat(v screen, hits *chatHitTargets) string {
	return renderChatWithArtifact(v, hits, nil)
}

func renderChatWithArtifact(v screen, hits *chatHitTargets, artifact *artifactPane) string {
	*hits = chatHitTargets{}
	surface := petalSurface
	if v.limitedColor {
		surface = v.background
	}
	w, h := v.Width, v.Height
	if w < 1 || h < 1 {
		return ""
	}
	footer := 1
	if h >= 8 {
		footer = 2
	}
	// Keep the composer compact when the terminal has few rows.
	paddedInput := h >= 18
	if paddedInput {
		footer += 3 // Two rows inside the composer and one before the shortcuts.
	}
	header := min(1, h-footer)
	route := strings.Trim(petalLabel(v.Model)+" / "+petalLabel(v.Account), " /")
	status := petalLabel(v.Status)
	switch v.connection {
	case connecting:
		status = "connecting"
	case connectionFailed:
		status = "connection failed"
	}
	if v.usage != nil && v.usage.Size > 0 && w >= 78 {
		status += fmt.Sprintf(" · %.0f%% ctx", float64(v.usage.Used)*100/float64(v.usage.Size))
	}
	primary, extra, _ := strings.Cut(status, " · ")
	state := primary
	if v.question != nil {
		state = "needs input"
	}
	var rows []string
	if header > 0 {
		rows = append(rows, petalMasthead(w, v.Frame, "session", state, v.Busy, v.background, v.limitedColor))
	}
	if h >= 8 {
		context := route
		if extra != "" {
			context += " · " + extra
		}
		if state != primary || ansi.StringWidth(state)+2 > w*16/100 {
			context = strings.Trim(context+" · "+primary, " ·")
		}
		rows = append(rows, richBand("  "+context, w, petalMuted, v.background, false))
		if h >= 12 {
			rows = append(rows, richBand("", w, petalText, v.background, false))
		}
		header = len(rows)
	}
	if v.notice != nil && h-header-footer >= 3 {
		message := string(v.notice.Severity) + " · " + v.notice.Title
		if v.notice.Description != nil {
			message += " · " + *v.notice.Description
		}
		for _, line := range strings.Split(ansi.Hardwrap(clean(message), max(1, w-2), true), "\n") {
			if len(rows)-header >= min(4, h-header-footer-1) {
				break
			}
			rows = append(rows, richBand(" "+line, w, petalRose, surface, true))
		}
		header = len(rows)
	}
	menuHeight := min(5, len(v.commands), max(0, h-header-footer-1))
	menuHeading := 0
	if len(v.commands) > 1 && h-header-footer-menuHeight >= 3 && w >= 32 {
		menuHeading = 1
		if h >= 22 {
			menuHeading++
		}
	}
	menuGap := 0
	if menuHeight > 0 && paddedInput {
		menuGap = 1
	}
	model := v.Model
	if v.activeModel != "" {
		model = v.activeModel
	}
	input := "Ask " + petalLabel(model) + "…"
	action := chatSend
	switch {
	case v.question != nil:
		input = fmt.Sprintf("Type an option number (1–%d)", len(v.question.options))
		if v.question.form != nil {
			input = "Enter a JSON object"
		}
		action = chatConfirm
	case v.connection == connectionFailed:
		input, action = "Enter retry   Tab subscription", ""
	case v.busyAction != "" && len(v.commands) == 0:
		action = v.busyAction
	case len(v.commands) > 0:
		action = chatRun
	case v.connection == connecting || v.Busy:
		action = ""
	}
	aw := 0
	actionLabel := ""
	if w >= 38 && action != "" && action != chatRun {
		actionLabel = "↵ " + string(action)
		aw = 16 // Fixed width prevents wrapping changes between Send, Steer and Follow up.
	}
	room := max(1, w-aw-4)
	inputHeight := 1
	if v.editor != nil && v.connection != connectionFailed {
		limit := max(1, min(4, h-header-footer-menuHeight-menuHeading-menuGap, h/4))
		if v.editor.Width() != room || v.editor.MaxHeight != limit {
			v.editor.MaxHeight = limit
			v.editor.SetWidth(room)
			v.editor.Model, _ = v.editor.Update(nil)
		}
		hits.actionInput = v.editor.Value()
		if hits.actionInput != "" {
			input = v.editor.View()
			inputHeight = v.editor.Height()
		}
	}
	available := h - header - footer - menuHeight - menuHeading - menuGap - (inputHeight - 1)
	gap := min(2, max(0, available-1), h/8)
	height := max(0, available-gap)
	chatWidth := w
	var document image.Rectangle
	if artifact != nil && height > 0 {
		layout := artifact.measureBody(w, height)
		chatWidth = layout.chat.Dx()
		document = layout.document
		hits.artifact = document.Add(image.Pt(0, header))
	}
	if chatWidth > 0 {
		gutter := roleGutter(chatWidth)
		previous := ""
		for _, line := range transcript(v, max(1, chatWidth-gutter-2), height) {
			rows = append(rows, transcriptRow(line, line.Role != previous, chatWidth, gutter, v.background))
			previous = line.Role
		}
		for len(rows) < header+height {
			rows = append(rows, richBand("", chatWidth, petalText, v.background, false))
		}
	}
	if !document.Empty() {
		panel := artifact.render(document.Dx(), document.Dy(), v.background)
		if chatWidth > 0 {
			panel = lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(rows[header:], "\n"), strings.Repeat(" ", document.Min.X-chatWidth), panel)
		}
		rows = append(rows[:header], strings.Split(panel, "\n")...)
	}
	// Keep the space above the composer clear across both panes.
	for range gap {
		rows = append(rows, richBand("", w, petalText, v.background, false))
	}
	hits.actionKind = action
	if menuHeight > 0 {
		rows = appendCommandMenu(rows, v, hits, menuHeight, menuHeading > 0)
		if menuGap > 0 {
			rows = append(rows, richBand("", w, petalText, v.background, false))
		}
	}
	if paddedInput {
		rows = append(rows, richBand("", w, petalText, surface, false))
	}
	buttonRow := inputHeight / 2
	activeButton := strings.TrimSpace(hits.actionInput) != ""
	if aw > 0 && activeButton {
		hits.action = image.Rect(w-aw, len(rows)+buttonRow, w-2, len(rows)+buttonRow+1)
	}
	hits.question = v.question
	if v.editor != nil && v.connection != connectionFailed && room+4 <= w {
		if cursor := v.editor.Cursor(); cursor != nil {
			cursor.X += 4
			cursor.Y += len(rows)
			if cursor.X < w-aw && cursor.Y >= len(rows) && cursor.Y < len(rows)+inputHeight {
				hits.cursor = cursor
			}
		}
	}
	for i, line := range strings.Split(input, "\n") {
		prefix := "    "
		if i == 0 {
			prefix = "  › "
		}
		button := richBand("", aw, petalText, surface, false)
		if aw > 0 && i == buttonRow {
			fg, bg := petalMuted, surface
			if activeButton {
				fg, bg = petalRose, selectionBand
			}
			pad := (aw - 2 - ansi.StringWidth(actionLabel)) / 2
			button = richBand(strings.Repeat(" ", pad)+actionLabel, aw-2, fg, bg, activeButton) + richBand("", 2, petalText, surface, false)
		}
		rows = append(rows, richBand(prefix+line, w-aw, petalText, surface, false)+button)
	}
	if paddedInput {
		rows = append(rows, richBand("", w, petalText, surface, false), richBand("", w, petalText, v.background, false))
	}
	if h >= 8 {
		hint := " " + chatHelp(v) + " "
		if artifact != nil && document.Empty() {
			hint = " F7 document " + hint
		}
		if v.queued > 0 {
			hint = fmt.Sprintf(" %d pending ", v.queued) + hint
		}
		if v.backlog != nil && v.backlog.browsing {
			hint = fmt.Sprintf(" ↓ %d lines ", v.backlog.limit-v.backlog.top) + hint
		}
		hw := min(w, ansi.StringWidth(hint))
		rows = append(rows, richBand("  "+petalLabel(v.Cwd), w-hw, petalMuted, v.background, false)+richBand(hint, hw, petalText, v.background, false))
	}
	return strings.Join(rows, "\n")
}
