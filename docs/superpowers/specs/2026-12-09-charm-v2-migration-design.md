# Migrate Bubble Tea and Lip Gloss from v1 to v2 — design

Date: 2026-12-09
Size: small change (short design)

## Intent

Bubble Tea `v1.3.11` (PR #25) and Lip Gloss `v1.1.1` (PR #26) exist only to
mark the `github.com/charmbracelet/...` module paths as deprecated. v2 is the
maintained line. Move somafm-player onto it before v1 stops getting fixes.

## Goals

- Run on `charm.land/bubbletea/v2` (v2.3.0) and `charm.land/lipgloss/v2`
  (v2.1.1).
- The app behaves exactly as it does today: same keys, layout, themes,
  visualizer styles and the Ascii fallback.
- `go build ./...`, `go test ./...` and the linters stay green.

## Non-goals

- No v2 features in this PR. Anything worth considering goes into a GitHub
  issue marked as an evaluation (see below).

## Anti-goals

- Visual regressions that the tests can't catch: colours, the reverse-video
  bars, or the border/padding width maths in `visualizer.go`/`view.go`.
- Leaving `termenv` or the old `charmbracelet/bubbletea|lipgloss` paths in
  `go.mod`.

## Constraints

- Both v2 modules declare `go 1.26.0`, so `go.mod` must go from `go 1.25.0`
  to at least 1.26. CI reads the version from `go.mod` (`go-version-file`), so
  it follows automatically.
- Lip Gloss v2 no longer downsamples colours by itself; Bubble Tea v2's
  renderer does. That is why both libraries move in one PR.
- CLAUDE.md gotchas still apply: run `go mod tidy` after the import change,
  and any test that touches the quit path or config must set
  `XDG_CONFIG_HOME`.
- Only a human running `go run .` in a real terminal can verify the TUI.

## Approaches

- **A. One branch, one PR, both libraries together — chosen.** There is never
  a mixed v1/v2 state, it needs one manual terminal check, and the two
  libraries are designed to be used together in v2.
- B. Two PRs, Bubble Tea first and then Lip Gloss. Each review is smaller,
  but the in-between state is unsupported, colour work gets touched twice,
  and it needs two manual checks.
- Ruled out: a compatibility layer wrapping both libraries behind our own
  types. It is too much for about 60 call sites.

## The port (what changes)

| Area | v1 today | v2 |
|---|---|---|
| Imports | `github.com/charmbracelet/{bubbletea,lipgloss}` | `charm.land/{bubbletea,lipgloss}/v2` |
| Keys (`ui/model.go:201`) | `tea.KeyMsg`, `msg.Type == tea.KeyTab` | `tea.KeyPressMsg`, `msg.String()` / `msg.Code` |
| Key test helpers (`ui/model_test.go`) | `tea.KeyMsg{Type: tea.KeyRunes, Runes: ...}` | `tea.KeyPressMsg{Code: r, Text: s}` / `{Code: tea.KeyTab}` |
| View (`ui/view.go:167`) | `View() string` | `View() tea.View` via `tea.NewView(s)`, with `AltScreen = true` |
| Alt screen (`main.go:40`) | `tea.WithAltScreen()` | removed; set on the View |
| Colours (`theme/theme.go`, `gradientColor`, `logoColor`) | `lipgloss.Color` type | `image/color.Color`; `lipgloss.Color(s)` is now a constructor |
| Ascii fallback (`ui/visualizer.go:165`) | `lipgloss.ColorProfile() == termenv.Ascii` | Model stores the profile from `tea.ColorProfileMsg`; compare with `colorprofile.Ascii` |
| Visualizer tests | `lipgloss.SetColorProfile(termenv.X)` | set the profile on the Model / pass it in |
| `go.mod` | `termenv` direct, `go 1.25.0` | `termenv` dropped, `colorprofile` direct, `go 1.26` |

Housekeeping: add a CHANGELOG entry. (#25 and #26 were both merged on 2026-12-09, so the branch starts from v1.3.11 / v1.1.1.)

## Evaluation issues to file (not part of this PR)

Filed as GitHub issues labelled `evaluation`:

1. **#27 Media keys via the kitty keyboard protocol.** v2 exposes
   `tea.KeyMediaPlayPause` and related keys, plus `View.KeyboardEnhancements`.
   In terminals that support it, this might be another route for #11.
2. **#28 Show the now-playing track in the terminal/tab title** via
   `View.WindowTitle`.
3. **#29 Light/dark theme adaptation** via `tea.BackgroundColorMsg` and
   `lipgloss.LightDark`.
4. **#30 Copy the current track to the clipboard** using OSC 52 (`tea.SetClipboard`).
5. **#31 Whether the new cell-based renderer makes the visualizer smoother or
   cheaper** (frame rate and CPU before and after the port).

## Left to the builder

- How exactly the colour profile reaches `renderUpperBar`: a Model field
  passed in, or a package-level value set from `Update`. Prefer passing it in;
  that is easier to test than a global.
- The order of edits and commits within the branch.
