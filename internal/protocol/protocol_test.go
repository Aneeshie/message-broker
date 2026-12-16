package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

var errWrite = errors.New("write failed")

// errAny marks test cases that expect an error but have no sentinel to match.
var errAny = errors.New("any error")

// limitWriter accepts up to limit bytes in total, then fails with err.
// It records everything it accepted so tests can inspect partial writes.
type limitWriter struct {
	limit int
	err   error
	buf   bytes.Buffer
}

func (w *limitWriter) Write(p []byte) (int, error) {
	room := w.limit - w.buf.Len()
	if len(p) <= room {
		return w.buf.Write(p)
	}
	n, _ := w.buf.Write(p[:max(room, 0)])
	return n, w.err
}

func makeFrame(payload []byte) []byte {
	buf := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(buf[:4], uint32(len(payload)))
	copy(buf[4:], payload)
	return buf
}

func header(n uint32) []byte {
	return binary.BigEndian.AppendUint32(nil, n)
}

func checkErr(t *testing.T, fn string, got, want error) {
	t.Helper()
	switch {
	case want == nil && got != nil:
		t.Fatalf("%s: unexpected error: %v", fn, got)
	case want == errAny && got == nil:
		t.Fatalf("%s: expected an error, got nil", fn)
	case want != nil && want != errAny && !errors.Is(got, want):
		t.Fatalf("%s: error = %v, want %v", fn, got, want)
	}
}

func TestWriteFrame(t *testing.T) {
	tests := []struct {
		name        string
		payload     []byte
		limit       int // bytes the writer accepts before failing; -1 = unlimited
		wantWritten []byte
		wantErr     error
	}{
		{
			name:        "valid payload",
			payload:     []byte("hello"),
			limit:       -1,
			wantWritten: makeFrame([]byte("hello")),
		},
		{
			name:        "empty payload",
			payload:     []byte{},
			limit:       -1,
			wantWritten: []byte{0, 0, 0, 0},
		},
		{
			name:        "nil payload",
			payload:     nil,
			limit:       -1,
			wantWritten: []byte{0, 0, 0, 0},
		},
		{
			name:        "binary payload",
			payload:     []byte{0x00, 0xff, 0x00, 0x7f},
			limit:       -1,
			wantWritten: makeFrame([]byte{0x00, 0xff, 0x00, 0x7f}),
		},
		{
			name:        "payload exceeds max size writes nothing",
			payload:     make([]byte, MaxPayloadSize+1),
			limit:       -1,
			wantWritten: []byte{},
			wantErr:     errAny,
		},
		{
			name:        "writer fails immediately",
			payload:     []byte("hello"),
			limit:       0,
			wantWritten: []byte{},
			wantErr:     errWrite,
		},
		{
			name:        "short write during header",
			payload:     []byte("hello"),
			limit:       2,
			wantWritten: []byte{0, 0},
			wantErr:     errWrite,
		},
		{
			name:        "short write during payload",
			payload:     []byte("hello"),
			limit:       6,
			wantWritten: []byte{0, 0, 0, 5, 'h', 'e'},
			wantErr:     errWrite,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit := tt.limit
			if limit < 0 {
				limit = int(^uint(0) >> 1)
			}
			w := &limitWriter{limit: limit, err: errWrite}

			err := WriteFrame(w, tt.payload)
			checkErr(t, "WriteFrame()", err, tt.wantErr)

			if !bytes.Equal(w.buf.Bytes(), tt.wantWritten) {
				t.Errorf("WriteFrame() wrote %v, want %v", w.buf.Bytes(), tt.wantWritten)
			}
		})
	}
}

func TestWriteFrameMaxSize(t *testing.T) {
	payload := bytes.Repeat([]byte{0xab}, MaxPayloadSize)
	var buf bytes.Buffer

	if err := WriteFrame(&buf, payload); err != nil {
		t.Fatalf("WriteFrame() at exactly MaxPayloadSize: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), makeFrame(payload)) {
		t.Fatal("WriteFrame() at MaxPayloadSize produced wrong bytes")
	}
}

func TestReadFrame(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		trickle bool // deliver 1 byte per Read(), like a slow network
		want    []byte
		wantErr error
	}{
		{
			name:  "valid frame",
			input: makeFrame([]byte("world")),
			want:  []byte("world"),
		},
		{
			name:    "valid frame with trickle reader",
			input:   makeFrame([]byte("trickle-data")),
			trickle: true,
			want:    []byte("trickle-data"),
		},
		{
			name:  "empty payload frame",
			input: makeFrame([]byte{}),
			want:  []byte{},
		},
		{
			name:    "empty stream returns io.EOF",
			input:   []byte{},
			wantErr: io.EOF,
		},
		{
			name:    "truncated header returns io.ErrUnexpectedEOF",
			input:   []byte{0, 0, 5},
			wantErr: io.ErrUnexpectedEOF,
		},
		{
			name:    "truncated payload returns io.ErrUnexpectedEOF",
			input:   append(header(5), "hi"...),
			wantErr: io.ErrUnexpectedEOF,
		},
		{
			name:    "header only, payload missing",
			input:   header(5),
			wantErr: io.EOF,
		},
		{
			name:    "length exceeds max size",
			input:   header(MaxPayloadSize + 1),
			wantErr: errAny,
		},
		{
			// Must be rejected before allocating ~4 GiB.
			name:    "length is max uint32",
			input:   header(^uint32(0)),
			wantErr: errAny,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r io.Reader = bytes.NewReader(tt.input)
			if tt.trickle {
				r = iotest.OneByteReader(r)
			}

			got, err := ReadFrame(r)
			checkErr(t, "ReadFrame()", err, tt.wantErr)

			if tt.wantErr == nil && !bytes.Equal(got, tt.want) {
				t.Errorf("ReadFrame() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadFramePropagatesReaderError(t *testing.T) {
	errRead := errors.New("connection reset")
	r := io.MultiReader(bytes.NewReader(header(5)), iotest.ErrReader(errRead))

	if _, err := ReadFrame(r); !errors.Is(err, errRead) {
		t.Fatalf("ReadFrame() error = %v, want %v", err, errRead)
	}
}

func TestReadFrameMaxSize(t *testing.T) {
	payload := bytes.Repeat([]byte{0xcd}, MaxPayloadSize)

	got, err := ReadFrame(bytes.NewReader(makeFrame(payload)))
	if err != nil {
		t.Fatalf("ReadFrame() at exactly MaxPayloadSize: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("ReadFrame() at MaxPayloadSize returned wrong payload")
	}
}

func TestReadFrameDoesNotOverread(t *testing.T) {
	stream := append(makeFrame([]byte("one")), "trailing"...)
	r := bytes.NewReader(stream)

	if _, err := ReadFrame(r); err != nil {
		t.Fatalf("ReadFrame(): %v", err)
	}
	rest, _ := io.ReadAll(r)
	if string(rest) != "trailing" {
		t.Errorf("bytes after frame = %q, want %q", rest, "trailing")
	}
}

func TestWriteAndReadRoundTrip(t *testing.T) {
	var wire bytes.Buffer
	messages := [][]byte{
		[]byte("first frame"),
		[]byte(""),
		[]byte("second frame with binary \x00\xff bytes"),
	}

	for _, msg := range messages {
		if err := WriteFrame(&wire, msg); err != nil {
			t.Fatalf("WriteFrame(%q): %v", msg, err)
		}
	}

	for _, want := range messages {
		got, err := ReadFrame(&wire)
		if err != nil {
			t.Fatalf("ReadFrame(): %v", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("round-trip mismatch: got %q, want %q", got, want)
		}
	}

	if _, err := ReadFrame(&wire); !errors.Is(err, io.EOF) {
		t.Errorf("ReadFrame() on drained stream = %v, want io.EOF", err)
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte("hello"))
	f.Add([]byte{0x00, 0xff, 0x00})

	f.Fuzz(func(t *testing.T, payload []byte) {
		var wire bytes.Buffer
		if err := WriteFrame(&wire, payload); err != nil {
			t.Fatalf("WriteFrame(): %v", err)
		}
		got, err := ReadFrame(&wire)
		if err != nil {
			t.Fatalf("ReadFrame(): %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("round-trip mismatch: got %q, want %q", got, payload)
		}
	})
}

// FuzzReadFrame feeds arbitrary bytes to ReadFrame: it must never panic,
// and any payload it returns must respect MaxPayloadSize.
func FuzzReadFrame(f *testing.F) {
	f.Add(makeFrame([]byte("hello")))
	f.Add([]byte{0, 0, 5})
	f.Add(header(^uint32(0)))

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := ReadFrame(bytes.NewReader(data))
		if err == nil && len(got) > MaxPayloadSize {
			t.Fatalf("ReadFrame() returned %d bytes, over MaxPayloadSize", len(got))
		}
	})
}
