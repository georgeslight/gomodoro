# gomodoro — Architecture

## Overview

Single binary, two modes determined by presence of a subcommand argument.

```
gomodoro              → daemon mode
gomodoro <command>    → client mode
```

---

## Daemon mode

Starts when no subcommand given. Runs forever.

### Responsibilities

- Manage timer state
- Print JSON line to stdout every second
- Listen on Unix socket for IPC commands

### Goroutine layout

```
main()
 ├─ go ipcServer(cmdChan)     # listens on socket, forwards commands
 └─ timerLoop(ticker, cmdChan) # main select loop
```

### Main loop (select)

```
for {
    select {
    case <-ticker.C:
        // decrement remaining
        // check phase transition
        // print JSON to stdout

    case cmd := <-cmdChan:
        // handle toggle / reset / skip / set-work / etc.
    }
}
```

---

## Client mode

Starts when subcommand given (e.g. `gomodoro toggle`).

### Flow

```
1. connect to /tmp/gomodoro.sock
2. write command string + newline
3. exit
```

No response expected. Fire and forget.

---

## IPC

**Transport:** Unix domain socket\
**Path:** `/tmp/gomodoro.sock`\
**Protocol:** newline-delimited plain text

```
client writes:  "toggle\n"
client writes:  "set-work 50\n"
```

Daemon reads line → parses → sends to `cmdChan` channel.

---

## State machine

### Phases

```
work → short-break → work → short-break → ... → long-break → work → ...
         ^                                  ^
         └── after each work session        └── after `rounds` work sessions
```

### State struct

```go
type Phase string

const (
    PhaseWork      Phase = "work"
    PhaseBreak     Phase = "break"
    PhaseLongBreak Phase = "long-break"
    PhasePaused    Phase = "paused"
)

type State struct {
    Phase         Phase
    Remaining     time.Duration
    Total         time.Duration   // full duration of current phase
    Round         int             // current work round (1..Rounds)
    Completed     int             // total pomodoros completed
    Paused        bool
    WorkDur       time.Duration
    BreakDur      time.Duration
    LongBreakDur  time.Duration
    Rounds        int
}
```

### Transitions

```
tick → remaining == 0 → next phase
toggle → Paused = !Paused
reset  → Remaining = Total, Paused = true
skip   → force next phase
```

---

## JSON output

One line per second to stdout. Waybar reads this via `return-type: json`.

### Schema

```go
type Output struct {
    Text    string   `json:"text"`
    Tooltip string   `json:"tooltip"`
    Class   string   `json:"class"`
    Alt     string   `json:"alt"`
}
```

### Example output

```json
{"text":"󰔟 24:32 ██░░░░░░░░","tooltip":"Work · round 1/4\n3 pomodoros completed","class":"work","alt":"work"}
{"text":" 04:59 ░░░░░░░░░░","tooltip":"Short break","class":"break","alt":"break"}
{"text":"󰔟 25:00 ░░░░░░░░░░","tooltip":"Paused","class":"paused","alt":"paused"}
```

---

## Progress bar

```
filled = (total - remaining) / total * barLength
bar    = "█" * filled + "░" * (barLength - filled)
```

---

## Persistence

When `-persist` flag set: save state to disk on every tick, restore on startup.

**Path:** `~/.local/share/gomodoro/state.json`

**Saves:** `Remaining`, `Phase`, `Round`, `Completed`, `Paused`\
**Does not save:** flags (reloaded from CLI on restart)

---

## File layout

```
gomodoro/
├── main.go          # entry point, flag parsing, daemon vs client dispatch
├── state.go         # State struct, phase transitions
├── ticker.go        # timer loop, select, JSON output
├── ipc.go           # Unix socket server + client
├── output.go        # JSON rendering, progress bar
├── persist.go       # save/load state.json
└── ARCHITECTURE.md
```

---

## Data flow

```
                       ┌─────────────────────────────┐
                       │          daemon              │
                       │                             │
time.Ticker ──tick────►│                             │
                       │   select loop               ├──► stdout (JSON)
ipcServer ───cmd─────►│   (ticker.go)               │
     ▲                 │                             │
     │                 └─────────────────────────────┘
     │
/tmp/gomodoro.sock
     │
gomodoro toggle   ─────┘  (client writes then exits)
```
