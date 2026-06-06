package main

import (
	"fmt"
	"net"
	"os"
	"time"

	"codeberg.org/ligeros/gomodoro/enums"
)

func runDaemon(cfg Config) {
	// if daemon already running, act as relay instead
	if conn, err := net.Dial("unix", "/tmp/gomodoro.sock"); err == nil {
		conn.Close()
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

	go ipcServer(cmdChan) // background goroutine. feeds socket command into main loop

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
			switch enums.Command(cmd.Cmd) {
			case enums.CmdToggle:
				state.Pause = !state.Pause
			case enums.CmdReset:
				state = initialState(cfg)
			case enums.CmdSkip:
				advancePhase(&state, cfg)
			case enums.CmdStatus:
				fmt.Fprintf(cmd.Conn, renderOutput(state, cfg)+"\n")
			case enums.CmdStop:
				os.Exit(0)
			}
			cmd.Conn.Close() // close after handling (status will close after writing)
		}
	}
}
