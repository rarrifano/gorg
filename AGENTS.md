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
├── query/     GetTasks / GetLog / GetAllNotes / GetCalData / GetOverdue / GetProjectStats
├── edit/      atomic markdown write-back, drift guard, NOW/DONE transitions
├── render/    table.go (task list), cal.go (agenda list)
├── tui/       Bubble Tea interactive task picker
└── cmd/       root, tasks, cal, log, sync, week.go (shared helper)
```

No `notes/` package. No `new` command. No `gorg edit` subcommand (use `gorg tasks --edit`).
No `render/stats.go` — `ProjectStatsBar` was removed; `query.GetProjectStats` still exists but is unused.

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
  - TODO child                  ← also inherits project-x
```

Key parser rules:
- `NOW|TODO|DONE|WAIT` at line start or as `- STATUS` = task; leading `-` is **optional**
- Scope header: task text is **only** `[[slug]]` → opens inheritance, NOT emitted as a task
- Regular tasks with inline wikilinks also push their slug onto the scope stack — children inherit it
- Inherited + explicit links are additive
- `[started:]` written by `MarkNow`; stripped on transition away from NOW
- `[duration: Xh Ym]` + `[done: YYYY-MM-DD]` written by `FinishNow` (NOW→DONE)
- `[done: YYYY-MM-DD]` written on any →DONE; stripped on DONE→other
- All markers stripped from stored `text` field
- `Task.Body []string` captures indented non-task lines beneath a task (strips `- `, `* `, `**`, `--` prefixes)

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
- **`GetLog` signature**: `(db *sql.DB, slug, from, to string) ([]LogEntry, error)`
  - `from`/`to` are optional ISO dates; empty string = no bound (all time)
- **`GetAllNotes` signature**: `(db *sql.DB, from, to string) ([]LogEntry, error)`
  - Returns daily notes with path date within `[from, to]`
- **`GetCalData` signature**: `(db *sql.DB, slug, from, to string) ([]TaskRow, error)`
  - `slug` is optional; empty string = no filter
- **`GetOverdue` signature**: `(db *sql.DB, slug, today string) ([]TaskRow, error)`
  - `slug` is optional; empty string = no filter
- `tui.Run` signature: `(tasks []query.TaskRow, notesDir, today string, out io.Writer) error` — **no stats param**
- `render.TaskTable(w io.Writer, tasks []query.TaskRow)` — no FILE column, no header row (ls-l style)
- `render.Cal(w io.Writer, today time.Time, tasks []query.TaskRow, overdue []query.TaskRow)`
- `currentWeek() (monday, sunday string)` in `cmd/week.go` — shared by `tasks --done` and `log`
- Index skips `.gorg/` directory to avoid recursing into the SQLite db file

## CLI

```bash
gorg                              # create/open daily/YYYY-MM-DD.md in $EDITOR
gorg tasks                        # NOW+TODO+WAIT + today's DONE; plain table, no header
gorg tasks project-x              # filter by project slug
gorg tasks --done                 # DONE tasks this week (Mon–Sun)
gorg tasks --now                  # only NOW tasks
gorg tasks --edit                 # interactive TUI (requires TTY)
gorg tasks project-x --edit       # TUI filtered to project-x
gorg log                          # all tasks in this week's notes, GTD-sorted, with project inline
gorg log --since 2026-06-01       # all-notes mode with date range override
gorg log project-x                # notes mentioning project-x, all time, GTD-sorted
gorg log project-x --since DATE   # narrow slug search by date
gorg cal                          # tasks with due/scheduled dates; overdue first
gorg cal project-x                # filter cal by project slug
gorg sync                         # force full reindex
```

## `gorg log` behaviour

- **No slug**: shows all tasks from all daily notes in current Mon–Sun week. `--since`/`--until` override the range. Each task line shows its first slug inline as a dim `· slug` suffix.
- **With slug**: shows notes mentioning that slug, all time by default. `--since`/`--until` narrow to a date range.
- Both modes: tasks within each note are GTD-sorted (NOW→TODO→WAIT→DONE; within group: overdue→due→scheduled→undated).
- Notes with zero matching tasks after filtering are silently skipped.

## TUI (`gorg tasks --edit`)

- Runs in **alt-screen** (`tea.WithAltScreen()`) — terminal is fully restored on quit
- Output goes to `os.Stderr`; stdout stays clean for pipes
- Column layout: `ST | TASK (dynamic) | PROJECT (14) | DUE (10) | SCHED (10)`; no FILE column
- `tea.WindowSizeMsg` stored in `model.width` (default 120); TASK width = `max(width-50, 15)`; `colFixed=52`
- After any status change: cursor stays at same index (vim `dd` model) — for all transitions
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
Applied in SQL for `GetTasks`; applied in-memory (`sortTasksGTD` in `cmd/log.go`) for `gorg log`.

## edit/ write-back engine

- All writes atomic: write to `.gorg-edit-*` tmp, then `os.Rename`
- Drift guard: verify line still contains expected status before write → `ErrLineDrifted`
- `time.ParseInLocation("2006-01-02T15:04", startedAt, time.Local)` for timezone-correct duration
- All write-back functions strip existing markers before appending fresh ones (dedup guard)

## render conventions

- `[[slug]]` brackets are **never rendered** in any output (table, cal, TUI, log) — show slug name only
- `sched:`/`due:` prefixes stripped from table output; column position is self-describing
- Conditional columns (SCHED, DUE, DURATION) only appear when ≥1 row has data
- Cal: flat list, overdue section first (red), then upcoming; effective date = due preferred over scheduled

## Config fallback chain

`config.toml editor` → `$EDITOR` → `$VISUAL` → `vi`
