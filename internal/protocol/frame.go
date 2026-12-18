// Package protocol defines the shape of the frames.
package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

const MaxPayloadSize = 1 * 1024 * 1024

const RequestProduce byte = 1
const RequestFetch byte = 2

const SuccessCode uint16 = 0
const ErrorCode uint16 = 1
const OffsetOutOfRange uint16 = 2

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

func EncodeResponse(code uint16, offset uint64) []byte {
	buf := make([]byte, 0, 10)

	codeBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(codeBuf, code)

	offsetBuf := make([]byte, 8)
	binary.BigEndian.PutUint64(offsetBuf, offset)

	buf = append(buf, codeBuf...)
	buf = append(buf, offsetBuf...)

	return buf
}

func DecodeResponse(b []byte) (uint16, uint64, error) {
	reader := bytes.NewReader(b)

	codeBuf := make([]byte, 2)
	if _, err := io.ReadFull(reader, codeBuf); err != nil {
		return 0, 0, fmt.Errorf("could not get the code")
	}

	code := binary.BigEndian.Uint16(codeBuf)

	offsetbuf := make([]byte, 8)
	if _, err := io.ReadFull(reader, offsetbuf); err != nil {
		return 0, 0, fmt.Errorf("could not get the offset")
	}

	offset := binary.BigEndian.Uint64(offsetbuf)

	return code, offset, nil
}

// EncodeFetchReponse will formats it to [code][record]  (record and payload are the same thing)
func EncodeFetchReponse(code uint16, record []byte) []byte {
	buf := make([]byte, 0, 2+len(record))
	// convert to bigEndian
	codeBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(codeBuf, code)

	buf = append(buf, codeBuf...)
	buf = append(buf, record...)

	return buf
}

// DecodeFetchResponse will decode b into code, payload, error
func DecodeFetchResponse(b []byte) (uint16, []byte, error) {
	if len(b) < 2 {
		return 0, nil, fmt.Errorf("Malformed payload")
	}

	reader := bytes.NewReader(b)

	codeBuf := make([]byte, 2)
	if _, err := io.ReadFull(reader, codeBuf); err != nil {
		return 0, nil, fmt.Errorf("could not get the code: %v", err)
	}

	code := binary.BigEndian.Uint16(codeBuf)

	payload := b[2:]

	return code, payload, nil
}
