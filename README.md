# gorg

Editor-agnostic GTD tool for the terminal. Notes live as plain markdown files;
a local SQLite index powers fast queries without ever being the source of truth.

## Install

```bash
git clone https://github.com/rarrifano/gorg
cd gorg
mise run build          # → bin/gorg
```

Add `bin/` to your `$PATH`, or copy the binary somewhere on it.

Requires Go 1.21+. [`mise`](https://mise.jdx.dev/) is optional — the underlying
commands are plain `go build`/`go test`.

## Quick start

```bash
gorg                    # open (or create) today's note in $EDITOR
gorg tasks              # NOW + TODO + WAIT + today's DONE
gorg tasks --edit       # interactive TUI picker
gorg cal                # tasks with due / scheduled dates; overdue first
gorg log                # all tasks from this week's notes
gorg sync               # force full re-index
```

## Note format

Notes are plain Markdown in `~/.local/share/gorg/daily/YYYY-MM-DD.md`.

```markdown
NOW  Fix the auth bug [[project-x]] [started: 2026-06-03T09:00]
TODO Write release notes [[project-x]] [due: 2026-06-07]
WAIT Blocked on API review [[project-x]] [due: 2026-06-05]
DONE Triage issues [[project-x]] [duration: 0h45m] [done: 2026-06-02]

- TODO [[project-x]]      ← scope header — children inherit the slug
  - TODO child task        ← linked to project-x automatically
```

**Statuses:** `NOW` · `TODO` · `WAIT` · `DONE`  
**Project links:** `[[slug]]` — used for filtering; never rendered with brackets  
**Date markers:** `[due: YYYY-MM-DD]` · `[scheduled: YYYY-MM-DD]`  
Written automatically by gorg: `[started: ...]` · `[duration: ...]` · `[done: ...]`

## Commands

```bash
# Tasks
gorg tasks                        # default view
gorg tasks project-x              # filter by project
gorg tasks --now                  # only NOW
gorg tasks --done                 # this week's DONE (Mon–Sun)
gorg tasks --edit                 # TUI (requires a TTY)
gorg tasks project-x --edit

# Calendar
gorg cal                          # all dated tasks; overdue first
gorg cal project-x                # filter by project

# Log
gorg log                          # all tasks from this week's notes, GTD-sorted
gorg log --since 2026-06-01       # override date range
gorg log project-x                # notes mentioning project-x (all time)
gorg log project-x --since DATE   # narrow by date

# Other
gorg sync                         # force full re-index
```

### TUI keys

| Key | Action |
|-----|--------|
| `↑`/`k` · `↓`/`j` | Navigate |
| `n` | Set NOW |
| `t` | Set TODO |
| `w` | Set WAIT |
| `d` / `↵` | Set DONE |
| `s` | Edit scheduled date |
| `D` | Edit due date |
| `r` | Remove all dates |
| `?` | Toggle help |
| `q` / `esc` | Quit |

Date shortcuts (Tab to expand): `today`, `tomorrow`, `mon`–`sun`

## Configuration

`~/.config/gorg/config.toml`

```toml
editor   = "nvim"     # fallback chain: config → $EDITOR → $VISUAL → vi
notes_dir = ""        # default: ~/.local/share/gorg
```

## Development

```bash
mise run build    # go build -o bin/gorg .
mise run test     # go test ./...
mise run lint     # go vet ./...
go test ./parser/...   # single package
```

## License

MIT — see [LICENSE](LICENSE).
