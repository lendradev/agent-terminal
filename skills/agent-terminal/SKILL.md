---
name: agent-terminal
description: Drive a terminal or TUI program headlessly and take a PNG screenshot an AI agent with vision can read. Use to test a TUI app, inspect what a command line program draws, interact with a program and see the result, or capture a terminal screen. Triggers include "test this TUI", "screenshot the terminal", "headless TUI", "drive this CLI app", "what does this terminal program look like".
---

# Agent Terminal

Runs a program in a pty, sends it keys and mouse events, writes a PNG of the
screen. Nothing appears on the user's display.

Two outputs matter: the PNG for what the screen looks like, and the JSON grid
for where things are. The grid gives the row and column of every non-blank
cell, so a position read off the PNG can be turned into an exact coordinate
instead of a guess.

## Setup

```bash
agent-terminal --help
```

Missing? `go install github.com/lendradev/agent-terminal/cmd/agent-terminal@latest`.

A monospace font must exist on the machine. One is detected automatically;
pass `--font /path/to/font.ttf` if detection fails.

## Loop

1. Snapshot the program.
2. Look at the PNG.
3. Read the JSON grid for exact positions.
4. Send keys, text, or a click.
5. Snapshot again.

## Snapshot

```bash
agent-terminal run --cols 100 --rows 30 --out shot.png --json shot.json htop
```

`--` separates the program's own flags from the tool's:

```bash
agent-terminal run --out shot.png -- top -b -n 1
```

`--wait` is how long to wait for the program to stop writing. Default 800ms.
Raise it when the program draws slowly. The wait ends as soon as the program
exits, so a short lived program returns immediately.

## Positions

Cells, not pixels: row and column, zero based. An 80x24 terminal has 80
columns and 24 rows. Pixel positions depend on the font, so they are not part
of the interface.

```json
{
  "rows": 30,
  "cols": 100,
  "text": "...",
  "cells": [{ "row": 0, "col": 12, "text": "F", "fg": "#8a9a7c", "bold": true }]
}
```

To find a field, look up the label in `cells` and read the column of the value
next to it.

## Script

For a known sequence of steps:

```json
{
  "command": "htop",
  "steps": [
    { "action": "wait", "idle": "1200ms" },
    { "action": "key", "keys": "down down enter" },
    { "action": "wait", "idle": "500ms" },
    { "action": "snapshot", "out": "after.png" }
  ]
}
```

```bash
agent-terminal script steps.json
```

Actions: `wait`, `type`, `key`, `click`, `resize`, `snapshot`, `text`.

Key names: a single character, or `enter` `tab` `escape` `space` `backspace`
`up` `down` `left` `right` `home` `end` `pageup` `pagedown` `delete` `insert`
`f1` to `f12`, with the prefixes `ctrl+`, `alt+`, `shift+`.

## Live sessions

When the next step depends on what the screen shows, serve the program and
drive it over HTTP on loopback:

```bash
agent-terminal serve --addr 127.0.0.1:8733 htop
```

The command is optional. Without it the server starts empty and every program
is created on demand.

More than one program can run at once:

```bash
curl -s -X POST -d '{"command":"less","cols":100,"rows":30}' \
  http://127.0.0.1:8733/sessions
```

Address it with `?session=s2` on every other endpoint. Sessions are
independent: own pty, own size, own screen. Ids are `s1`, `s2`, never reused.

```bash
curl -s -X POST -d '{"keys":"q"}' http://127.0.0.1:8733/keys
curl -s "http://127.0.0.1:8733/png?session=s2&out=shot.png"
```

Endpoints: `GET /sessions`, `POST /sessions`, `GET /close?session=s1`,
`GET /state`, `GET /text`, `GET /cells`, `GET /png?out=PATH`,
`POST /type` `{"text":"..."}`, `POST /keys` `{"keys":"ctrl+c enter"}`,
`POST /click` `{"row":12,"col":40}`, `POST /resize` `{"cols":100,"rows":30}`.

Without `?session=` the first open session is used. `/png` without `out`
writes to a temporary file.

## Mouse

A click only reaches a program that turned on mouse reporting. The tool
watches the program output for that mode and returns an error when it was
never enabled, so a rejected click means the program wants keyboard input.

## Terminal queries

Programs that ask the terminal for its foreground or background color, device
attributes, or cursor position are answered and the answers are passed on.
Those programs run normally.

## What tends to go wrong

- Blank PNG: the program had not drawn yet. Raise `--wait`.
- PNG shows half a screen: the program was still drawing. Wait, snapshot again.
- Click rejected: no mouse reporting. Use keys.
- Text dump fine, PNG looks empty: the program wrote text without color.
  Check `cells`.
- Program exits before the snapshot: normal. The wait stops with it.

## Working notes

- Snapshot after every action. Do not guess what a program drew.
- `--text` is cheaper than a PNG when only the content matters.
- Programs that redraw on every keystroke need a `wait` before the snapshot,
  or the capture catches a half drawn frame.
- Resize when the program adapts to the terminal size, and use the same
  `--cols` and `--rows` for the snapshot.
- Output directories are created for you, so `shots/run1.png` works even when
  `shots` does not exist yet.
