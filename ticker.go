package main

import (
	"fmt"
	"time"
)

func runDaemon(cfg Config) {
	ticker := time.NewTicker(time.Second)
	cmdChan := make(chan string)
	state := initialState(cfg)

	go ipcServer(cmdChan) // background goroutine. feeds socket command into main loop

	for {
		select {
		case <-ticker.C:
			if !state.Pause {
				state.Remaining -= time.Second
			}
			fmt.Println(renderOutput(state, cfg))
		case cmd := <-cmdChan:
			fmt.Printf("cmd: %v\n", cmd)
		}
	}
}
