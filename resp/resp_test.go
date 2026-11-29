package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestReadArrayOfBulk(t *testing.T) {
	input := "*2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n"
	r := bufio.NewReader(strings.NewReader(input))
	got, err := Read(r)
	if err != nil {
		t.Fatal(err)
	}
	want := Arr(Bulk("ECHO"), Bulk("hi"))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

}

func TestReadCleanEOF(t *testing.T) {
	input := ""
	r := bufio.NewReader(strings.NewReader(input))
	_, err := Read(r)

	if !errors.Is(err, io.EOF) {
		t.Fatalf("got err %v, want io.EOF", err)
	}
}

func TestReadPartial(t *testing.T) {
	input := "*2\r\n"
	r := bufio.NewReader(strings.NewReader(input))
	got, err := Read(r)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got err %v, want io.ErrUnexpectedEOF", err)
	}
	want := Value{}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// newReader wraps a string so tests can feed it to Read.
func newReader(s string) *bufio.Reader {
	return bufio.NewReader(strings.NewReader(s))
}

// ---------- Bulk strings ----------

func TestReadBulkString(t *testing.T) {
	// Arrange
	r := newReader("$5\r\nhello\r\n")

	// Act
	got, err := Read(r)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := Bulk("hello"); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReadEmptyBulkString(t *testing.T) {
	r := newReader("$0\r\n\r\n")

	got, err := Read(r)

	if err != nil {
		t.Fatal(err)
	}
	if want := Bulk(""); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReadNullBulkString(t *testing.T) {
	r := newReader("$-1\r\n")

	got, err := Read(r)

	if err != nil {
		t.Fatal(err)
	}
	if want := (Value{Type: BulkString, Null: true}); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// The content may contain \r\n. The length ("$4") decides where it ends.
func TestReadBulkStringContainingCRLF(t *testing.T) {
	r := newReader("$4\r\na\r\nb\r\n")

	got, err := Read(r)

	if err != nil {
		t.Fatal(err)
	}
	if want := Bulk("a\r\nb"); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// Two bulk strings in a row on the same reader.
// If the trailing \r\n of the first one is not consumed, the second read breaks.
func TestReadTwoBulkStringsInARow(t *testing.T) {
	r := newReader("$2\r\nhi\r\n$3\r\nyou\r\n")

	first, err := Read(r)
	if err != nil {
		t.Fatal(err)
	}
	if want := Bulk("hi"); !reflect.DeepEqual(first, want) {
		t.Fatalf("first: got %+v, want %+v", first, want)
	}

	second, err := Read(r)
	if err != nil {
		t.Fatal(err)
	}
	if want := Bulk("you"); !reflect.DeepEqual(second, want) {
		t.Fatalf("second: got %+v, want %+v", second, want)
	}

	// Nothing is left, and we are between messages, so this is a clean EOF.
	if _, err := Read(r); !errors.Is(err, io.EOF) {
		t.Fatalf("third: got err %v, want io.EOF", err)
	}
}

// ---------- Arrays ----------

func TestReadEmptyArray(t *testing.T) {
	r := newReader("*0\r\n")

	got, err := Read(r)

	if err != nil {
		t.Fatal(err)
	}
	// Written out explicitly: Arr() with no arguments gives a nil slice,
	// but Read gives an empty slice, and reflect.DeepEqual tells them apart.
	if want := (Value{Type: Array, Array: []Value{}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// An array inside an array: [[a], b]
func TestReadNestedArray(t *testing.T) {
	r := newReader("*2\r\n*1\r\n$1\r\na\r\n$1\r\nb\r\n")

	got, err := Read(r)

	if err != nil {
		t.Fatal(err)
	}
	want := Arr(Arr(Bulk("a")), Bulk("b"))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReadArrayWithNullBulkString(t *testing.T) {
	r := newReader("*2\r\n$-1\r\n$1\r\nx\r\n")

	got, err := Read(r)

	if err != nil {
		t.Fatal(err)
	}
	want := Arr(Value{Type: BulkString, Null: true}, Bulk("x"))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// ---------- Input that ends in the MIDDLE of a message ----------
//
// Rule: once the first byte (the type label) has been read, any EOF means
// the message was cut off, so Read must return io.ErrUnexpectedEOF
// (and an empty Value). Each row below is one cut-off message.

func TestReadTruncated(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"bulk: only the label", "$"},
		{"bulk: length without CRLF", "$5"},
		{"bulk: length, but zero content bytes", "$5\r\n"},
		{"bulk: only part of the content", "$5\r\nhel"},
		{"array: length without CRLF", "*2"},
		{"array: no elements at all", "*2\r\n"},
		{"array: second element missing", "*2\r\n$1\r\na\r\n"},
		{"array: second bulk has zero content bytes", "*2\r\n$1\r\na\r\n$3\r\n"},
		{"array: second bulk has partial content", "*2\r\n$1\r\na\r\n$3\r\nb"},
		{"nested array cut off", "*1\r\n*1\r\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Read(newReader(tc.input))

			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("got err %v, want io.ErrUnexpectedEOF", err)
			}
			if !reflect.DeepEqual(got, Value{}) {
				t.Fatalf("got %+v, want empty Value", got)
			}
		})
	}
}

// ---------- Invalid input (not an EOF problem) ----------

func TestReadInvalidLength(t *testing.T) {
	r := newReader("$abc\r\n")

	_, err := Read(r)

	if err == nil {
		t.Fatal("got nil error, want an error")
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, want an error that is not an EOF", err)
	}
}

func TestReadUnknownType(t *testing.T) {
	r := newReader("?hello\r\n")

	_, err := Read(r)

	if err == nil {
		t.Fatal("got nil error, want an error")
	}
}

func TestReadArrayMissingItems(t *testing.T) {
	input := "*2\r\n"
	r := bufio.NewReader(strings.NewReader(input))
	_, err := Read(r)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got err %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestReadGarbage(t *testing.T) {
	input := "hello\r\n"
	r := bufio.NewReader(strings.NewReader(input))
	_, err := Read(r)
	if !errors.Is(err, ErrProtocol) {
		t.Fatalf("got err %v, want ErrProtocol", err)
	}
}

// ---------- Write + Read round trip ----------
//
// Whatever Write puts on the wire, Read must turn back into the same Value.

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		v    Value
	}{
		{"simple string", Simple("OK")},
		{"error", Err("ERR x")},
		{"integer", Int(42)},
		{"negative integer", Int(-7)},
		{"bulk with spaces and CRLF", Bulk("a b\r\nc")},
		{"empty bulk", Bulk("")},
		{"null bulk", NullBulk()},
		// Written out explicitly: Arr() gives a nil slice, but Read gives an
		// empty slice, and reflect.DeepEqual tells them apart.
		{"empty array", Value{Type: Array, Array: []Value{}}},
		{"array of bulk and integer", Arr(Bulk("x"), Int(1))},
		{"array with null bulk", Arr(NullBulk(), Bulk("x"))},
		{"nested array", Arr(Arr(Bulk("a")), Bulk("b"))},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer

			if err := Write(&buf, tc.v); err != nil {
				t.Fatalf("Write: %v", err)
			}
			got, err := Read(bufio.NewReader(&buf))
			if err != nil {
				t.Fatalf("Read: %v", err)
			}

			if !reflect.DeepEqual(got, tc.v) {
				t.Fatalf("got %+v, want %+v", got, tc.v)
			}
		})
	}
}
