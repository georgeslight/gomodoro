package main

import (
	"fmt"
	"time"
)

func runDaemon(cfg Config) {
	ticker := time.NewTicker(time.Second)
	cmdChan := make(chan string)

	for {
		select {
		case <-ticker.C:
			fmt.Println("tick")
		case cmd := <-cmdChan:
			fmt.Printf("cmd: %v\n", cmd)
		}
	}
}
