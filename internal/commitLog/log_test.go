package commitlog

import (
	"bytes"
	"path/filepath"
	"testing"
)

func newTestLog(t *testing.T) (*Log, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.log")

	l, err := NewLog(path)
	if err != nil {
		t.Fatalf("NewLog(%q): %v", path, err)
	}

	t.Cleanup(func() {
		l.Close()
	})

	return l, path
}

func TestAppendRead(t *testing.T) {
	// make tempDir

	log, _ := newTestLog(t)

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

}

func TestReadOutOfRange(t *testing.T) {

	log, _ := newTestLog(t)

	//invalid read
	bigInt := 10000000000
	_, err := log.Read(uint(bigInt))
	if err == nil {
		t.Fatalf("Read(%d) did not return error", bigInt)
	}

}

func TestAppendTooLarge(t *testing.T) {

	log, _ := newTestLog(t)

	bigByte := make([]byte, 10000000)
	_, err := log.Append(bigByte)
	if err == nil {
		t.Fatal("Append(%w) did not return error", bigByte)
	}
}

func TestAppendAndModify(t *testing.T) {

	log, _ := newTestLog(t)

	// append and modify records
	offset, _ := log.Append([]byte("ada"))
	buf, _ := log.Read(uint(offset))

	buf[0] = byte(12)

	changedBuffer, _ := log.Read(uint(offset))

	if !bytes.Equal(changedBuffer, []byte("ada")) {
		t.Fatal("Log got modified directly. Original: hello, changed: %w ", string(changedBuffer))
	}
}

func TestReopen(t *testing.T) {

	log, _ := newTestLog(t)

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
}
