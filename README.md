# gomodoro

Pomodoro timer daemon for [Waybar](https://github.com/Alexays/Waybar). Outputs
JSON to stdout. Controlled via IPC commands.

## Terminology

- **Round** — one work session within a gomodoro
- **Gomodoro** — full cycle of N rounds + long break

## Features

- JSON output compatible with Waybar `custom/` modules
- Built-in progress bar
- Configurable work/break/long-break durations, rounds per gomodoro
- Unix socket IPC — control from anywhere (keybinds, scripts, wmmenu)
- Persistent state across restarts
- Relay mode — second invocation forwards Waybar output from running daemon

## Installation

```bash
go install codeberg.org/ligeros/gomodoro@latest
```

Or with Nix:

```nix
pkgs.callPackage ./gomodoro.nix { }
```

## Usage

### Start daemon

```bash
gomodoro [flags]
```

| Flag            | Default | Description                                       |
| --------------- | ------- | ------------------------------------------------- |
| `-work`         | `50`    | Work duration in minutes                          |
| `-break`        | `10`    | Short break duration in minutes                   |
| `-long-break`   | `30`    | Long break duration in minutes                    |
| `-rounds`       | `2`     | Rounds per gomodoro (triggers long break when complete) |
| `-bar-length`   | `25`    | Progress bar character count                      |
| `-persist`      | `false` | Persist state across restarts                     |

### IPC commands

```bash
gomodoro toggle              # start or pause
gomodoro start               # start timer
gomodoro stop                # pause and reset
gomodoro reset               # reset to initial state
gomodoro skip                # skip to next phase
gomodoro set-work 50         # change work duration (minutes)
gomodoro set-break 10        # change break duration (minutes)
gomodoro set-long-break 30   # change long break duration (minutes)
gomodoro set-rounds 4        # change rounds per gomodoro
gomodoro status              # print current state as JSON and exit
```

### Relay mode

If a daemon is already running, a second `gomodoro` invocation (no subcommand)
becomes a relay — it polls the daemon via `status` and forwards output to stdout.
Useful for multiple Waybar instances or testing.

## Waybar integration

`~/.config/waybar/config`:

```json
"custom/gomodoro": {
    "exec": "gomodoro",
    "return-type": "json",
    "on-click": "gomodoro toggle",
    "on-click-right": "gomodoro reset",
    "on-click-middle": "gomodoro skip"
}
```

## Output format

```json
{"text": "󰔟 24:32 ██░░░░░░░░", "tooltip": "Work · round 1/4\n2 gomodoros completed", "class": "work", "alt": "work"}
{"text": " 04:59 ░░░░░░░░░░", "tooltip": "Short break", "class": "break", "alt": "break"}
{"text": "󰔟 00:00 ██████████", "tooltip": "Paused", "class": "paused", "alt": "paused"}
```

CSS classes: `work`, `break`, `long-break`, `paused`

## Waybar CSS example

```css
#custom-gomodoro {
  color: #e78284;
}
#custom-gomodoro.break {
  color: #a6d189;
}
#custom-gomodoro.long-break {
  color: #81c8be;
}
#custom-gomodoro.paused {
  color: #737994;
}
```
