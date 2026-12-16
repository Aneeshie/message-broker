// Package protocol defines the shape of the frames.
package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

const MaxPayloadSize = 1 * 1024 * 1024

// WriteFrame converts the payload into a frame of format [length][payload] and writes into the connection
func WriteFrame(w io.Writer, payload []byte) error {
	lengthBuf := make([]byte, 4)
	length := len(payload)

	if length > MaxPayloadSize {
		return fmt.Errorf("payload is too big")
	}

	binary.BigEndian.PutUint32(lengthBuf, uint32(length))

	if _, err := w.Write([]byte(lengthBuf)); err != nil {
		return err
	}

	if _, err := w.Write([]byte(payload)); err != nil {
		return err
	}

	return nil
}

// ReadFrame reads from connection and returns the payload.
func ReadFrame(r io.Reader) ([]byte, error) {
	lengthBuf := make([]byte, 4)

	if _, err := io.ReadFull(r, lengthBuf); err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint32(lengthBuf)

	if length > MaxPayloadSize {
		return nil, fmt.Errorf("payload too big")
	}

	payload := make([]byte, length)

	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}

	return payload, nil
}
