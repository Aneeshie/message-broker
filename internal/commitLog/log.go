// Package commitlog is responsible creating the Log structure
package commitlog

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

const MaxRecordSize = 1 * 1024 * 1024

var ErrOffsetOutOfRange error = errors.New("ffset out of range")

type Log struct {
	file  *os.File
	size  uint
	index []uint

	mu *sync.RWMutex
}

func NewLog(filePath string) (*Log, error) {
	file, err := os.OpenFile(filePath, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	var index []uint

	fi, err := file.Stat()
	if err != nil {
		return nil, err
	}

	fileSize := fi.Size()

	pos := uint(0)
	for {
		// read the 4 bytes at pos
		lengthBuf := make([]byte, 4)
		_, err = file.ReadAt(lengthBuf, int64(pos))
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, err
		}

		length := binary.BigEndian.Uint32(lengthBuf)

		if pos+uint(length)+4 > uint(fileSize) {
			break
		}
		index = append(index, pos)
		pos += uint(len(lengthBuf) + int(length))

	}

	if err := file.Truncate(int64(pos)); err != nil {
		return nil, err
	}

	return &Log{
		file:  file,
		size:  pos,
		index: index,
		mu:    &sync.RWMutex{},
	}, nil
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
	r.mu.Lock()

	defer r.mu.Unlock()

	bytePosition := r.size

	// append to lengthBuf and payload(b). [length][payload]
	var buf []byte
	buf = append(buf, lengthBuf...)
	buf = append(buf, b...)

	_, err := r.file.Write(buf)
	if err != nil {
		return 0, fmt.Errorf("could not write to file: %v", err)
	}

	r.size += uint(len(lengthBuf) + len(b))

	r.index = append(r.index, bytePosition)

	return uint(len(r.index) - 1), nil
}

func (r *Log) Read(offset uint) ([]byte, error) {
	r.mu.RLock()
	if offset >= uint(len(r.index)) {
		r.mu.RUnlock()
		return nil, ErrOffsetOutOfRange
	}
	r.mu.RUnlock()

	lengthBuf := make([]byte, 4)

	r.mu.RLock()
	bytePosition := r.index[offset]
	r.mu.RUnlock()

	// handle errors later
	_, err := r.file.ReadAt(lengthBuf, int64(bytePosition))
	if err != nil {
		return nil, fmt.Errorf("could not read file: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBuf)

	payload := make([]byte, int(length))

	_, err = r.file.ReadAt(payload, int64(bytePosition+4))
	if err != nil {
		return nil, fmt.Errorf("could not read file")
	}

	return payload, nil
}

func (r *Log) Sync() error {
	return r.file.Sync()
}

func (r *Log) Close() error {
	var syncErr, closeErr error

	if err := r.file.Sync(); err != nil {
		syncErr = fmt.Errorf("sync log: %w", err)
	}

	if err := r.file.Close(); err != nil {
		closeErr = fmt.Errorf("close log: %w", err)
	}

	return errors.Join(syncErr, closeErr)
}
