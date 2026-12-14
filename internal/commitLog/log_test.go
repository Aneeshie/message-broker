package commitlog

import (
	"bytes"
	"testing"
)

func TestAppend(t *testing.T) {
	//Arrange
	log := Log{}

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

	//invalid read
	bigInt := 10000000000
	_, err := log.Read(uint(bigInt))
	if err == nil {
		t.Fatalf("Read(%d) did not return error", bigInt)
	}

	//massive byte slice
	bigByte := make([]byte, 10000000)
	_, err = log.Append(bigByte)
	if err == nil {
		t.Fatal("Append(%w) did not return error", bigByte)
	}

	// append and modify records
	offset, _ := log.Append([]byte("hello"))
	buf, _ := log.Read(uint(offset))

	buf[0] = byte(12)

	changedBuffer, _ := log.Read(uint(offset))

	if !bytes.Equal(changedBuffer, []byte("hello")) {
		t.Fatal("Log got modified directly. Original: hello, changed: %w ", string(changedBuffer))
	}

}
