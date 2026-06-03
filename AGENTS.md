# AGENTS.md

## Project

`gorg` — editor-agnostic GTD note tool in Go. Plain markdown files, SQLite index, fast CLI with optional Bubble Tea TUI.
Module: `github.com/rarrifano/gorg`

## Build & test

```bash
mise run build   # go build -o bin/gorg .   ← binary goes to bin/, NOT ./...
mise run test    # go test ./...
mise run lint    # go vet ./...
mise run run     # go run .  (opens today's note)
```

Run a single package: `go test ./parser/...`
Run verbose: `mise run test-v`

## Architecture

```
gorg/
├── config/    XDG paths, toml config load, editor chain
├── store/     SQLite open/migrate, mtime upsert, task CRUD
├── parser/    .md → tasks + wikilinks, indent-aware scope inheritance
├── index/     walk notes_dir, mtime diff, parser → store, cascade delete
├── query/     GetTasks / GetLog / GetCalData / GetOverdue / GetProjectStats
├── edit/      atomic markdown write-back, drift guard, NOW/DONE transitions
├── render/    table.go (task list), cal.go (agenda list), stats.go (progress bar)
├── tui/       Bubble Tea interactive task picker
└── cmd/       root, tasks, cal, log, sync
```

No `notes/` package. No `new` command. No `gorg edit` subcommand (use `gorg tasks --edit`).

## Notes directory layout

```
$XDG_DATA_HOME/gorg/   (~/.local/share/gorg)
  daily/YYYY-MM-DD.md
  .gorg/index.db        ← SQLite cache, gitignored
$XDG_CONFIG_HOME/gorg/config.toml
```

## Task syntax

```markdown
NOW  Description project-name [started: 2026-06-02T09:00]
TODO Description project-name [scheduled: 2026-06-03] [due: 2026-06-07]
DONE Description project-name [duration: 1h23m] [done: 2026-06-02]
WAIT Description project-name [due: 2026-06-05]

- TODO [[project-x]]          ← scope header (NOT a task; no extra text)
  - TODO child task            ← inherits project-x
  - WAIT blocked [due: ...]    ← inherits project-x

- TODO some task [[project-x]]  ← regular task WITH wikilink
  - TODO child                  ← also inherits project-x (since 2026-06)
```

Key parser rules:
- `NOW|TODO|DONE|WAIT` at line start or as `- STATUS` = task; leading `-` is **optional**
- Scope header: task text is **only** `[[slug]]` → opens inheritance, NOT emitted as a task
- **Regular tasks with inline wikilinks also push their slug onto the scope stack** — children inherit it
- Inherited + explicit links are additive
- `[started:]` written by `MarkNow`; stripped on transition away from NOW
- `[duration: Xh Ym]` + `[done: YYYY-MM-DD]` written by `FinishNow` (NOW→DONE)
- `[done: YYYY-MM-DD]` written on any →DONE; stripped on DONE→other
- All markers stripped from stored `text` field

## SQLite schema

```sql
notes(id, path UNIQUE, title, mtime INTEGER)
tasks(id, note_id FK, status TEXT, text TEXT, scheduled TEXT, due TEXT,
      line_number INTEGER, started_at TEXT, duration TEXT, done_at TEXT)
task_links(task_id FK, slug TEXT)
wikilinks(source_id FK, target TEXT)
```

Cascade deletes on note removal. Idempotent migrations via `ALTER TABLE ADD COLUMN` (errors silently ignored).

## Key invariants

- `TaskInput` struct used for `store.InsertTask` (not positional args)
- `Filter` enum: `FilterDefault=0`, `FilterNow=1`, `FilterDone=2`
- **`GetTasks` signature**: `(db *sql.DB, slug, today, doneFrom, doneTo string, filter Filter)`
  - `FilterDefault`: NOW+TODO+WAIT + DONE where `done_at = today`
  - `FilterNow`: only NOW
  - `FilterDone`: only DONE where `done_at BETWEEN doneFrom AND doneTo`
- `GetProjectStats` returns `ProjectStats{Now, Todo, Wait, Done, Total, Slug}` with `Percent()` method
- `tui.Run` signature: `(tasks []query.TaskRow, stats *query.ProjectStats, notesDir, today string, logWriter io.Writer) error`
- `render.TaskTable(w io.Writer, tasks []query.TaskRow)` — no FILE column, no header row (ls-l style)
- `render.Cal(w io.Writer, today time.Time, tasks []query.TaskRow, overdue []query.TaskRow)`
- Index skips `.gorg/` directory to avoid recursing into the SQLite db file

## CLI

```bash
gorg                         # create/open daily/YYYY-MM-DD.md in $EDITOR
gorg tasks                   # NOW+TODO+WAIT + today's DONE; plain table, no header
gorg tasks project-x         # filter + show % complete stats bar
gorg tasks --done            # DONE tasks this week (Mon–Sun)
gorg tasks --now             # only NOW tasks
gorg tasks --edit            # interactive TUI (requires TTY)
gorg tasks project-x --edit  # TUI filtered to project-x
gorg log project-x           # daily notes mentioning project-x, chronological
gorg cal                     # tasks with due/scheduled dates; overdue first
gorg sync                    # force full reindex
```

## TUI (`gorg tasks --edit`)

- Runs in **alt-screen** (`tea.WithAltScreen()`) — terminal is fully restored on quit
- Output goes to `os.Stderr`; stdout stays clean for pipes
- Column layout: `ST | TASK (dynamic) | PROJECT (14) | DUE (10) | SCHED (10)`; no FILE column
- `tea.WindowSizeMsg` stored in `model.width` (default 120); TASK width = `max(width-50, 15)`
- After marking DONE: cursor stays at same index (next open task slides up), not follows DONE task
- PROJECT column shows first slug only, truncated; no `[[]]` brackets anywhere in output

| Key        | Action                                              |
| ---------- | --------------------------------------------------- |
| `↑`/`k`    | Move up                                             |
| `↓`/`j`    | Move down                                           |
| `n`        | Set NOW — writes `[started: datetime]`              |
| `t`        | Set TODO — removes `[started:]`                     |
| `w`        | Set WAIT — removes `[started:]`                     |
| `d`/`↵`    | Set DONE — writes `[duration:]` if was NOW          |
| `s`        | Edit scheduled date                                 |
| `D`        | Edit due date                                       |
| `r`        | Remove all dates from task                          |
| `?`        | Toggle help                                         |
| `q`/`esc`  | Quit                                                |

Date input shortcuts (tab to expand): `today`, `tod`, `tomorrow`, `tom`, `mon`–`sun`

## GTD sort order

`NOW=0 → TODO=1 → WAIT=2 → DONE=3`
Within each group: overdue → has-due → has-scheduled → no dates; ascending by date.

## edit/ write-back engine

- All writes atomic: write to `.gorg-edit-*` tmp, then `os.Rename`
- Drift guard: verify line still contains expected status before write → `ErrLineDrifted`
- `time.ParseInLocation("2006-01-02T15:04", startedAt, time.Local)` for timezone-correct duration

## render conventions

- `[[slug]]` brackets are **never rendered** in any output (table, cal, TUI) — show slug name only
- `sched:`/`due:` prefixes stripped from table output; column position is self-describing
- Conditional columns (SCHED, DUE, DURATION) only appear when ≥1 row has data
- Cal: flat list, overdue section first (red), then upcoming; effective date = due preferred over scheduled

## Config fallback chain

`config.toml editor` → `$EDITOR` → `$VISUAL` → `vi`
