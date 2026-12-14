# agent-terminal

Headless driver and screenshot tool for terminal applications.

`agent-terminal` runs a program inside a pseudo terminal, drives it with
keystrokes, mouse events and resizes, and writes a PNG screenshot of the
screen. An AI agent with vision support can then read the screenshot the same
way it reads a web page, and use the JSON grid to find exact cell positions.

Everything runs headless: the program never opens a window on the user's
desktop.

## Install

```bash
go install github.com/lendradev/agent-terminal/cmd/agent-terminal@latest
```

## Install as a Claude Code skill

The repository ships a skill that teaches an agent how to drive terminal
applications and read the screenshots.

```bash
claude plugin marketplace add lendradev/agent-terminal
claude plugin install agent-terminal@agent-terminal
```

## Use

Take one snapshot of a program:

```bash
agent-terminal run --cols 100 --rows 30 --out shot.png htop
```

Use `--` to pass flags to the program itself:

```bash
agent-terminal run --out shot.png -- top -b -n 1
```

Run a sequence of steps from a JSON script:

```bash
agent-terminal script examples/hello.json
```

Serve terminal sessions over HTTP so an agent can drive them step by step:

```bash
agent-terminal serve --addr 127.0.0.1:8733 htop
```

The command on the command line starts the first session and is optional.
Start without one and every program is created on demand:

```bash
agent-terminal serve --addr 127.0.0.1:8733
```

More sessions are created with `POST /sessions`, and every other endpoint
takes a `session` query parameter. Several TUI applications can run at the
same time without blocking each other.

## Commands

| Command | Purpose |
|---|---|
| `run` | Start a program, wait for it to settle, write one snapshot |
| `script` | Run a JSON script of steps against a program |
| `serve` | Expose terminal sessions over a local HTTP API |

## Flags

| Flag | Meaning |
|---|---|
| `--cols N` | Terminal width in cells (default 80) |
| `--rows N` | Terminal height in cells (default 24) |
| `--font PATH` | Monospace font file (default: auto detect a system font) |
| `--size N` | Font size in pixels (default 16) |
| `--out PATH` | PNG output path (default `snapshot.png`) |
| `--json PATH` | Write the screen grid as JSON |
| `--text PATH` | Write the screen as plain text |
| `--wait DUR` | Wait for the program to be quiet (default 800ms) |
| `--dir PATH` | Working directory of the program |
| `--env K=V` | Environment variable for the program, repeatable |
| `--addr ADDR` | Listen address for `serve` (default 127.0.0.1:8733) |
| `--quiet` | Do not print progress messages |

## Coordinates

Positions are cells, not pixels. A terminal of 80x24 has 80 columns and 24
rows, and cell `(row, col)` starts at zero. Pixels are a side effect of the
font metrics, so the cell coordinate is the stable one to talk about.

The JSON grid gives every non-blank cell with its position:

```json
{
  "rows": 24,
  "cols": 80,
  "text": "...",
  "cells": [{ "row": 0, "col": 0, "text": "h", "fg": "#d8dee9" }]
}
```

## HTTP API

`serve` listens on loopback by default.

| Endpoint | Body | Effect |
|---|---|---|
| `GET /sessions` | | List open session ids |
| `POST /sessions` | `{"command":"htop","args":[],"cols":80,"rows":24}` | Start a new session, returns its id |
| `GET /close?session=s1` | | Stop a session |
| `GET /state` | | Current size in cells |
| `GET /text` | | Screen as plain text |
| `GET /cells` | | Screen as JSON cells with positions |
| `GET /png?out=PATH` | | Write a PNG snapshot, return its path |
| `POST /type` | `{"text":"..."}` | Send literal text |
| `POST /keys` | `{"keys":"ctrl+c enter"}` | Send key presses |
| `POST /click` | `{"row":12,"col":40}` | Click a cell |
| `POST /resize` | `{"cols":100,"rows":30}` | Resize the terminal |

Every endpoint except `/sessions` accepts `?session=s1` to pick a session.
Without it the first open session is used.

Key names: a single character, `enter`, `tab`, `escape`, `space`, `backspace`,
`up`, `down`, `left`, `right`, `home`, `end`, `pageup`, `pagedown`, `delete`,
`insert`, `f1` to `f12`, with the prefixes `ctrl+`, `alt+` and `shift+`.

## Script format

```json
{
  "command": "htop",
  "args": [],
  "dir": "/tmp",
  "env": ["TERM=xterm-256color"],
  "steps": [
    { "action": "wait", "idle": "1200ms" },
    { "action": "type", "text": "hello" },
    { "action": "key", "keys": "enter" },
    { "action": "click", "row": 12, "col": 40 },
    { "action": "resize", "cols": 100, "rows": 30 },
    { "action": "snapshot", "out": "shot.png" },
    { "action": "text" }
  ]
}
```

## Limits

- The emulator covers what terminal applications normally use: colors, cursor
  movement, erase, scroll regions and mouse reporting. It is not a complete
  VT emulator and does not handle every escape sequence.
- Terminal queries are answered and passed on to the program, so programs that
  ask for the foreground or background color run normally.
- Mouse events are only delivered to programs that enabled mouse reporting.
- The font is detected on the host, so a machine without a monospace font needs
  `--font` or a font installed.
- Output paths are created for you: writing `shots/run1.png` creates the
  `shots` directory when it is missing.

## License

MIT
