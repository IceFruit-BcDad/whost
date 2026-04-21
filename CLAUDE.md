# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test

Requires Go 1.25+.

```sh
go build -o whost.exe                    # build
go test ./...                            # run all tests
go test ./internal/hosts -run TestParseRoundTrip -v   # single test
```

`version`/`commit`/`date` in `cmd/root.go` are wired for `-ldflags` injection at build time.

## Dry-run / testing without UAC

Setting `--hosts <path>` or `WHOST_HOSTS_PATH` **disables the elevation check** (see `cmd/root.go:155` `ensureElevated`). Tests and local experimentation should always point at a temp file — otherwise write commands will pop UAC. Backup tests use `WHOST_BACKUP_DIR`.

## Architecture

### Elevation handoff (Windows) — `internal/elevate/`

This is the most subtle part of the codebase. Write commands must run elevated, but elevated children **cannot inherit stdio** from an unelevated parent. The design:

1. Unelevated parent calls `elevate.Relaunch()` → `ShellExecuteEx` with verb `runas`.
2. Parent injects `--elevated-result <path>` into child argv. `cmd/root.go:89` `filterElevatedFlag` strips this flag from `os.Args` **before** cobra parses (cobra doesn't know about it).
3. Child runs hidden, writes `{stdout, stderr, exit_code}` as JSON to the handoff path in `%ProgramData%\whost\`, then exits.
4. Parent reads the JSON, replays output to its real stdout/stderr, and exits with the child's code.

Because of this, **all cmd output must go through `cmd.Printf`/`cmd.Errf`** (buffered `outBuf`/`errBuf`), never directly to `os.Stdout`. `confirm()` in `cmd/root.go:177` is the documented exception — prompts bypass the buffer since they must be visible immediately.

The `edit` command is a **special case**: TUI needs a real console, so it uses `elevate.RelaunchWith(Options{Interactive: true})` which shows the window and skips the result-file handoff (see `cmd/edit.go:22`).

Non-Windows builds have a stub `internal/elevate/elevate_other.go` (`IsElevated() → true`) so the tree compiles cross-platform for tests.

### Hosts file round-trip contract — `internal/hosts/`

The parser's core invariant: **untouched lines round-trip byte-for-byte**. This is why `Line` stores the original `raw` string and the writer uses it verbatim unless the struct has been mutated.

- `parser.go` preserves BOM and detects dominant line ending (CRLF vs LF) at parse time.
- `Entry.Invalidate()` clears the cached raw — **call this after mutating any Entry field**, or the writer will re-emit the stale original.
- A `#`-prefixed line only becomes a disabled `Entry` if the rest parses as `IP host...`; otherwise it's a `CommentLine` (see the `# TODO 127.0.0.1 example.com` test case).
- `WriteFile` is atomic: temp file in the same dir, then rename.

### Command flow (read vs. write)

- **Read commands** (`list`, `search`, `backup list`): parse, format via `internal/ui`, done.
- **Write commands** (`add`, `rm`, `enable`, `disable`, `backup restore`, `edit`): `ensureElevated()` → `loadFile()` → mutate → `saveFile()` (which snapshots via `backup.Snapshot` unless `--no-backup`, then rotates to `DefaultKeep=10`, then atomic write).

Every new write command must call `ensureElevated()` first and use `saveFile()` (not a direct `WriteFile`) to preserve the backup-before-write invariant.

## Adding a new subcommand

1. Create `cmd/<name>.go` with a `cobra.Command` and register it in `init()` via `rootCmd.AddCommand(...)`.
2. For reads: `loadFile()` → print via `cmd.Printf` or `ui.PrintEntries`.
3. For writes: `ensureElevated()` → `loadFile()` → mutate on `*hosts.File` (add a method in `internal/hosts/mutate.go` if needed) → `saveFile(f)` → report backup path.
4. Respect `flagJSON` for machine-readable output; respect `flagQuiet`/`flagYes` where relevant.
