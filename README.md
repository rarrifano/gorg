# gorg

Editor-agnostic GTD tool for the terminal. Notes live as plain markdown files;
a local SQLite index powers fast queries without ever being the source of truth.

## Install

### One-liner (Linux & macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/rarrifano/gorg/main/install.sh | sh
```

Installs to `/usr/local/bin` by default. Override with `PREFIX`:

```bash
PREFIX=~/.local sh <(curl -fsSL https://raw.githubusercontent.com/rarrifano/gorg/main/install.sh)
```

### Manual download

Grab the binary for your platform from the
[latest release](https://github.com/rarrifano/gorg/releases/latest):

| Platform       | File                    |
|----------------|-------------------------|
| Linux x86-64   | `gorg-linux-amd64`      |
| Linux ARM64    | `gorg-linux-arm64`      |
| macOS x86-64   | `gorg-darwin-amd64`     |
| macOS Apple Silicon | `gorg-darwin-arm64` |

```bash
# example for Linux x86-64
curl -Lo gorg https://github.com/rarrifano/gorg/releases/latest/download/gorg-linux-amd64
chmod +x gorg
sudo mv gorg /usr/local/bin/

# optional: man page
curl -Lo gorg.1.gz https://github.com/rarrifano/gorg/releases/latest/download/gorg.1.gz
sudo mv gorg.1.gz /usr/local/share/man/man1/
```

### Build from source

Requires Go 1.21+.

```bash
git clone https://github.com/rarrifano/gorg
cd gorg
go build -o bin/gorg .
sudo mv bin/gorg /usr/local/bin/
```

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
mise run gendoc   # generate man pages → man/man1/
go test ./parser/...   # single package
```

[`mise`](https://mise.jdx.dev/) is optional — the underlying commands are plain `go` invocations.

## License

MIT — see [LICENSE](LICENSE).
