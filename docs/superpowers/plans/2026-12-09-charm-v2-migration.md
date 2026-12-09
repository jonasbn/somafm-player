# Bubble Tea and Lip Gloss v2 Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Port somafm-player from `github.com/charmbracelet/{bubbletea,lipgloss}` v1 to `charm.land/{bubbletea,lipgloss}/v2` with no behaviour change.

**Architecture:** First, while still on v1, remove the visualizer's dependency on Lip Gloss's global colour profile so it reads a Model field instead (Task 1). Then do the library swap in one compile-atomic step, because the `ui` package cannot build half on v1 and half on v2 (Task 2). Finish with housekeeping, a manual check and the PR (Task 3).

**Tech Stack:** Go 1.26, `charm.land/bubbletea/v2` v2.3.0, `charm.land/lipgloss/v2` v2.1.1, `github.com/charmbracelet/colorprofile` (comes with v2), golangci-lint (CI).

**Spec:** `docs/superpowers/specs/2026-12-09-charm-v2-migration-design.md`

## Global Constraints

- Like-for-like: same keys, layout, themes, visualizer styles and Ascii fallback. No v2 features; those belong to the evaluation issues #27–#31.
- `go.mod` ends with `go 1.26` (v2 modules declare `go 1.26.0`), with no `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss` or `github.com/muesli/termenv` lines, direct or indirect.
- Run `go mod tidy` after changing imports (CLAUDE.md).
- Any test that hits the quit path or `config.Save`/`config.Load` sets `t.Setenv("XDG_CONFIG_HOME", t.TempDir())` (CLAUDE.md).
- Don't touch `main.go`'s `log.SetOutput(io.Discard)` or the `internal/player`/`internal/spectrum` audio code.
- Trust `go build ./...` and `go test ./...` over IDE diagnostics (CLAUDE.md).
- Work happens on branch `chore/charm-v2-migration` (already created; the design doc is committed there).
- Commit messages follow Conventional Commits and end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. **Terminals without colour (`NO_COLOR`, `TERM=dumb`, output piped).** The lower visualizer half must still use classic `▔`/`▀`/`█` glyphs and never reversed glyphs. v2 reports these as `colorprofile.ASCII` *or* `colorprofile.NoTTY`, and both must fall back. Pinned in Task 2, Step 1 (`TestUpdate_ColorProfileMsgSetsNoColor`).
2. **Before the first `ColorProfileMsg` arrives** (zero value `colorprofile.Unknown`), the visualizer must render normally (reverse style), not fall back. Pinned in Task 2, Step 1.
3. **Enter, Tab and shifted letters (`H`) under v2 key events.** Real v2 events for Enter and Tab carry no `Text`, and `String()` returns `"enter"`/`"tab"`. The test helper must build events the way a terminal does, or the tests pass without proving anything. Pinned in Task 2, Step 1 (`key` helper and `TestUpdate_TabCyclesFocus`).
4. **Quitting leaves a clean screen.** `View()` while quitting must produce empty content (the current behaviour), and the alt screen must stay on for every non-quitting frame. Pinned in Task 2, Step 1 (`TestView_UsesAltScreen`, updated `TestView_EmptyWhenQuitting`).
5. **Width maths with colour escapes.** Lip Gloss v2 `Render` always emits colour escapes, including under `go test`, where v1 produced plain text. Tests that measure width or count spaces must keep using `lipgloss.Width` and escape-safe checks. Covered by the existing view and visualizer tests passing unchanged in Task 2, Step 4. Any test that fails only because of new escapes is fixed by making the test escape-safe, not by changing rendering.

---

### Task 1: Visualizer reads its no-colour fallback from the Model (still on v1)

**Files:**
- Modify: `internal/ui/model.go` (Model struct ~line 51, `New` ~line 74)
- Modify: `internal/ui/visualizer.go:154-170` (`renderUpperBar`) and its two callers at ~244 and ~251
- Test: `internal/ui/visualizer_test.go:198-290`

**Interfaces:**
- Produces: Model field `noColor bool`; `renderUpperBar(style lipgloss.Style, v float64, visualizerStyle string, noColor bool) string`. Task 2 sets `noColor` from `tea.ColorProfileMsg`.

- [ ] **Step 1: Rewrite the profile-dependent tests to set the Model field instead of the global**

Delete the `withColorProfile` helper and its `termenv` import. In the tests:
- `TestRenderVisualizerBox_BelowCenterRowsUseReverseVideo` and `TestRenderVisualizerBox_BelowCenterRowsFollowVisualizerStyle`: set `m.noColor = false` explicitly, and keep their assertions unchanged.
- `TestRenderVisualizerBox_BelowCenterRowsFallBackWithoutColor`: set `m.noColor = true`, and keep its assertions (no `▁▂▃▄▅▆▇` in `lines[3]`; contains one of `▔▀`).

Under v1 `go test`, Lip Gloss's global profile is Ascii, which drops all styling. So the two "reverse" tests also need colour output: keep a single, minimal `lipgloss.SetColorProfile(termenv.TrueColor)` with cleanup in those two tests, with a comment `// v1 only: removed in the v2 port`. This line is temporary.

- [ ] **Step 2: Run the tests and confirm they fail to compile**

Run: `go test ./internal/ui/ -run RenderVisualizerBox`
Expected: FAIL, `m.noColor undefined`.

- [ ] **Step 3: Add `noColor bool` to `Model`, initialise it in `New` from `lipgloss.ColorProfile() == termenv.Ascii`, add the `noColor` parameter to `renderUpperBar` in place of the global check, and pass `m.noColor` from both callers**

Update the `renderUpperBar` doc comment so it says the fallback is driven by the caller's `noColor`.

- [ ] **Step 4: Run the full suite**

Run: `go build ./... && go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/model.go internal/ui/visualizer.go internal/ui/visualizer_test.go
git commit -m "refactor(ui): pass the no-colour visualizer fallback via the Model"
```

---

### Task 2: Swap to Bubble Tea v2 and Lip Gloss v2

**Files:**
- Modify: `go.mod`, `go.sum`
- Modify: `main.go:40`
- Modify: `internal/theme/theme.go`
- Modify: `internal/ui/model.go` (imports, Model field init, `Update` ~196-215)
- Modify: `internal/ui/view.go:167` (`View`)
- Modify: `internal/ui/logo.go:21` (`logoColor`), `internal/ui/visualizer.go:175` (`gradientColor`)
- Modify: imports in `internal/ui/{playback,startup,timers,visualizer_actions}.go`
- Test: `internal/ui/model_test.go`, `internal/ui/view_test.go`, `internal/ui/visualizer_test.go`, plus `internal/theme/theme_test.go` if it compares colours as strings

**Interfaces:**
- Consumes: `Model.noColor`, `renderUpperBar(..., noColor bool)` from Task 1.
- Produces:
  - `func (m Model) View() tea.View`
  - `theme.Theme` colour fields typed `color.Color` (from `image/color`)
  - `logoColor(...) color.Color`
  - `gradientColor(...) color.Color`

- [ ] **Step 1: Port the tests to v2 and add the new ones**

Change the imports in the test files to `tea "charm.land/bubbletea/v2"` and `"charm.land/lipgloss/v2"`. Remove the temporary `SetColorProfile`/`termenv` lines from Task 1.

The `key` helper in `model_test.go` builds events the way a v2 terminal sends them:

```go
func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	}
	r := []rune(s)[0]
	return tea.KeyPressMsg{Code: unicode.ToLower(r), Text: s}
}
```

Replace the three `tea.KeyMsg{Type: tea.KeyTab}` in `TestUpdate_TabCyclesFocus` with `key("tab")`.

Add these tests to `model_test.go`:

```go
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
```

In `view_test.go`, change every `out := m.View()` to `out := m.View().Content`. `TestView_EmptyWhenQuitting` asserts `m.View().Content == ""`. Add:

```go
func TestView_UsesAltScreen(t *testing.T) {
	if !newTestModel().View().AltScreen {
		t.Fatal("View().AltScreen = false, want true")
	}
}
```

- [ ] **Step 2: Run the tests and confirm they fail**

Run: `go test ./internal/ui/`
Expected: FAIL, because the v2 modules are not yet required (missing module or type errors).

- [ ] **Step 3: Port the production code**

- In every `.go` file, switch the imports to `tea "charm.land/bubbletea/v2"` and `"charm.land/lipgloss/v2"`.
- `main.go`: `tea.NewProgram(m)` (drop `tea.WithAltScreen()`).
- `theme.go`: the six colour fields become `color.Color`, and each literal is wrapped as `lipgloss.Color("#2E3440")`. The hex values stay exactly as they are.
- `logoColor` and `gradientColor` return `color.Color`. `gradientColor` keeps `lipgloss.Color(c.Hex())`.
  - The input side currently feeds `t.Muted` etc. to `colorful.Hex(string(...))`. Change it to `colorful.MakeColor(t.Muted)`, which accepts a `color.Color`. If it returns `ok == false`, fall back to `t.Accent` converted the same way.
- `New`: remove the v1 `noColor` initialisation, so it stays `false` until the profile message arrives.
- `Update`:
  - Add `case tea.ColorProfileMsg: m.noColor = msg.Profile == colorprofile.NoTTY || msg.Profile == colorprofile.ASCII; return m, nil`.
  - Change `case tea.KeyMsg` to `case tea.KeyPressMsg`.
  - Fold the separate `msg.Type == tea.KeyTab` switch into the string switch as `case "tab":`.
- `View() tea.View`: build the same string as today, then `v := tea.NewView(s); v.AltScreen = true; return v`. When quitting, return `tea.NewView("")` with `AltScreen` left true, so the program still exits the alt screen cleanly.

- [ ] **Step 4: Tidy the module and run everything**

Run:

```bash
go mod edit -go=1.26
go mod tidy
go build ./... && go vet ./... && go test ./...
golangci-lint run
grep -nE 'charmbracelet/(bubbletea|lipgloss) |muesli/termenv' go.mod || echo "clean"
```

Expected: build, vet, test and lint pass, and the grep prints `clean`.

- [ ] **Step 5: Commit**

```bash
git add go.mod go.sum main.go internal/
git commit -m "build(deps)!: migrate to Bubble Tea v2 and Lip Gloss v2"
```

Commit body: mention `charm.land` paths, Go 1.26, termenv dropped, closes #25 superseded.

---

### Task 3: Changelog, manual check, PR

**Files:**
- Modify: `CHANGELOG.md` (new `## [Unreleased]` section above `## [0.6.0]`)

- [ ] **Step 1: Add the changelog entry**

Under `### Changed`: "Migrated the TUI to Bubble Tea v2 and Lip Gloss v2 (`charm.land` module paths); no user-visible changes intended. Requires Go 1.26 to build." Under `### Removed`: "Direct dependency on `github.com/muesli/termenv`." Commit as `docs: add changelog entry for Charm v2 migration`.

- [ ] **Step 2: Manual verification by Jonas (agents cannot do this; there is no TTY or audio)**

In a real terminal, run `go run .` and check:
- Each theme (`t`).
- Each `visualizerStyle` (`reverse`, `classic`, `legacy` in `config.json`).
- Keys `j`/`k`/arrows, Tab, Enter, `+`/`-`, `m`, `H`, `b`, `v`, `r`, `q`.
- `NO_COLOR=1 go run .`: the lower visualizer half uses classic glyphs.
- After `q`, the terminal is restored with no leftover frame.

- [ ] **Step 3: Push and open the PR**

```bash
git push -u origin chore/charm-v2-migration
gh pr create --title "build(deps)!: migrate to Bubble Tea v2 and Lip Gloss v2" --body "<summary; links spec, evaluation issues #27–#31; 'Supersedes #25'; manual checklist from Step 2; Claude Code footer>"
```

- [ ] **Step 4: Close #25 as superseded**

`gh pr close 25 --comment "Superseded by <new PR URL>: v1.3.11 only deprecates the old module path; we're moving to charm.land/bubbletea/v2."` Run this only after the new PR is opened.
