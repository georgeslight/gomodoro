# gomodoro

Pomodoro timer daemon for [Waybar](https://github.com/Alexays/Waybar). Outputs
JSON to stdout. Controlled via IPC commands.

## Features

- JSON output compatible with Waybar `custom/` modules
- Built-in progress bar
- Configurable work/break/long-break durations and rounds
- Unix socket IPC — control from anywhere (keybinds, scripts, wmmenu)
- Persistent state across restarts

## Installation

```bash
go install github.com/ligeros/gomodoro@latest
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

| Flag          | Default | Description                     |
| ------------- | ------- | ------------------------------- |
| `-work`       | `25`    | Work duration in minutes        |
| `-break`      | `5`     | Short break duration in minutes |
| `-long-break` | `15`    | Long break duration in minutes  |
| `-rounds`     | `4`     | Work rounds before long break   |
| `-bar-length` | `10`    | Progress bar character count    |
| `-persist`    | `false` | Persist state across restarts   |

### IPC commands

```bash
gomodoro toggle       # start or pause
gomodoro start        # start timer
gomodoro stop         # pause timer
gomodoro reset        # reset current interval
gomodoro skip         # skip to next interval
gomodoro set-work 50  # change work duration (takes effect next cycle)
gomodoro set-break 10 # change break duration (takes effect next cycle)
gomodoro status       # print current state as JSON and exit
```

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
{"text": "󰔟 24:32 ██░░░░░░░░", "tooltip": "Work · round 1/4\n3 pomodoros completed", "class": "work", "alt": "work"}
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
#custom-gomodoro.paused {
  color: #737994;
}
```
