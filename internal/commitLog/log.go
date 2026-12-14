// Package commitlog is responsible creating the Log structure
package commitlog

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const MaxRecordSize = 1 * 1024 * 1024

type Log struct {
	buf   []byte
	index []uint
}

func NewLog() {

}

func (r *Log) Append(b []byte) (uint, error) {
	if len(b) > MaxRecordSize {
		return 0, fmt.Errorf("payload exceeded max size limit")
	}

	// convert these into frames
	length := uint32(len(b))

	// bigEndian format
	lengthBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBuf, length)

	// get the byte position
	bytePosition := uint(len(r.buf))

	// append to lengthBuf and payload(b). [length][payload]
	r.buf = append(r.buf, lengthBuf...)
	r.buf = append(r.buf, b...)

	r.index = append(r.index, bytePosition)

	return uint(len(r.index) - 1), nil
}

func (r *Log) Read(offset uint) ([]byte, error) {
	if offset >= uint(len(r.index)) {
		return nil, fmt.Errorf("invalid offset")
	}

	bytePosition := r.index[offset]

	lengthBuf := r.buf[bytePosition : bytePosition+4]
	length := binary.BigEndian.Uint32(lengthBuf)

	payload := r.buf[bytePosition+4 : bytePosition+uint(length)+4]

	return bytes.Clone(payload), nil
}
