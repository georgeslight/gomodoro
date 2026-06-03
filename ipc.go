package main

import (
	"bufio"
	"net"
	"os"
	"strings"
)

func ipcServer(cmdChan chan string) {
	os.Remove("/tmp/gomodoro.sock")                         // clean up leftover socket from last run
	listener, _ := net.Listen("unix", "/tmp/gomodoro.sock") // create the socket and start listening on it

	for {
		// wait for someone to connect
		conn, _ := listener.Accept() // blocks here until client connects
		// read
		reader := bufio.NewReader(conn)
		message, _ := reader.ReadString('\n')
		cmdChan <- strings.TrimSpace(message) // strip newline, send to loop
	}
}
