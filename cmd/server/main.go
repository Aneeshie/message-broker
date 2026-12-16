package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/Aneeshie/message-broker/internal/protocol"
)

func main() {
	ln, err := net.Listen("tcp", ":6969")
	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Printf("connection error: %v\n", err)
			continue
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	for {
		payload, err := protocol.ReadFrame(conn)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			fmt.Println(err)
			return
		}

		fmt.Println(string(payload))
	}
}
