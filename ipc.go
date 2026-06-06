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

func ipcServer(listener net.Listener, cmdChan chan IPCMessage) {
	for {
		// wait for someone to connect
		conn, _ := listener.Accept() // blocks here until client connects
		// read
		reader := bufio.NewReader(conn)
		message, _ := reader.ReadString('\n')
		msg := strings.TrimSpace(message)
		if msg == "" {
			conn.Close()
			continue
		}
		cmdChan <- IPCMessage{
			Cmd:  msg, // strip newline, send to loop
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

func tryBecomeDaemon() (net.Listener, bool) {
	listener, err := net.Listen("unix", "/tmp/gomodoro.sock")
	if err == nil {
		return listener, true
	}
	// listen failed, check if live daemon exists
	conn, err := net.Dial("unix", "/tmp/gomodoro.sock")
	if err == nil {
		conn.Close()
		return nil, false // live daemon -> relay
	}
	// stale socket, clean up and retry
	os.Remove("/tmp/gomodoro.sock")
	listener, err = net.Listen("unix", "/tmp/gomodoro.sock")
	if err != nil {
		return nil, false
	}
	return listener, true
}
