package commitlog

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestAppendRead(t *testing.T) {
	// make tempDir
	tempDir := t.TempDir()

	log, err := NewLog(filepath.Join(tempDir, "test"))
	if err != nil {
		t.Fatalf("could not open the file: %v", err)
	}

	records := [][]byte{
		[]byte("hello"),
		[]byte("hi"),
		[]byte("yo"),
	}
	// Act
	for i, rec := range records {
		off, err := log.Append(rec)
		if err != nil {
			t.Fatalf("Append(%q) returned error: %v", rec, err)
		}
		if off != uint(i) {
			t.Errorf("Append(%q) offset = %d, want %d", rec, off, i)
		}
	}

	for i, want := range records {
		got, err := log.Read(uint(i))
		if err != nil {
			t.Fatalf("Read(%d) returned err: %v", i, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("Read(%d) = %q, want %q", i, got, want)
		}
	}

	if err := log.Close(); err != nil {
		t.Fatalf("could not close the file: %v", err)
	}

}

func TestReadOutOfRange(t *testing.T) {

	tempDir := t.TempDir()

	log, err := NewLog(filepath.Join(tempDir, "test"))
	if err != nil {
		t.Fatalf("could not open the file: %v", err)
	}

	//invalid read
	bigInt := 10000000000
	_, err = log.Read(uint(bigInt))
	if err == nil {
		t.Fatalf("Read(%d) did not return error", bigInt)
	}

	if err := log.Close(); err != nil {
		t.Fatalf("could not close the file: %v", err)
	}
}

func TestAppendTooLarge(t *testing.T) {
	//massive byte slice
	tempDir := t.TempDir()

	log, err := NewLog(filepath.Join(tempDir, "turing"))
	if err != nil {
		t.Fatalf("could not open the file: %v", err)
	}
	bigByte := make([]byte, 10000000)
	_, err = log.Append(bigByte)
	if err == nil {
		t.Fatal("Append(%w) did not return error", bigByte)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("could not close the file: %v", err)
	}
}

func TestAppendAndModify(t *testing.T) {
	tempDir := t.TempDir()

	log, err := NewLog(filepath.Join(tempDir, "test"))
	if err != nil {
		t.Fatalf("could not open the file: %v", err)
	}
	// append and modify records
	offset, _ := log.Append([]byte("ada"))
	buf, _ := log.Read(uint(offset))

	buf[0] = byte(12)

	changedBuffer, _ := log.Read(uint(offset))

	if !bytes.Equal(changedBuffer, []byte("ada")) {
		t.Fatal("Log got modified directly. Original: hello, changed: %w ", string(changedBuffer))
	}
	if err := log.Close(); err != nil {
		t.Fatalf("could not close the file: %v", err)
	}
}

func TestReopen(t *testing.T) {
	tempDir := t.TempDir()

	log, err := NewLog(filepath.Join(tempDir, "test"))
	if err != nil {
		t.Fatalf("could not open the file: %v", err)
	}

	log.Append([]byte("ada"))
	log.Append([]byte("babbage"))
	log.Append([]byte("curie"))

	var reads [][]byte
	for i := range 3 {
		payload, err := log.Read(uint(i))
		if err != nil {
			t.Fatalf("read log error: %v", err)
		}

		reads = append(reads, payload)
	}

	log.Close()

	log, err = NewLog(filepath.Join(tempDir, "test"))
	if err != nil {
		t.Fatalf("could not open the file: %v", err)
	}

	for i := range 3 {
		payload, err := log.Read(uint(i))
		if err != nil {
			t.Fatalf("read log error: %v", err)
		}

		if !bytes.Equal(payload, reads[i]) {
			t.Fatalf("does not match: before closing: %v, after reopening: %v", reads[i], payload)
		}
	}

	ofs, _ := log.Append([]byte("edison"))

	if ofs != 3 {
		t.Fatalf("offsets dont match")
	}

	log.Close()

}
