package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type IPCMessage struct {
	Cmd  string
	Conn net.Conn
}

func ipcServer(cmdChan chan IPCMessage) {
	os.Remove("/tmp/gomodoro.sock")                         // clean up leftover socket from last run
	listener, _ := net.Listen("unix", "/tmp/gomodoro.sock") // create the socket and start listening on it

	for {
		// wait for someone to connect
		conn, _ := listener.Accept() // blocks here until client connects
		// read
		reader := bufio.NewReader(conn)
		message, _ := reader.ReadString('\n')
		cmdChan <- IPCMessage{
			Cmd:  strings.TrimSpace(message), // strip newline, send to loop
			Conn: conn,
		}
	}
}

func runClient(cmd string) {
	// connect to daemon's socket, fails if daemon not running
	conn, err := net.Dial("unix", "/tmp/gomodoro.sock")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: daemon not running")
		os.Exit(1)
	}
	// send command, \n required, server reads until newline
	conn.Write([]byte(cmd + "\n"))
	conn.Close()
}

// relay mode: poll daemon for status and forwards to stdout
func runRelay() {
	for {
		conn, err := net.Dial("unix", "/tmp/gomodoro.sock")
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: daemon not running")
			time.Sleep(time.Second)
			continue
		}
		conn.Write([]byte("status\n"))
		reader := bufio.NewReader(conn)
		message, _ := reader.ReadString('\n')
		fmt.Print(message)
		conn.Close()
		time.Sleep(time.Second)
	}
}
