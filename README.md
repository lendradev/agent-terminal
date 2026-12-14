# agent-terminal

Drives a terminal program headlessly and writes a PNG of the screen.

The program runs in a pty, never touches the user's display. You send it
keys, mouse events and resizes; it gives back a screenshot an AI agent with
vision can read, plus a JSON grid with the row and column of every cell that
is not blank.

```bash
agent-terminal run --cols 100 --rows 30 --out shot.png htop
```

## Install

```bash
go install github.com/lendradev/agent-terminal/cmd/agent-terminal@latest
```

As a Claude Code skill:

```bash
claude plugin marketplace add lendradev/agent-terminal
claude plugin install agent-terminal@agent-terminal
```

## Commands

| Command | What it does |
|---|---|
| `run` | Start a program, wait for it to settle, write one snapshot |
| `script` | Run a JSON script of steps against a program |
| `serve` | Expose sessions over a local HTTP API |

`run` and `script` take a program. `serve` takes one too, but the command is
optional: without it the server starts empty and programs are created on
demand.

```bash
agent-terminal run --out shot.png -- top -b -n 1
agent-terminal script examples/hello.json
agent-terminal serve --addr 127.0.0.1:8733
```

The `--` separates the program's flags from the tool's.

## Flags

| Flag | Meaning |
|---|---|
| `--cols N` | Width in cells (default 80) |
| `--rows N` | Height in cells (default 24) |
| `--font PATH` | Monospace font file (default: detected on the host) |
| `--size N` | Font size in pixels (default 16) |
| `--out PATH` | PNG output (default `snapshot.png`) |
| `--json PATH` | Screen grid as JSON |
| `--text PATH` | Screen as plain text |
| `--wait DUR` | How long to wait for the program to stop writing (default 800ms) |
| `--dir PATH` | Working directory of the program |
| `--env K=V` | Environment variable for the program, repeatable |
| `--addr ADDR` | Listen address for `serve` (default 127.0.0.1:8733) |
| `--quiet` | No progress output |

## Coordinates

Cells, not pixels. An 80x24 terminal has 80 columns and 24 rows, and
`(row, col)` starts at zero. Pixel positions come from the font metrics and
change with the font, so the cell is the coordinate worth keeping.

```json
{
  "rows": 24,
  "cols": 80,
  "text": "...",
  "cells": [{ "row": 0, "col": 0, "text": "h", "fg": "#d8dee9" }]
}
```

## HTTP API

`serve` listens on loopback. Sessions are independent, each with its own
pty, size and screen.

| Endpoint | Body | Effect |
|---|---|---|
| `GET /sessions` | | List session ids |
| `POST /sessions` | `{"command":"htop","args":[],"cols":80,"rows":24}` | Start a session, returns its id |
| `GET /close?session=s1` | | Stop a session |
| `GET /state` | | Size in cells |
| `GET /text` | | Screen as plain text |
| `GET /cells` | | Screen as JSON cells |
| `GET /png?out=PATH` | | Write a PNG, returns its path |
| `POST /type` | `{"text":"..."}` | Send text |
| `POST /keys` | `{"keys":"ctrl+c enter"}` | Send keys |
| `POST /click` | `{"row":12,"col":40}` | Click a cell |
| `POST /resize` | `{"cols":100,"rows":30}` | Resize |

Session ids are `s1`, `s2`, and are never reused. Every endpoint except
`/sessions` takes `?session=s1`; without it the first open session is used.

Key names: a single character, or `enter` `tab` `escape` `space` `backspace`
`up` `down` `left` `right` `home` `end` `pageup` `pagedown` `delete` `insert`
`f1` to `f12`, with the prefixes `ctrl+`, `alt+`, `shift+`.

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

- The emulator covers colors, cursor movement, erase, scroll regions and mouse
  reporting. It is not a complete VT emulator, and Sixel or Kitty graphics are
  ignored.
- Terminal queries are answered and passed to the program, so programs that
  ask for the foreground or background color work.
- Clicks only reach programs that enabled mouse reporting.
- The font comes from the host. A machine with no monospace font needs
  `--font` or a font installed.
- Output directories are created for you.

## License

MIT
