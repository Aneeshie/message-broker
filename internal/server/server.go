package server

import (
	"encoding/binary"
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

		if len(payload) <= 1 {
			errBuf := protocol.EncodeResponse(protocol.ErrorCode, 0)
			protocol.WriteFrame(conn, errBuf)
			return
		}

		switch typ := payload[0]; typ {
		case protocol.RequestProduce:
			s.appendLog(payload[1:], conn)

		case protocol.RequestFetch:
			if len(payload[1:]) == 8 {
				s.fetchLog(binary.BigEndian.Uint64(payload[1:]), conn)
			} else {
				errBuf := protocol.EncodeFetchReponse(protocol.ErrorCode, []byte("invalid offset"))
				if err := protocol.WriteFrame(conn, errBuf); err != nil {
					return
				}
			}

		default:
			fmt.Println("unknown request")
			errBuf := protocol.EncodeResponse(protocol.ErrorCode, 0)
			protocol.WriteFrame(conn, errBuf)
		}
	}
}

func (s *Server) appendLog(payload []byte, conn net.Conn) {
	offset, err := s.log.Append(payload)
	if err != nil {
		fmt.Println(err)
		errBuf := protocol.EncodeResponse(protocol.ErrorCode, 0)
		protocol.WriteFrame(conn, errBuf)
		return
	}
	fmt.Println("sending success response...")
	successBuf := protocol.EncodeResponse(protocol.SuccessCode, uint64(offset))
	if err := protocol.WriteFrame(conn, successBuf); err != nil {
		return
	}
}

func (s *Server) fetchLog(offset uint64, conn net.Conn) {
	payload, err := s.log.Read(uint(offset))
	if err != nil {
		fmt.Println(err)
		var errBuf []byte
		if errors.Is(err, commitlog.ErrOffsetOutOfRange) {
			errBuf = protocol.EncodeFetchReponse(protocol.OffsetOutOfRange, []byte("offset out of range"))
		} else {
			errBuf = protocol.EncodeFetchReponse(protocol.ErrorCode, []byte("Fetch error"))
		}
		protocol.WriteFrame(conn, errBuf)
		return
	}

	responseBuf := protocol.EncodeFetchReponse(protocol.SuccessCode, payload)

	if err := protocol.WriteFrame(conn, responseBuf); err != nil {
		fmt.Println(err)
		return
	}
}
