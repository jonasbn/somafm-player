package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jonasbn/somafm-player/internal/bookmarks"
	"github.com/jonasbn/somafm-player/internal/theme"
)

// decorationPerBox accounts for the rounded border (1 col each side) plus
// Padding(0, 1) (1 col each side) that borderStyle applies to every box.
const decorationPerBox = 4

func borderStyle(t theme.Theme, focused bool) lipgloss.Style {
	color := t.Border
	if focused {
		color = t.Accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		Padding(0, 1)
}

// borderWidth is the rounded border's total horizontal size (1 col each side).
const borderWidth = 2

// sizedBox returns borderStyle sized so its content plus padding spans width
// columns and the border sits outside that, as in Lip Gloss v1. Lip Gloss v2's
// Style.Width includes the border, so the border is added back here.
func sizedBox(t theme.Theme, focused bool, width int) lipgloss.Style {
	return borderStyle(t, focused).Width(width + borderWidth)
}

func (m Model) renderNowPlaying(t theme.Theme) string {
	title := m.nowPlaying.title
	if title == "" {
		title = "(nothing playing — press enter on a channel)"
	} else if !m.nowPlaying.connected {
		title = "Reconnecting… (was: " + title + ")"
	}

	line1 := fmt.Sprintf("♪ %s", title)
	if m.nowPlaying.artist != "" {
		line1 += " — " + m.nowPlaying.artist
	}

	line2 := fmt.Sprintf("Channel: %s", m.nowPlaying.channel)
	if m.nowPlaying.bitrate > 0 {
		line2 += fmt.Sprintf("   •   %dk %s", m.nowPlaying.bitrate, m.nowPlaying.codec)
	}

	line3 := fmt.Sprintf("Elapsed: %s   Session: %s", m.nowPlaying.elapsed, m.session)
	line4 := m.renderVolumeBar()

	body := strings.Join([]string{line1, line2, line3, line4}, "\n")
	return borderStyle(t, m.focus == focusNowPlaying).Render(body)
}

func (m Model) renderVolumeBar() string {
	vol := clampVolume(m.cfg.Volume)
	filled := vol / 10
	bar := strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
	label := fmt.Sprintf("Vol: %s %d%%", bar, vol)
	if m.cfg.Muted {
		label += " (muted)"
	}
	return label
}

func (m Model) channelsHeader() string {
	label := "All"
	if m.channelsFilter == filterBookmarked {
		label = "Bookmarked"
	}
	return fmt.Sprintf("Channels ▸ [%s]  (a) all/bookmarked  (j/k) move", label)
}

func (m Model) channelsLines() []string {
	if m.channelsFilter == filterAll {
		lines := make([]string, len(m.channels))
		for i, ch := range m.channels {
			mark := "  "
			if bookmarks.IsChannelBookmarked(m.cfg, ch.Title) {
				mark = "★ "
			}
			lines[i] = fmt.Sprintf("%s%-24s %s", mark, ch.Title, ch.Genre)
		}
		return lines
	}
	lines := make([]string, len(m.cfg.BookmarkedChannels))
	copy(lines, m.cfg.BookmarkedChannels)
	return lines
}

func (m Model) tunesHeader() string {
	label := "History"
	if m.tunesMode == tunesBookmarked {
		label = "Bookmarked"
	}
	return fmt.Sprintf("Tunes ▸ [%s]  (H/s) history/bookmarked  (j/k) move", label)
}

func (m Model) tunesLines() []string {
	if m.tunesMode == tunesHistory {
		entries := m.hist.Entries()
		lines := make([]string, len(entries))
		for i, e := range entries {
			lines[i] = fmt.Sprintf("%s — %s (%s) @ %s", e.Title, e.Artist, e.Channel, e.PlayedAt.Format("15:04:05"))
		}
		return lines
	}
	lines := make([]string, len(m.cfg.BookmarkedTunes))
	for i, tu := range m.cfg.BookmarkedTunes {
		lines[i] = fmt.Sprintf("%s — %s (%s)", tu.Title, tu.Artist, tu.Channel)
	}
	return lines
}

func renderBox(t theme.Theme, focused bool, width int, header string, lines []string, selected int) string {
	rendered := make([]string, 0, len(lines)+1)
	rendered = append(rendered, header)
	if len(lines) == 0 {
		rendered = append(rendered, "(empty)")
	}
	for i, line := range lines {
		prefix := "  "
		if i == selected {
			prefix = "> "
		}
		rendered = append(rendered, prefix+line)
	}
	return sizedBox(t, focused, width).Render(strings.Join(rendered, "\n"))
}

func (m Model) renderChannelsBox(t theme.Theme, width int) string {
	return renderBox(t, m.focus == focusChannels, width, m.channelsHeader(), m.channelsLines(), m.channelSelected)
}

func (m Model) renderTunesBox(t theme.Theme, width int) string {
	return renderBox(t, m.focus == focusTunes, width, m.tunesHeader(), m.tunesLines(), m.tuneSelected)
}

// boxWidth splits the terminal width evenly between the two side-by-side
// list boxes, minus each box's border/padding decoration. Falls back to
// defaultWidth before the first tea.WindowSizeMsg arrives.
func (m Model) boxWidth() int {
	w := m.width
	if w <= 0 {
		w = defaultWidth
	}
	usable := w - 2*decorationPerBox
	if usable < 2 {
		usable = 2
	}
	return usable / 2
}

// fullBoxWidth returns the available width for a single full-width box
// (unlike boxWidth, which splits the width between two side-by-side
// boxes). Falls back to defaultWidth before the first tea.WindowSizeMsg.
func (m Model) fullBoxWidth() int {
	w := m.width
	if w <= 0 {
		w = defaultWidth
	}
	usable := w - decorationPerBox
	if usable < 2 {
		usable = 2
	}
	return usable
}

// View wraps the rendered frame in a tea.View. The alt screen stays on even
// for the empty quitting frame, so the program leaves it cleanly on exit.
func (m Model) View() tea.View {
	content := ""
	if !m.quitting {
		content = keepLastLines(m.render(), m.height)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

// keepLastLines trims s to its last n lines when it has more, so a frame
// taller than the terminal loses its top (logo) rather than its bottom
// (errors and key hints): Bubble Tea v1 did this itself, v2 in alt-screen
// mode keeps the top instead. n <= 0 means the height is unknown.
func keepLastLines(s string, n int) string {
	if n <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

// render builds the full frame as a string.
func (m Model) render() string {
	t := theme.Get(m.cfg.Theme)

	width := m.boxWidth()
	lists := lipgloss.JoinHorizontal(lipgloss.Top, m.renderChannelsBox(t, width), m.renderTunesBox(t, width))

	sections := []string{m.renderLogo(t), m.renderNowPlayingRow(t), lists}

	footer := fmt.Sprintf("[Theme: %s]  tab focus · j/k move · enter play · b bookmark · a all/bookmarked · H/s tunes · +/- vol · m mute · t theme · v visualizer · r retry channels · q quit", t.Name)
	if m.errMsg != "" {
		footer = "Error: " + m.errMsg + "\n" + footer
	}
	sections = append(sections, footer)

	return strings.Join(sections, "\n")
}

// renderNowPlayingRow renders Now Playing alone, or joined with the
// visualizer when enabled. It picks side-by-side (when there's enough
// leftover terminal width after Now Playing's content-sized box) or
// stacked, full-width — today's layout, kept as a fallback so the
// visualizer never gets squeezed down to an unreadable sliver on narrow
// terminals.
func (m Model) renderNowPlayingRow(t theme.Theme) string {
	nowPlaying := m.renderNowPlaying(t)
	if !m.cfg.VisualizerEnabled {
		return nowPlaying
	}

	if leftover, ok := m.sideBySideVisualizerWidth(lipgloss.Width(nowPlaying)); ok {
		return lipgloss.JoinHorizontal(lipgloss.Top, nowPlaying, m.renderVisualizerBox(t, leftover))
	}
	return strings.Join([]string{nowPlaying, m.renderVisualizerBox(t, m.fullBoxWidth())}, "\n")
}

// sideBySideVisualizerWidth returns the content width available for the
// visualizer box if placed beside an already-rendered Now Playing box of
// the given width, and whether that leftover width clears the floor
// needed to still look like a bar chart (minSideBySideVisualizerWidth,
// defined in visualizer.go) rather than a sliver. Below the floor,
// callers should fall back to the stacked layout.
func (m Model) sideBySideVisualizerWidth(nowPlayingWidth int) (width int, ok bool) {
	w := m.width
	if w <= 0 {
		w = defaultWidth
	}
	leftover := w - nowPlayingWidth - decorationPerBox
	return leftover, leftover >= minSideBySideVisualizerWidth
}
