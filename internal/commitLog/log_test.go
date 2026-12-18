package commitlog

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func newTestLog(t testing.TB) (*Log, string) {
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

	// invalid read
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
	log, path := newTestLog(t)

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

	log, err := NewLog(path)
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

func TestJunkWrites(t *testing.T) {
	tests := []struct {
		name string
		junk []byte
	}{
		{name: "torn header", junk: []byte("12")},
		{name: "torn payload", junk: tornPayload()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, path := newTestLog(t)
			records := [][]byte{[]byte("hello"), []byte("hi")}
			for _, rec := range records {
				if _, err := l.Append(rec); err != nil {
					t.Fatalf("append error: %v", err)
				}
			}
			l.Close()

			// total file size 4 + 5 + 4 + 2
			wantSize := int64(15)

			//simulate crash
			f, err := os.OpenFile(path, os.O_APPEND|os.O_RDWR, 0644)
			if err != nil {
				t.Fatalf("open: %v", err)
			}

			// Write junk
			if _, err := f.Write(tc.junk); err != nil {
				t.Fatalf("Write error: %v", err)
			}

			l, err = NewLog(path)
			if err != nil {
				t.Fatalf("NewLog after junk: %v", err)
			}

			defer l.Close()

			info, err := os.Stat(path)

			if err != nil {
				t.Fatalf("could not fetch stats: %v", err)
			}

			//Assert 1: junk is gone
			if info.Size() != wantSize {
				t.Fatalf("want: %d, got %d", wantSize, info.Size())
			}

			//Assert 2: good records still read back
			for i := range records {
				payload, err := l.Read(uint(i))
				if err != nil {
					t.Fatalf("Read error: %v", err)
				}

				if !bytes.Equal(payload, records[i]) {
					t.Fatalf("records do not match: %v", err)
				}
			}

			//Assert 3: next append gets next offset and reads back fine
			offset, err := l.Append([]byte("new"))

			if err != nil {
				t.Fatalf("append error: %v", err)
			}

			if offset != uint(len(records)) {
				t.Fatal("corrupted index")
			}

			payload, err := l.Read(offset)
			if err != nil {
				t.Fatalf("could not read payload: %v", err)
			}

			if !bytes.Equal(payload, []byte("new")) {
				t.Fatalf("wanted %s, got %s", "new", string(payload))
			}

			f.Close()
		})
	}

}

func tornPayload() []byte {
	b := binary.BigEndian.AppendUint32(nil, 4)
	b = append(b, 2)
	return b
}

func TestConcurrentAppends(t *testing.T) {
	l, _ := newTestLog(t)

	defer l.Close()

	const n = 100
	offsets := make([]uint, n)

	var wg sync.WaitGroup

	for i := range n {
		wg.Go(func() {
			off, err := l.Append(fmt.Appendf(nil, "record-%d", i))
			if err != nil {
				t.Errorf("Append: %v", err)
				return
			}
			offsets[i] = off
		})
	}

	wg.Wait()

	seen := make(map[uint]bool)

	for i, off := range offsets {
		_, ok := seen[off]
		if ok {
			t.Errorf("Duplicate: %d", off)
			return
		}
		seen[off] = true

		payload, err := l.Read(off)
		if err != nil {
			t.Fatalf("read error: %v", err)
		}

		if !bytes.Equal(payload, fmt.Appendf(nil, "record-%d", i)) {
			t.Fatalf("Records dont match")
		}
	}
}

func TestConcurrentAppendAndRead(t *testing.T) {
	l, _ := newTestLog(t)

	//Offset 0 must exist before the readers start.
	want := []byte("first")
	if _, err := l.Append(want); err != nil {
		t.Fatalf("Append: %v", err)
	}

	var wg sync.WaitGroup

	for i := range 50 {
		// a writer
		wg.Go(func() {
			if _, err := l.Append(fmt.Appendf(nil, "record-%d", i)); err != nil {
				t.Errorf("Append: %v", err)
				return
			}
		})

		// a reader
		wg.Go(func() {
			payload, err := l.Read(0)
			if err != nil {
				t.Errorf("Read: %v", err)
			}

			if !bytes.Equal(payload, want) {
				t.Errorf("payload %s does not match want %s", string(payload), string(want))
			}
		})
	}

	wg.Wait()
}

func BenchmarkAppend(b *testing.B) {
	l, _ := newTestLog(b)
	payload := []byte("some long entry to append\n")

	for b.Loop() {
		if _, err := l.Append(payload); err != nil {
			b.Fatal(err)
		}
	}

	l.Close()

}

func BenchmarkAppendSync(b *testing.B) {
	l, _ := newTestLog(b)
	payload := []byte("some long entry to append\n")

	for b.Loop() {
		if _, err := l.Append(payload); err != nil {
			b.Fatal(err)
		}

		if err := l.file.Sync(); err != nil {
			b.Fatal(err)
		}
	}

	l.Close()
}
