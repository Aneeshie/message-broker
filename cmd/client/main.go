package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"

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
		msg := scanner.Text()	

		before, after,sep:= strings.Cut(msg, " ")
		if !sep {
			continue
		} 

		switch before {
		case "put": 
			putMessage(after, conn)	
		case "get":
			getPayload(after, conn)	
		}

			}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

}

func putMessage(msg string, conn net.Conn) {
		requestProduce := make([]byte, 0)
		requestProduce = append(requestProduce, protocol.RequestProduce)
		requestProduce = append(requestProduce, []byte(msg)...)

		//send message to server
		if err := protocol.WriteFrame(conn, requestProduce); err != nil {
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

		if code == protocol.SuccessCode {
			fmt.Printf("stored at offset: %d", offset)
		}

		if code == protocol.ErrorCode {
			fmt.Println("code is 0")
		}
}

func getPayload(offset string, conn net.Conn) {
	off, err := strconv.ParseUint(offset, 10, 64)

	if err != nil {
		fmt.Println("invalid offset")
		return
	}
	
	buf := createRequestFetch(off)

	if err := protocol.WriteFrame(conn, buf); err != nil {
		fmt.Println(err)
		return
	}

	resp, err := protocol.ReadFrame(conn)
	if err != nil {
		fmt.Println(err)
		return
	}

	code, payload, err := protocol.DecodeFetchResponse(resp)
	if err != nil {
		fmt.Println(err)
		return
	}

	if code == protocol.SuccessCode {
		fmt.Println(string(payload))
	}else {
		fmt.Println("error: ", string(payload))
	}
}


// [RequestFetch][8-byte-offset]
func createRequestFetch(off uint64) []byte  {
	buf := make([]byte, 0, 9)
	
	buf = append(buf, protocol.RequestFetch)
	
	buf = binary.BigEndian.AppendUint64(buf, off)

	return buf
}
