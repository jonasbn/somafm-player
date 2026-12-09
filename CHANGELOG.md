# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.7.0] - 2026-12-09

### Changed

- Migrated the TUI to Bubble Tea v2 and Lip Gloss v2 (`charm.land` module
  paths); apart from the `NO_COLOR` change below, no user-visible changes
  intended. Requires Go 1.26 to build.
  ([#32](https://github.com/jonasbn/somafm-player/pull/32))
- `NO_COLOR` must now be a true value such as `1` or `true` to disable
  colour (previously any non-empty value worked), and `CLICOLOR=0` no longer
  disables colour. This follows the colour detection in the new libraries.

### Removed

- Direct dependency on `github.com/muesli/termenv`.

## [0.6.0] - 2026-10-28

### Added

- `visualizerStyle` setting in `config.json` to choose how the visualizer
  draws the lower, mirrored half of its bars: `reverse` (default),
  `classic` (`▔`/`▀`/`█` only, works with transparent terminal
  backgrounds) or `legacy` (the Unicode 13 "Symbols for Legacy Computing"
  characters). ([#19](https://github.com/jonasbn/somafm-player/pull/19))
- `scripts/check-visualizer-glyphs.sh`, which renders a sample of each
  visualizer style so you can see which one your terminal and font draw
  correctly. Honors `NO_COLOR`.
- README section on visualizer fonts and terminals, with guidance on
  choosing a style.

### Fixed

- The lower half of the visualizer rendered blank or as boxes with fonts
  that lack the Unicode 13 "Symbols for Legacy Computing" characters, such
  as JetBrains Mono (including the Nerd Font build). The default style now
  uses only standard Block Elements characters, drawn in reverse video.
- A `config.json` missing some keys (e.g. written by hand) loaded those
  settings as zero values, so a file with only the visualizer settings
  started at volume 0 with no theme. Missing keys now keep their defaults.

## [0.5.1] - 2026-08-27

### Fixed

- On startup the Channels box now highlights the channel that auto-resumes
  (`lastChannel`) instead of always defaulting to the first entry, so the
  selection and the stream that starts playing no longer disagree. The
  highlighted index is resolved within the active list (all channels or the
  bookmarked filter) and falls back to the first entry when `lastChannel`
  is unset or missing. ([#12](https://github.com/jonasbn/somafm-player/issues/12))

## [0.5.0] - 2026-08-24

### Changed

- History now records the currently playing track the moment it starts
  (on connect or track change) instead of only once it's replaced by the
  next track. The current tune shows up in the History tab immediately and
  can be bookmarked right away, and it's no longer lost if you quit or
  switch channels before the next track plays.

## [0.4.1] - 2026-07-15

### Fixed

- CI `lint` job no longer crashes on startup: `golangci-lint`'s prebuilt
  binary lagged behind the module's declared Go version, so it now builds
  from source with the toolchain already provisioned for the job, and
  `go.mod`'s `go` directive was retidied to the version actually required
  by dependencies.
- Addressed unchecked-error-return (`errcheck`) findings surfaced now that
  lint runs to completion: stream/response/oto `Close()` calls and test
  `Write()` calls now explicitly discard their errors.

## [0.4.0] - 2026-07-15

### Added

- CI workflow (`pr-main-build-test-lint`) running build, test, and lint on
  pull requests and pushes to main.
- Scheduled `zizmor` workflow lint check on main.
- GoReleaser configuration and `tag-release-goreleaser` workflow, building and
  publishing darwin amd64/arm64 release binaries on tag push.
- Dependabot configuration for Go modules and GitHub Actions.
- Installation instructions in the README, including a Gatekeeper workaround
  for unsigned macOS release binaries.

## [0.3.2] - 2026-07-15

### Fixed

- Screen is now cleared via the alt-screen buffer before drawing the TUI, so no
  leftover terminal artifacts show through on start.

## [0.3.1] - 2026-07-15

### Added

- ASCII logo banner rendered above Now Playing, with channel-aware artwork lookup.
- Visualizer moved beside Now Playing and redrawn as a 4-row mirrored waveform,
  with a stacked fallback layout for narrow terminals.
- README rewritten as a feature/usage front page, including a VHS demo recording.
- LICENSE file added.

### Fixed

- Visualizer bar width now accounts for the panel's padding budget.
- Visualizer glyphs are top-anchored so the waveform actually mirrors correctly.
- A truncated line in the default ASCII art was restored, with a regression test added.
- Spectrum bands that never receive an FFT bin are now interpolated instead of
  rendering blank.

## [0.3.0] - 2026-07-13

### Added

- Live equalizer/spectrum visualizer: FFT analysis pipeline with non-blocking
  PCM fan-out, plus DSP helpers for windowing, bucketing, and decay.
- Opt-in `VisualizerEnabled` config setting and a `v` key to toggle it at runtime.
- "Hot" gradient color theme for the equalizer bars.
- Equalizer box rendered in the layout when the visualizer is enabled.

### Fixed

- `resampleBands` guarded against a panic on negative bar counts.
- `bucketMagnitudes` reverted to averaging all bins per bucket, matching the
  intended behavior.

## [0.2.0] - 2026-07-13

### Changed

- Channels and Tunes are now rendered as separate, side-by-side boxes with
  independent focus/navigation state, replacing the earlier combined panel.
- Bookmark handling now branches on the active channels/tunes focus state.

## [0.1.0] - 2026-07-13

Initial tagged release: a working terminal player for SomaFM stations.

### Added

- Bubble Tea TUI scaffold with quit handling.
- Config load/save at the XDG config path, with auto-resume of the last played channel.
- Six-theme color palette with a cycling key.
- SomaFM channel list fetching (`channels.json`), `.pls` playlist resolution,
  and bitrate parsing.
- Real audio playback pipeline (shoutcast + go-mp3 + oto) with reconnect backoff.
- Volume adjustment and mute toggle keys.
- Context-sensitive bookmarking for channels and tunes, with tune deduplication.
- Session-only track history ring buffer.
- Elapsed track time and session time display.
- Now Playing and list panels rendered with theme styling.
- `r` key to retry the channel list fetch after a failure.
- Usage and keybindings section in the docs.

### Fixed

- Silenced the `shoutcast` library's stderr logging, which was corrupting the TUI.
- Made `shoutcast.Open` cancellable and checked the context after a successful open.
- Clamped volume in `renderVolumeBar` to prevent a panic on out-of-range config values.
- Carried over an odd trailing byte across `volumeReader` reads.
- Returned a defensive copy from `History.Entries()` to prevent a slice-leak.
- Synced saved volume/mute settings into the player at construction time.
- Set `PlayedAt` when recording history entries.
- Tidied `go.mod` to correctly mark direct dependencies (bubbletea, lipgloss).
- Isolated `TestUpdate_QuitsOnQ` from the real user config directory.

[0.7.0]: https://github.com/jonasbn/somafm-player/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/jonasbn/somafm-player/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/jonasbn/somafm-player/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/jonasbn/somafm-player/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/jonasbn/somafm-player/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/jonasbn/somafm-player/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/jonasbn/somafm-player/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/jonasbn/somafm-player/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/jonasbn/somafm-player/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/jonasbn/somafm-player/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/jonasbn/somafm-player/releases/tag/v0.1.0
