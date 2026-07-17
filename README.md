# postie

Postman in your terminal. A fast, keyboard-driven HTTP client TUI written in Go.

Paste a `curl` command and it becomes an editable request. Organize requests into
collections, layer variables with switchable environments, and fire requests without
leaving the keyboard.

## Features

- **Paste-a-curl import** — drop any `curl` command and postie parses method, URL,
  headers, body and auth into an editable request.
- **Collections** — group requests and persist them as JSON on disk.
- **Variables & environments** — collection-scoped variables plus named environments
  (dev / staging / prod). `{{var}}` templates resolve with the active environment
  overriding collection values.
- **Auth helpers** — Bearer, Basic and API-key (header or query).
- **History** — every send is logged with status, timing and size.
- **Fast** — single reused HTTP client, non-blocking UI (Bubble Tea MVU), atomic
  on-disk writes.

## Install

```sh
go install github.com/gsolski/postie/cmd/postie@latest
```

Or build from source:

```sh
make build      # produces ./bin/postie
make run        # build and run
make test       # run the test suite
```

## Usage

```sh
postie                      # use the default data directory
postie --dir ./my-api       # project-scoped collections
POSTIE_DIR=~/work postie    # override via environment variable
```

### Data location

Resolved in this order:

1. `--dir <path>` flag
2. `POSTIE_DIR` environment variable
3. OS config dir — `~/.config/postie` on Linux/macOS

Layout:

```
<data-dir>/
  collections/<name>.json
  environments.json
  history.json
```

## Keybindings

The bottom bar always shows the shortcuts for the focused pane; `?` opens the
full reference.

### Global

| Key             | Action                                   |
| --------------- | ---------------------------------------- |
| `Tab` / `S-Tab` | Cycle focus between panes/fields         |
| `Ctrl+R`        | Send the current request                 |
| `Ctrl+S`        | Save request to a collection             |
| `Ctrl+N`        | New request                              |
| `Ctrl+O`        | Import a request from a curl command (auto-fills from the clipboard) |
| `Ctrl+E`        | Open the environment manager             |
| `?`             | Toggle full help (sidebar/response panes) |
| `Ctrl+C`        | Quit                                     |

### Sidebar (collections)

| Key             | Action                                   |
| --------------- | ---------------------------------------- |
| `↑`/`↓` `j`/`k` | Move                                     |
| `Enter`         | Load request / expand-collapse collection |
| `Space` `←`/`→` | Collapse / expand collection             |
| `d`             | Delete request (with confirmation)       |
| `r`             | Rename request                           |
| `c`             | New collection                           |

### Response (JSON explorer)

| Key             | Action                                   |
| --------------- | ---------------------------------------- |
| `j`/`k` `l`/`h` | Navigate / expand / collapse JSON tree   |
| `t`             | Toggle Body / Headers tabs               |
| `/`             | Search keys and values                   |
| `:`             | Live `jq` filter                         |
| `y` `yy` `Y`    | Copy value / subtree / path              |
| `r`             | Raw pretty-printed view                  |
| `g` (double `g` jumps to top) | Miller-columns graph view |
| `z`             | Zoom the response pane fullscreen        |

Within the request editor, focus moves through **method → URL → Params → Headers →
Body → Auth**. On the **method** field use `↑`/`↓` to change the verb. On the **Body**
and **Auth** tabs press `Ctrl+T` to cycle the body/auth type. After a send, focus
jumps to the response pane so the JSON explorer keys work immediately.

### Editor formats

- **Params** — `key=value`, one per line. Prefix a line with `#` to disable it.
- **Headers** — `Header-Name: value`, one per line. `#` disables a line.
- **Auth** — `field: value` lines, e.g. `token: {{token}}` for Bearer, or
  `username:` / `password:` for Basic.

## Environments

Press `Ctrl+E` to manage environments:

- `↑`/`↓` to move, `Enter` to activate (or pick **None**)
- `e` to edit the highlighted environment's variables (`key=value` per line)
- `n` to create a new environment
- `Ctrl+S` to save, `Esc` to close

The active environment is shown in the status bar and overrides collection variables
when a request is sent.

## Architecture

Idiomatic Go layout with a Bubble Tea Model-View-Update core:

```
cmd/postie         entrypoint, flag parsing
internal/model     domain types (Request, Collection, Environment, Response)
internal/curl      curl command parser
internal/vars      {{var}} interpolation (env over collection)
internal/store     atomic JSON persistence
internal/httpclient HTTP sending, auth, timing
internal/tui       Bubble Tea UI (panes + modals)
```

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Bubbles](https://github.com/charmbracelet/bubbles) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).
