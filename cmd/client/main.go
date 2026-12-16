package main

import (
	"log"
	"net"

	"github.com/Aneeshie/message-broker/internal/protocol"
)

func main() {
	conn, err := net.Dial("tcp", ":6969")
	if err != nil {
		log.Fatal(err)
	}

	if err := protocol.WriteFrame(conn, []byte("hello")); err != nil {
		log.Fatal(err)
	}

	if err := protocol.WriteFrame(conn, []byte("test")); err != nil {
		log.Fatal(err)
	}
}
