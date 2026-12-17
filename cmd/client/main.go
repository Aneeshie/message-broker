package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/Aneeshie/message-broker/internal/protocol"
)

func main() {
	conn, err := net.Dial("tcp", ":6767")
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		msg := scanner.Bytes()
		
		//send message to server
		if err := protocol.WriteFrame(conn, msg); err != nil {
			log.Fatal(err)
		}

		//read the replied frame
		payload, err := protocol.ReadFrame(conn)
		if err != nil {
			log.Fatal(err)
		}

		code, offset, err := protocol.DecodeResponse(payload)
		if err != nil {
			log.Fatal(err)
		}

		if code == 1 {
			fmt.Printf("stored at offset: %d", offset)
		}

		if code == 0  {
			fmt.Println("code is 0")
		}
	
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

}
