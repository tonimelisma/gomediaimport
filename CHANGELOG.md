# Changelog

## [v3.0.8] - 2026-11-28

### Changed
- Video metadata is read with videometa v0.3.4 (was v0.2.0), which reads Canon and Panasonic clips and Sony GPS more accurately; the videometa versions before v0.3.3 are retracted.

## [v3.0.6] - 2026-11-28

### Fixed
- A failed `--auto-eject` is an error: it is reported even with `--quiet`, says the files were imported, and the command exits 1 instead of 0.

## [v3.0.5] - 2026-11-28

### Fixed
- A picture with no EXIF/XMP date is dated by its modification time again, instead of 0001-01-01 (which filed it under `0001/01` and named it `00010101_000000` with `rename_by_date_time`). `--verbose` names each file dated by its modification time.

## [v3.0.2] - 2026-11-27

### Added
- Every merge to main publishes a release with `darwin` and `linux` binaries for `amd64` and `arm64`, `SHA256SUMS` and provenance attestations (`gh attestation verify --repo tonimelisma/gomediaimport`).

### Fixed
- The module path is now `github.com/tonimelisma/gomediaimport/v3`, so `go install github.com/tonimelisma/gomediaimport/v3/cmd/gomediaimport@latest` installs the newest release instead of v1.9.0.
- `--version` reports the release version, or the module version Go recorded for `go install ...@vX.Y.Z`, instead of `dev`.

## [v3.0.1] - 2026-11-27

### Security
- `bep/imagemeta` v0.17.3 fixes GO-2026-7009, reachable from image timestamp extraction.
- `mattn/go-isatty` v0.0.22.

### Fixed
- CI runs Go 1.26, which the vulnerability scanner it installs requires; `go.mod` still declares go 1.25.0.

## [v3.0.0] - 2026-06-20

### Breaking Changes
- Removed `skip_thumbnails` and `--skip-thumbnails`. Sony XAVC thumbnail directories are now always excluded from import.
- YAML parsing is now strict. Unknown, misspelled, or removed keys such as `skip_thumbnails` and `checksum_imports` fail with a config error.

### Fixed
- Top-level macOS, Linux, and Windows trash directories are excluded before media classification, preventing trashed JPGs from being restored into the destination library.
- Sony `[PRIVATE/]M4ROOT/THMBNL` JPGs and `CLIP/*.XML` companions no longer accumulate when `delete_originals` is enabled.
- AppleDouble `._*` files are no longer misclassified as media.
- Destination-planning errors now stop the import instead of silently skipping an unnamable file and continuing into source cleanup.
- Help and removable-volume list output now propagate writer failures instead of ignoring them.

### Behavior
- `delete_originals` is the sole source-cleanup control. Excluded artifacts are preserved when false and removed only after planning, copying, and original deletion all succeed when true.
- Source cleanup failures are accumulated, return a non-zero exit status, and prevent automatic ejection.
- Verbose and dry-run output report excluded and planned cleanup targets separately from imported media.

### Testing
- Added coverage for exact trash and Sony path recognition, orphan cleanup, AppleDouble handling, dry-run behavior, cleanup failure aggregation, unsafe target rejection, strict YAML, and removed CLI help.

## [v2.2.1] - 2026-05-26

### Fixed
- Fixed macOS removable volume discovery for SD cards that mount as local `/Volumes/...` device volumes without the `MNT_REMOVABLE` flag.

## [v2.2.0] - 2026-05-26

### Removed
- Removed all post-copy checksum verification functionality, including `checksum_copies`, `--checksum-copies`, `--no-checksum-copies`, and copied-file checksum verification after transfer.
- Removed per-file `Sync()` during copy. Copies still check the written byte count, close the destination file explicitly, and clean up partial files on copy errors.

## [v2.1.0] - 2026-05-26

### Added
- **Label-based removable volume imports**: added `gomediaimport volumes list`, `gomediaimport volumes add LABEL`, and label-keyed `removable_volumes` config. Running `gomediaimport` with configured labels imports every currently mounted removable volume with a saved label, using each label's configured destination or the global default.

## [v2.0.0] - 2026-05-24

### Breaking Changes
- **Single-command CLI**: removed the automatic mount-import command and all related platform integration code, configuration keys, tests, documentation, and extra dependency. Imports now run only when invoked directly with `--source` or `source_directory`.

## [v1.9.0] - 2026-05-24

### Changed
- **Checksum verification now defaults on**: duplicate detection still indexes by size and timestamp first, but matching candidates are now verified with xxHash64 by default. Successful copies are also verified with xxHash64 before their status becomes copied. Set `checksum_duplicates: false` / `--no-checksum-duplicates` or `checksum_copies: false` / `--no-checksum-copies` to opt out.

### Added
- **Resolved config path in help output**: `--help` now shows the platform-specific default config file path computed by `os.UserConfigDir()`.
- **`--no-checksum-duplicates` flag**: added an explicit CLI switch for disabling checksum duplicate verification.
- **Post-copy checksum controls**: added `checksum_copies` config plus `--checksum-copies` / `--no-checksum-copies` CLI flags.

### Fixed
- **Deterministic same-second rename suffixes**: date-time rename imports now sort files by capture time and natural original filename order before assigning names, so rapid-fire media captured in the same second gets `_001`, `_002`, etc. in camera sequence order.

## [v1.8.0] - 2026-04-08

### Features
- **`videometa`-backed video timestamps**: supported MP4/MOV-family containers (`.mp4`, `.mov`, `.m4v`, `.3gp`, `.3g2`) now use `github.com/tonimelisma/videometa v0.2.0` instead of the previous `mvhd`-only parser. This improves timestamp extraction by reading QuickTime-native metadata plus supported vendor metadata routes and preserves timezone-bearing timestamps.
- **Richer internal video metadata**: enumeration now attaches normalized `VideoMetadata` to `FileInfo`, retaining timestamp provenance/fallback reason, codec/config, GPS, camera make/model, and non-fatal decode warnings for future diagnostics and features.

### Behavior
- **Compatibility-first fallback**: unsupported video containers and undecodable supported files still import normally and fall back to filesystem mtime rather than failing enumeration.

### Testing
- **Pinned real-file fixtures**: replaced synthetic `mvhd`-only metadata tests with fixture-backed `videometa` coverage for MP4, MOV, timezone-bearing GPS metadata, provenance precedence, and corrupt-file fallbacks.

## [v1.7.0] - 2026-03-24

### Features
- **Disk space check**: automatically verifies that there is sufficient free space on the destination volume before starting the import copy phase. This safety check is enabled by default. It can be bypassed using `--check-disk-space=false` via CLI, or setting `check_disk_space: false` in the config file.

## [v1.6.0] - 2026-03-22

### Breaking Changes
- **Config file location**: now uses platform-idiomatic paths via `os.UserConfigDir()`: macOS `~/Library/Application Support/gomediaimport/config.yaml`, Linux `~/.config/gomediaimport/config.yaml`. The legacy `~/.gomediaimportrc` path is no longer read.
- **`--auto-eject-macos` renamed to `--auto-eject`**: CLI flag, Go field (`AutoEjectMacOS` → `AutoEject`), and YAML key (`auto_eject_macos` → `auto_eject`) all renamed.

### Features
- **Linux eject support**: `--auto-eject` now works on Linux via `udisksctl unmount` (preferred) or `umount` (fallback). Cross-platform dispatch via `ejectDrive()` → `ejectDriveDarwin()` / `ejectDriveLinux()`.

### Improvements
- **Renamed example config**: `gomediaimportrc` → `config.yaml` with updated header documenting platform paths.

## [v1.5.0] - 2026-03-17

### Features
- **`--quiet` / `-q` flag**: suppresses all non-error stdout output. Stderr warnings/errors always print. Forces `Verbose=false`.

### Bug Fixes
- **`ejectDriveMacOS()` no longer prints to stdout**: removed unconditional `fmt.Printf` calls. All messaging moved to `ejectAfterImport()`, gated by `quiet` flag.
- **`ejectAfterImport()` now returns error**: previously returned void, swallowing eject failures.
- **Permission-denied warning uses stderr**: `enumerateFiles` WalkDir callback now writes "Permission denied" warning to stderr instead of stdout.

### Improvements
- **Reduced mutex scope in `copyFiles` worker loop**: stderr writes and `setFileTimes` warnings no longer hold the mutex.
- **Extracted `printConfig()`**: 10 inline `fmt.Println` calls in `importMedia()` moved to a named function.
- **Moved `copyFile()` to `file_operations.go`**: pure function relocated to where other file operations live.

### Testing
- Added `TestRunQuietSuppressesOutput` — verifies `--quiet` produces no stdout.
- Added `TestPlanDestinations` — direct unit tests for organize-by-date, rename-by-datetime, plain copy, sidecar-follows-parent, orphaned sidecar, and sidecar-delete.
- Added `TestProgressTracker` — tests non-TTY output (no ANSI codes), verbose=false (no output), and finish() in non-TTY mode.

## [v1.4.0] - 2026-03-17

### Bug Fixes
- **`deleteOriginalFiles()` now returns errors**: previously silently swallowed delete failures and always returned nil. Now accumulates errors and returns them via `errors.Join()`, ensuring exit code 1 when files fail to delete.
- **`copyFiles()` returns all errors**: previously only returned the first error, discarding subsequent failures. Now returns all errors via `errors.Join()`.
- **`humanReadableDuration()` handles zero/negative durations**: guard at top returns "0s" for non-positive durations.

### Improvements
- **Eliminated global `args` variable**: `run()` now takes `osArgs []string` parameter; all tests simplified (no save/restore of globals).
- **Extracted `planDestinations()`**: two-pass destination planning pulled out of `importMedia()` into a named function.
- **Extracted `progressTracker` type**: ANSI progress display encapsulated in a dedicated type with atomic size tracking, separated from copy logic.
- **Extracted `printSummary()` and `ejectAfterImport()`**: further decomposition of `importMedia()` for readability.

### Testing
- All `run()` tests now pass `--config` pointing to a temp file, isolating from host `~/.gomediaimportrc`.
- Added `TestDeleteOriginalFilesReturnsError` — verifies error return on delete failure.
- Added `TestHumanReadableDurationEdgeCases` — verifies zero, negative, and sub-second durations.

## [v1.3.0] - 2026-03-17

### Breaking Changes
- **`SourceDir` is now `--source` flag**: the source directory is no longer a positional argument. Use `--source /path/to/source` instead.

## [v1.2.0] - 2026-03-01

### Breaking Changes
- **Go 1.25 required**: minimum Go version bumped from 1.24 to 1.25
- **CR3 format no longer supported for EXIF extraction**: Canon CR3 raw files fall back to filesystem mtime for date extraction (CR3 was never widely tested)

### Improvements
- **Migrate EXIF library from evanoberholster/imagemeta to bep/imagemeta**: the new library is actively maintained (by Hugo's lead developer), supports more formats, and uses a callback-based API with proper EXIF IFD traversal
- **Dependency cleanup**: removed 6 transitive dependencies (zerolog, msgp, pkg/errors, philhofer/fwd, mattn/go-colorable, tinylib/msgp); added only golang.org/x/text

### CI
- Bumped Go version in CI from 1.24 to 1.25
- Bumped staticcheck from v0.6.0 to v0.7.0

## [v1.1.3] - 2026-02-28

### Bug Fixes
- **Fix video filename timezone mismatch**: video files (MP4, MOV, etc.) got UTC-based filenames while images got local-time filenames from EXIF, causing videos to be off by the local timezone offset. For recordings near midnight, this resulted in videos being dated on the wrong day. Removed erroneous `.UTC()` call so video times use local time, matching EXIF image behavior.

## [v1.1.2] - 2026-02-09

### Features
- Added `--version` flag to print version and exit
- Version can be set at build time via `-ldflags "-X main.version=..."`, defaults to `dev`

## [v1.1.1] - 2026-02-09

### Bug Fixes
- **Fix copy error not reported**: `copyFiles()` now accumulates errors when `copyFile()` fails, ensuring non-zero exit code on file copy failures (data integrity bug)

### Testing
- Added `TestCopyFilesAccumulatesCopyError` — verifies `copyFiles()` returns error when a source file is missing
- Added `TestSetFinalDestinationFilenameMultipleCollisions` — verifies `_001`, `_002` suffixes on filename collisions
- Added `TestSetFinalDestinationFilenameNoRename` — verifies original filename preserved when `RenameByDateTime=false`
- Added `TestSetFinalDestinationFilenameDuplicateInBatch` — verifies in-batch duplicate detection marks `StatusPreExisting`
- Added `TestRunBooleanOverrideFalse` — verifies `--verbose=false` CLI overrides `verbose: true` in config
- Added `TestRunCustomConfigPath` — verifies `--config` flag uses a custom YAML file
- Added `TestRunWorkersOverride` — verifies `--workers` CLI flag overrides config file value

### Documentation
- Rewrote README.md: platform-neutral language, added missing CLI flags (`--sidecar-default`, `--workers`), added sidecar file types section, updated examples and How It Works
- Updated CLAUDE.md: added docs update and GitHub release creation to DOD, updated architecture section
- Updated example config file (`gomediaimportrc`): added `sidecar_default`, `sidecars`, and `workers` options
- Removed `ROADMAP.md`

### Maintenance
- Fixed `go fmt` drift in `import_test.go` and `metadata_test.go`
- Upgraded local `golangci-lint` to v2

## [v1.1.0] - 2025-02-08

### Features
- **Multithreaded copying**: concurrent worker pool with `--workers` flag (default 4), size-interleaved job scheduling for balanced load
- **Sidecar file handling**: configurable per-extension actions (copy/delete/ignore) with `sidecar_default` and `sidecars` config keys
- **Video metadata extraction**: EXIF-based creation date for MP4, MOV, M4V, 3GP, and 3G2 files
- **Optional source directory**: source dir can be omitted on CLI when set in YAML config file
- **TTY-aware progress output**: ANSI sticky progress line in terminals, plain output when piped

### Bug Fixes
- **Fix `isDuplicate()` crash**: `os.Stat` errors (e.g. permission denied) caused a nil pointer panic; signature changed to `(bool, error)` with proper error propagation
- **Fix progress bar interleaving**: file copy output no longer interleaves with the progress bar in terminal mode
- **Fix boolean config override**: `--flag=false` on CLI now correctly overrides `true` in config file via `wasFlagProvided()` helper
- **Fix `copyFile` reliability**: explicit `Sync()` + `Close()` error check, partial file cleanup on failure
- **Fix `exists()` error handling**: non-`IsNotExist` errors are now returned instead of silently treated as "not exists"
- **Fix division-by-zero**: guard against zero total size in progress calculation
- **Fix exit codes**: non-zero exit on failure
- **Log warnings to stderr**: checksum and setFileTimes warnings go to stderr, not stdout
- **Validate destination directory**: check that parent of dest dir exists before starting

### Performance
- **xxHash64 checksums**: replaced CRC32 with xxHash64 for faster duplicate detection with better collision resistance
- **O(1) duplicate detection**: `fileSizeTime` index replaces O(n²) scan of previous files

### Refactoring
- Upgraded yaml.v2 to yaml.v3
- Introduced typed `FileStatus` constants
- Use `filepath.WalkDir` (not `Walk`) with symlink skipping
- Eject drive only on successful import, not via defer
- Removed deprecated `ioutil` usage

### Testing
- Added tests for `isNameTakenByPreviousFile` (table-driven)
- Added symlink skipping test for `enumerateFiles`
- Added zero-byte file enumeration and copy test
- Expanded `isDuplicate` tests including stat error propagation
- Added sidecar enumeration tests
- Added actual file copy verification test

### CI / DevOps
- Added `go fmt` check, coverage reporting, and `golangci-lint` to CI
- Set up Dependabot for Go modules and GitHub Actions (weekly)
- Added govulncheck and staticcheck to CI pipeline
- Added CI workflow for Go 1.23 and 1.24

## [v1.0.0] - 2024-01-01

Initial release.
