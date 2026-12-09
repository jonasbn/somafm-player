package ui

import (
	"strconv"
	"testing"
	"time"
	"unicode"

	"github.com/charmbracelet/colorprofile"

	tea "charm.land/bubbletea/v2"
	"github.com/jonasbn/somafm-player/internal/channels"
	"github.com/jonasbn/somafm-player/internal/config"
	"github.com/jonasbn/somafm-player/internal/history"
	"github.com/jonasbn/somafm-player/internal/player"
)

func newTestModel() Model {
	chs := []channels.Channel{
		{Title: "Groove Salad"},
		{Title: "Drone Zone"},
	}
	return New(config.DefaultConfig(), chs, player.NewFakePlayer(), history.New(5))
}

func newTestModelWithPlayer(p player.Player) Model {
	chs := []channels.Channel{{Title: "Groove Salad"}, {Title: "Drone Zone"}}
	return New(config.DefaultConfig(), chs, p, history.New(5))
}

// namedKeys maps the key names Update matches on to the events a v2
// terminal sends for them: named keys carry a Code and no Text.
var namedKeys = map[string]tea.KeyPressMsg{
	"enter":  {Code: tea.KeyEnter},
	"tab":    {Code: tea.KeyTab},
	"down":   {Code: tea.KeyDown},
	"up":     {Code: tea.KeyUp},
	"left":   {Code: tea.KeyLeft},
	"right":  {Code: tea.KeyRight},
	"ctrl+c": {Code: 'c', Mod: tea.ModCtrl},
}

// key builds a key press the way a v2 terminal reports it. Named keys come
// from namedKeys; a single printable character carries its unshifted Code
// plus the typed Text, and an upper-case letter also carries ShiftedCode and
// ModShift, as the decoder sets them. Any other multi-character name panics,
// so a test can't pass by matching Text by coincidence.
func key(s string) tea.KeyPressMsg {
	if k, ok := namedKeys[s]; ok {
		return k
	}
	r := []rune(s)
	if len(r) != 1 {
		panic("key: unknown named key " + strconv.Quote(s) + "; add it to namedKeys")
	}
	k := tea.KeyPressMsg{Code: unicode.ToLower(r[0]), Text: s}
	if unicode.IsUpper(r[0]) {
		k.ShiftedCode = r[0]
		k.Mod = tea.ModShift
	}
	return k
}

func historyEntry(title, artist, channel string) history.Entry {
	return history.Entry{Title: title, Artist: artist, Channel: channel}
}

func TestUpdate_QuitsOnQ(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := newTestModel()
	_, cmd := m.Update(key("q"))
	if cmd == nil || cmd().(tea.QuitMsg) != (tea.QuitMsg{}) {
		t.Fatal("expected q to produce tea.Quit")
	}
}

func TestNew_DefaultsChannelsFilterToAllWhenNoBookmarks(t *testing.T) {
	m := newTestModel() // config.DefaultConfig() has no BookmarkedChannels
	if m.channelsFilter != filterAll {
		t.Fatalf("channelsFilter = %v, want filterAll when no bookmarks exist", m.channelsFilter)
	}
}

func TestNew_DefaultsChannelsFilterToBookmarkedWhenBookmarksExist(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.BookmarkedChannels = []string{"Groove Salad"}
	chs := []channels.Channel{{Title: "Groove Salad"}, {Title: "Drone Zone"}}

	m := New(cfg, chs, player.NewFakePlayer(), history.New(5))

	if m.channelsFilter != filterBookmarked {
		t.Fatalf("channelsFilter = %v, want filterBookmarked when bookmarks exist", m.channelsFilter)
	}
}

func TestNew_DefaultsWidthTo80(t *testing.T) {
	m := newTestModel()
	if m.width != defaultWidth {
		t.Fatalf("width = %d, want default %d", m.width, defaultWidth)
	}
}

func TestUpdate_WindowSizeMsgStoresWidth(t *testing.T) {
	m := newTestModel()
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(Model)
	if m.width != 120 {
		t.Fatalf("width = %d after WindowSizeMsg, want 120", m.width)
	}
}

func TestUpdate_TabCyclesThroughThreeFocusAreas(t *testing.T) {
	m := newTestModel()
	if m.focus != focusNowPlaying {
		t.Fatalf("initial focus = %v, want focusNowPlaying", m.focus)
	}

	next, _ := m.Update(key("tab"))
	m = next.(Model)
	if m.focus != focusChannels {
		t.Fatalf("focus after tab = %v, want focusChannels", m.focus)
	}

	next, _ = m.Update(key("tab"))
	m = next.(Model)
	if m.focus != focusTunes {
		t.Fatalf("focus after second tab = %v, want focusTunes", m.focus)
	}

	next, _ = m.Update(key("tab"))
	m = next.(Model)
	if m.focus != focusNowPlaying {
		t.Fatalf("focus after third tab = %v, want focusNowPlaying", m.focus)
	}
}

func TestUpdate_JKNoOpWhenNowPlayingFocused(t *testing.T) {
	m := newTestModel() // default focus = focusNowPlaying

	next, _ := m.Update(key("j"))
	m = next.(Model)
	if m.channelSelected != 0 || m.tuneSelected != 0 {
		t.Fatalf("channelSelected=%d tuneSelected=%d after j with NowPlaying focused, want both 0", m.channelSelected, m.tuneSelected)
	}
}

func TestUpdate_JKMovesChannelSelectionWithinBounds(t *testing.T) {
	m := newTestModel()
	m.focus = focusChannels // filterAll by default -> 2 channels

	next, _ := m.Update(key("j"))
	m = next.(Model)
	if m.channelSelected != 1 {
		t.Fatalf("channelSelected = %d after j, want 1", m.channelSelected)
	}

	next, _ = m.Update(key("j")) // already at last item, should not overflow
	m = next.(Model)
	if m.channelSelected != 1 {
		t.Fatalf("channelSelected = %d after second j at bottom, want clamped at 1", m.channelSelected)
	}

	next, _ = m.Update(key("k"))
	m = next.(Model)
	if m.channelSelected != 0 {
		t.Fatalf("channelSelected = %d after k, want 0", m.channelSelected)
	}
}

func TestUpdate_JKMovesTuneSelectionWithinBounds(t *testing.T) {
	m := newTestModel()
	m.focus = focusTunes
	m.hist.Add(historyEntry("Song A", "Artist A", "Groove Salad"))
	m.hist.Add(historyEntry("Song B", "Artist B", "Drone Zone"))

	next, _ := m.Update(key("j"))
	m = next.(Model)
	if m.tuneSelected != 1 {
		t.Fatalf("tuneSelected = %d after j, want 1", m.tuneSelected)
	}

	next, _ = m.Update(key("k"))
	m = next.(Model)
	if m.tuneSelected != 0 {
		t.Fatalf("tuneSelected = %d after k, want 0", m.tuneSelected)
	}
}

func TestUpdate_AKeyTogglesChannelsFilterAndResetsSelection(t *testing.T) {
	m := newTestModel() // no bookmarks => default filterAll
	m.channelSelected = 1

	next, _ := m.Update(key("a"))
	m = next.(Model)
	if m.channelsFilter != filterBookmarked || m.channelSelected != 0 {
		t.Fatalf("after a: channelsFilter=%v channelSelected=%d, want filterBookmarked/0", m.channelsFilter, m.channelSelected)
	}

	next, _ = m.Update(key("a"))
	m = next.(Model)
	if m.channelsFilter != filterAll {
		t.Fatalf("after second a: channelsFilter=%v, want filterAll", m.channelsFilter)
	}
}

func TestUpdate_HAndSKeysSetTunesModeAndResetSelection(t *testing.T) {
	m := newTestModel()
	m.tuneSelected = 1

	next, _ := m.Update(key("s"))
	m = next.(Model)
	if m.tunesMode != tunesBookmarked || m.tuneSelected != 0 {
		t.Fatalf("after s: tunesMode=%v tuneSelected=%d, want tunesBookmarked/0", m.tunesMode, m.tuneSelected)
	}

	m.tuneSelected = 1
	next, _ = m.Update(key("H"))
	m = next.(Model)
	if m.tunesMode != tunesHistory || m.tuneSelected != 0 {
		t.Fatalf("after H: tunesMode=%v tuneSelected=%d, want tunesHistory/0", m.tunesMode, m.tuneSelected)
	}
}

func TestUpdate_VisualizerTickMsgReschedulesWhenEnabled(t *testing.T) {
	m := newTestModel()
	m.cfg.VisualizerEnabled = true

	_, cmd := m.Update(visualizerTickMsg(time.Now()))
	if cmd == nil {
		t.Fatal("expected a reschedule cmd when visualizer is enabled")
	}
}

func TestUpdate_VisualizerTickMsgNoOpAndNoRescheduleWhenDisabled(t *testing.T) {
	m := newTestModel()
	m.cfg.VisualizerEnabled = false
	m.bands = []float64{0.5}

	next, cmd := m.Update(visualizerTickMsg(time.Now()))
	m = next.(Model)

	if len(m.bands) != 1 {
		t.Fatalf("bands = %v, want unchanged when disabled", m.bands)
	}
	if cmd != nil {
		t.Fatal("expected no reschedule cmd when visualizer is disabled")
	}
}

func TestInit_SchedulesVisualizerTickWhenEnabledInConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.VisualizerEnabled = true
	m := New(cfg, nil, player.NewFakePlayer(), history.New(5))

	batch, ok := m.Init()().(tea.BatchMsg)
	if !ok {
		t.Fatalf("Init()() = %T, want tea.BatchMsg", m.Init()())
	}
	if len(batch) != 3 {
		t.Fatalf("len(batch) = %d, want 3 (waitForPlayerMsg, tickCmd, visualizerTickCmd)", len(batch))
	}
}

func TestInit_DoesNotScheduleVisualizerTickWhenDisabled(t *testing.T) {
	m := newTestModel() // VisualizerEnabled=false by default

	batch, ok := m.Init()().(tea.BatchMsg)
	if !ok {
		t.Fatalf("Init()() = %T, want tea.BatchMsg", m.Init()())
	}
	if len(batch) != 2 {
		t.Fatalf("len(batch) = %d, want 2 (waitForPlayerMsg, tickCmd)", len(batch))
	}
}

func TestNew_SyncsSavedVolumeAndMuteIntoPlayer(t *testing.T) {
	fp := player.NewFakePlayer()
	cfg := config.DefaultConfig()
	cfg.Volume = 20
	cfg.Muted = true

	_ = New(cfg, nil, fp, history.New(5))

	if got := fp.Volume(); got != 20 {
		t.Fatalf("player volume after New() = %d, want 20 (from saved config)", got)
	}
	if !fp.Muted() {
		t.Fatal("player muted after New() = false, want true (from saved config)")
	}
}

func TestNew_SelectsLastChannelInChannelsBox(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.LastChannel = "Drone Zone" // index 1 in the list below, not the first entry
	chs := []channels.Channel{{Title: "Groove Salad"}, {Title: "Drone Zone"}}

	m := New(cfg, chs, player.NewFakePlayer(), history.New(5))

	if m.channelSelected != 1 {
		t.Fatalf("channelSelected = %d, want 1 (index of LastChannel)", m.channelSelected)
	}
	ch, ok := m.selectedChannel()
	if !ok || ch.Title != "Drone Zone" {
		t.Fatalf("selectedChannel() = (%+v, %v), want Drone Zone", ch, ok)
	}
}

func TestNew_SelectsLastChannelWithinBookmarkedFilter(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.BookmarkedChannels = []string{"Groove Salad", "Drone Zone"} // -> filterBookmarked
	cfg.LastChannel = "Drone Zone"                                  // index 1 within the bookmarked list
	chs := []channels.Channel{{Title: "Groove Salad"}, {Title: "Drone Zone"}}

	m := New(cfg, chs, player.NewFakePlayer(), history.New(5))

	if m.channelSelected != 1 {
		t.Fatalf("channelSelected = %d, want 1 (index of LastChannel in bookmarked list)", m.channelSelected)
	}
	ch, ok := m.selectedChannel()
	if !ok || ch.Title != "Drone Zone" {
		t.Fatalf("selectedChannel() = (%+v, %v), want Drone Zone", ch, ok)
	}
}

func TestNew_DefaultsSelectionToZeroWhenLastChannelUnknown(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.LastChannel = "Nonexistent Channel"
	chs := []channels.Channel{{Title: "Groove Salad"}, {Title: "Drone Zone"}}

	m := New(cfg, chs, player.NewFakePlayer(), history.New(5))

	if m.channelSelected != 0 {
		t.Fatalf("channelSelected = %d, want 0 when LastChannel is not in the list", m.channelSelected)
	}
}

func TestUpdate_ColorProfileMsgSetsNoColor(t *testing.T) {
	for _, tc := range []struct {
		p    colorprofile.Profile
		want bool
	}{
		{colorprofile.NoTTY, true},
		{colorprofile.ASCII, true},
		{colorprofile.ANSI, false},
		{colorprofile.ANSI256, false},
		{colorprofile.TrueColor, false},
	} {
		m := newTestModel()
		next, _ := m.Update(tea.ColorProfileMsg{Profile: tc.p})
		if got := next.(Model).noColor; got != tc.want {
			t.Errorf("profile %v: noColor = %v, want %v", tc.p, got, tc.want)
		}
	}
}

func TestNew_DefaultsToColor(t *testing.T) {
	if newTestModel().noColor {
		t.Fatal("noColor should be false before any ColorProfileMsg")
	}
}

func TestKeyHelper_BuildsNamedKeysAsCodes(t *testing.T) {
	for _, tc := range []struct {
		name string
		want tea.KeyPressMsg
	}{
		{"down", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"up", tea.KeyPressMsg{Code: tea.KeyUp}},
		{"left", tea.KeyPressMsg{Code: tea.KeyLeft}},
		{"right", tea.KeyPressMsg{Code: tea.KeyRight}},
		{"ctrl+c", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
		{"H", tea.KeyPressMsg{Code: 'h', ShiftedCode: 'H', Mod: tea.ModShift, Text: "H"}},
	} {
		got := key(tc.name)
		if got != tc.want {
			t.Errorf("key(%q) = %#v, want %#v", tc.name, got, tc.want)
		}
		if got.String() != tc.name {
			t.Errorf("key(%q).String() = %q, want %q", tc.name, got.String(), tc.name)
		}
	}
}

func TestKeyHelper_PanicsOnUnknownName(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("key(\"pgdown\") should panic: unknown named keys must be mapped explicitly")
		}
	}()
	key("pgdown")
}

func TestUpdate_ArrowKeysMoveChannelSelection(t *testing.T) {
	m := newTestModel()
	m.focus = focusChannels

	next, _ := m.Update(key("down"))
	m = next.(Model)
	if m.channelSelected != 1 {
		t.Fatalf("channelSelected = %d after down, want 1", m.channelSelected)
	}

	next, _ = m.Update(key("up"))
	m = next.(Model)
	if m.channelSelected != 0 {
		t.Fatalf("channelSelected = %d after up, want 0", m.channelSelected)
	}
}

func TestUpdate_ArrowKeysAdjustVolume(t *testing.T) {
	m := newTestModel()
	m.cfg.Volume = 50

	next, _ := m.Update(key("right"))
	m = next.(Model)
	if m.cfg.Volume != 55 {
		t.Fatalf("volume after right = %d, want 55", m.cfg.Volume)
	}

	next, _ = m.Update(key("left"))
	m = next.(Model)
	if m.cfg.Volume != 50 {
		t.Fatalf("volume after left = %d, want 50", m.cfg.Volume)
	}
}

func TestUpdate_QuitsOnCtrlC(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := newTestModel()
	_, cmd := m.Update(key("ctrl+c"))
	if cmd == nil || cmd().(tea.QuitMsg) != (tea.QuitMsg{}) {
		t.Fatal("expected ctrl+c to produce tea.Quit")
	}
}
