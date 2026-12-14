---
name: agent-terminal
description: Drive terminal and TUI applications headlessly and take screenshots an AI agent with vision can read. Use when testing a TUI app, when a terminal program needs visual inspection, when an agent must interact with a command line program and see the result, or when a screenshot of a terminal session is needed. Triggers include "test this TUI", "screenshot the terminal", "headless TUI", "drive this CLI app", "what does this terminal program look like".
---

# Agent Terminal

`agent-terminal` runs a program inside a pseudo terminal, drives it, and writes
a PNG screenshot of the screen. It is the terminal counterpart of a browser
automation tool: the agent looks at a picture and reads exact cell positions.

Everything is headless. The program never opens a window on the user's desktop.

## Setup

The binary must be on PATH:

```bash
agent-terminal --help
```

If it is missing, install it from the repository:

```bash
go install github.com/lendradev/agent-terminal/cmd/agent-terminal@latest
```

A monospace font must exist on the machine. The tool auto detects one; pass
`--font /path/to/font.ttf` when detection fails.

## The loop that works

1. Start the program and take a snapshot.
2. Read the PNG to see what is on screen.
3. Read the JSON grid to learn exact cell positions.
4. Send a key, type text, or click a cell.
5. Snapshot again and compare.

Positions are **cells** (row, column), zero based, not pixels. A terminal of
80x24 has 80 columns and 24 rows. Pixel coordinates are a side effect of the
font metrics and are not what the API takes.

## One snapshot

```bash
agent-terminal run --cols 100 --rows 30 --out shot.png --json shot.json --text shot.txt htop
```

Use `--` before the program so its own flags are not eaten:

```bash
agent-terminal run --out shot.png -- top -b -n 1
```

The program needs a moment to draw. `--wait 1200ms` waits for it to be quiet;
the default is 800ms. If a snapshot comes out blank, raise the wait.

The wait ends early when the program exits, so a short lived program does not
block for the whole timeout.

## Reading positions

```bash
agent-terminal run --cols 100 --rows 30 --json shot.json htop
```

```json
{
  "rows": 30,
  "cols": 100,
  "text": "...",
  "cells": [{ "row": 0, "col": 12, "text": "F", "fg": "#8a9a7c", "bold": true }]
}
```

Every non-blank cell carries its absolute position. To find a field, search
the cells for the label and read the column of the value next to it.

## Interaction

Use a JSON script when the interaction is a known sequence:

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

Key names: a single character, `enter`, `tab`, `escape`, `space`, `backspace`,
`up`, `down`, `left`, `right`, `home`, `end`, `pageup`, `pagedown`, `delete`,
`insert`, `f1` to `f12`, with the prefixes `ctrl+`, `alt+`, `shift+`.

## Interactive sessions

For a program that needs decisions between steps, serve it and drive it over
HTTP on loopback:

```bash
agent-terminal serve --addr 127.0.0.1:8733 htop
```

The command is optional. Starting without one gives an empty server where
every program is created on demand:

```bash
agent-terminal serve --addr 127.0.0.1:8733
```

Several programs can run at the same time. Start one more with:

```bash
curl -s -X POST -d '{"command":"vim","cols":100,"rows":30}' \
  http://127.0.0.1:8733/sessions
```

Then address it with `?session=s2` on every other endpoint. Sessions are fully
independent: each has its own pty, size and screen. Session ids are `s1`, `s2`
and are never reused.

| Endpoint | Body | Effect |
|---|---|---|
| `GET /sessions` | | List open session ids |
| `POST /sessions` | `{"command":"vim","cols":100,"rows":30}` | Start a session, returns its id |
| `GET /close?session=s1` | | Stop a session |
| `GET /state` | | Current size in cells |
| `GET /text` | | Screen as plain text |
| `GET /cells` | | Screen as JSON cells |
| `GET /png?out=PATH` | | Write a PNG, returns its path |
| `POST /type` | `{"text":"..."}` | Send literal text |
| `POST /keys` | `{"keys":"ctrl+c"}` | Send key presses |
| `POST /click` | `{"row":12,"col":40}` | Click a cell |
| `POST /resize` | `{"cols":100,"rows":30}` | Resize |

Every endpoint except `/sessions` accepts `?session=s1`. Without it the first
open session is used.

Example:

```bash
curl -s -X POST -d '{"keys":"q"}' http://127.0.0.1:8733/keys
curl -s http://127.0.0.1:8733/png?out=shot.png
```

The PNG endpoint defaults to a temporary file when `out` is missing.

## Mouse clicks

Clicks only reach programs that enabled mouse reporting. The tool detects the
mode from the program output and reports an error when the program did not ask
for mouse events, so a failed click means the program wants keyboard input
instead.

## Programs that query the terminal

Some programs ask the terminal about itself: the foreground and background
color, the device attributes, the cursor position. The tool answers those
queries and passes the answers on, so such programs run normally.

Programs that also use the mouse, alternate screen, or scroll regions work as
well. Full screen programs that redraw on every keystroke need a `wait`
before the snapshot, otherwise the capture catches a half drawn frame.

## Troubleshooting

- **Snapshot is blank.** The program had not drawn yet. Raise `--wait`.
- **Snapshot shows only part of the screen.** The program was still drawing.
  Raise `--wait` and snapshot again.
- **Click reports that mouse reporting is off.** The program wants keyboard
  input. Use keys instead.
- **Text dump is right but the PNG looks empty.** The program wrote text
  without colors. Check the JSON cells.
- **The program exits before the snapshot.** That is normal; the wait stops
  as soon as the program is gone.

## Notes for agents

- Snapshot after every action. Do not guess what a program drew.
- When a snapshot is blank, the program may need more time: raise `--wait`.
- When the text dump looks right but the PNG looks empty, the program wrote
  text without colors; check the JSON cells before blaming the renderer.
- `--text` is cheaper than a PNG when only content matters.
- Resize before snapshotting when the program adapts to the terminal size;
  use `--cols` and `--rows` on the same run.
- Output paths are created for you, so `shots/run1.png` works even when the
  `shots` directory does not exist yet.
- A session whose program exits stops blocking the caller: the wait returns
  as soon as the program is gone, not when the timeout expires.
