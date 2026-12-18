package server

import (
	"errors"
	"fmt"
	"io"
	"net"

	commitlog "github.com/Aneeshie/message-broker/internal/commitLog"
	"github.com/Aneeshie/message-broker/internal/protocol"
)

type Server struct {
	log *commitlog.Log
}

func NewServer(log *commitlog.Log) *Server {
	return &Server{
		log: log,
	}
}

func (s *Server) Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Printf("connection error: %v\n", err)
			continue
		}

		go s.HandleConn(conn)
	}
}

func (s *Server) HandleConn(conn net.Conn) {
	defer conn.Close()
	for {
		payload, err := protocol.ReadFrame(conn)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			fmt.Println(err)
			return
		}

		// Append to the log file
		// TODO: add success and error statuses instead of hardcoding
		fmt.Printf("received payload: %s\n", string(payload))
		offset, err := s.log.Append(payload)

		if err != nil {
			fmt.Println(err)
			errBuf := protocol.EncodeResponse(0, 0)
			protocol.WriteFrame(conn, errBuf)
			return
		}

		fmt.Println("sending success response...")
		successBuf := protocol.EncodeResponse(1, uint64(offset))
		if err := protocol.WriteFrame(conn, successBuf); err != nil {
			return
		}
	}

}
