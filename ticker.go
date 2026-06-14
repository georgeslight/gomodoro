package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"codeberg.org/ligeros/gomodoro/enums"
)

func runDaemon(cfg Config) {
	// if daemon already running, act as relay instead
	listener, isDaemon := tryBecomeDaemon()
	if !isDaemon {
		runRelay()
		return
	}
	ticker := time.NewTicker(time.Second)
	cmdChan := make(chan IPCMessage)

	var state State
	if cfg.Persist {
		loaded, err := loadState()
		if err != nil {
			state = initialState(cfg)
		} else {
			state = loaded
		}
	} else {
		state = initialState(cfg)
	}

	go ipcServer(listener, cmdChan) // background goroutine. feeds socket command into main loop

	for {
		select {
		case <-ticker.C:
			if !state.Pause {
				state.Remaining -= time.Second
			}
			if state.Remaining <= 0 {
				advancePhase(&state, cfg) // transition to next phase
			}
			fmt.Println(renderOutput(state, cfg))
			if cfg.Persist {
				saveState(state)
			}
		case cmd := <-cmdChan:
			switch enums.Command(strings.Fields(cmd.Cmd)[0]) {
			case enums.CmdToggle:
				state.Pause = !state.Pause
				if !state.Pause {
					notify(NotStart)
				}
			case enums.CmdReset:
				state = initialState(cfg)
			case enums.CmdSkip:
				advancePhase(&state, cfg)
			case enums.CmdStatus:
				fmt.Fprintf(cmd.Conn, renderOutput(state, cfg)+"\n")
			case enums.CmdStop:
				state.Pause = true
				state = initialState(cfg)
			case enums.CmdStart:
				state.Pause = false
				notify(NotStart)
			case enums.CmdSetWork:
				if n, err := strconv.Atoi(strings.Fields(cmd.Cmd)[1]); err == nil {
					cfg.WorkDur = time.Duration(n) * time.Minute
				}
			case enums.CmdSetBreak:
				if n, err := strconv.Atoi(strings.Fields(cmd.Cmd)[1]); err == nil {
					cfg.BreakDur = time.Duration(n) * time.Minute
				}
			case enums.CmdSetLongBreak:
				if n, err := strconv.Atoi(strings.Fields(cmd.Cmd)[1]); err == nil {
					cfg.LongBreakDur = time.Duration(n) * time.Minute
				}
			case enums.CmdSetRounds:
				if n, err := strconv.Atoi(strings.Fields(cmd.Cmd)[1]); err == nil {
					cfg.Rounds = n
				}
			}
			cmd.Conn.Close() // close after handling (status will close after writing)
		}
	}
}
