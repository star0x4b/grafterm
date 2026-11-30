# Changelog

## [Unreleased]

### Changed

- Go 1.26 minimum; all dependencies updated (fixes GO-2022-0956, GO-2021-0061, GO-2020-0036 in `gopkg.in/yaml.v2` and GO-2022-0322 in `prometheus/client_golang`).
- `kingpin` moved to `github.com/alecthomas/kingpin/v2`; boolean flags are listed as `--[no-]flag` in help.
- Mocks regenerated with mockery v2.53.8, run via `go run` from `go generate`.
- Dev Docker image and CircleCI moved off Go 1.12 and the retired `gocenter.io` proxy.
- Terminal backend switched from termbox-go (no longer developed) to tcell.

### Added

- Quit with `Ctrl+C` (in addition to `q` and `Esc`).
- Fixed grid widgets can span rows with `gridPos.h`.
- Production Docker image (`docker/prod/Dockerfile`, distroless, non-root, multi-arch) built by `make build-image`.

### Fixed

- Fixed grids accept widgets at `x: 0` / `y: 0` (the left and top edge).
- Gauge colour change no longer copies a termdash `Donut` (and its mutex) over the live widget.

## [0.2.0] - 2019-07-26

### Added

- ARM release builds.
- Add `nullPointMode` series override setting (with `zero` and `connected` strategies).
- Graphite datasource.
- Milliseconds unit conversion.
- Quit grafterm with `Esc` key.
- User defined datasources via flag and/or env var.
- Alias flag to override dashboard datasource ID using user datasource IDs.
- Fallback dashboard referenced datasources to user datasources.

### Fixed

- Gauges that had color thresholds not being show.

## [0.1.0] - 2019-05-13

### Added

- `start` and `end` flags to visualize fixed time range graphs.
- `var` repeatable flag to override dashboard variables.
- Unit formatters for time, RPS, percent and ratios.
- Unit and decimals on the graph widget Y-axis.
- Unit and decimals on the singlestat widget.
- MaxWidth option that sets the horizontal scale of the grid.
- Widget grid fixed mode.
- Widget grid adaptive mode.
- Grid implementation for widgets.
- Dynamic X-axis time labels based on time range and steps.
- Templated queries using variables.
- Const and autointerval variables.
- Color override on graph series based on legend regex.
- Templated legends on graph widget.
- Legend on graph widget.
- Graph widget.
- Single metric gather.
- Metric range gather.
- Allow multiple datasources in the same dashboard.
- Debug flag that will set a verbose logger (will break UI rendering but prints errors and infos).
- Termdash render engine implementation for widgets.
- Singlestat widget.
- Gauge widget.
- Main term application.
- Fake metrics gatherer.

[unreleased]: https://github.com/slok/grafterm/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/slok/grafterm/compare/v0.1.0...0.2.0
[0.1.0]: https://github.com/slok/grafterm/releases/tag/v0.1.0
