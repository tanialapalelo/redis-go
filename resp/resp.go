package resp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Type byte // SimpleString '+', Error '-', Integer ':', BulkString '$', Array '*'
type Value struct {
	Type  Type
	Str   string
	Int   int64
	Array []Value
	Null  bool
}

const (
	SimpleString Type = '+'
	Error        Type = '-'
	Integer      Type = ':'
	BulkString   Type = '$'
	Array        Type = '*'
)

var ErrProtocol = errors.New("resp: protocol error")

func Bulk(s string) Value {
	return Value{Type: BulkString, Str: s}
}

func Arr(vs ...Value) Value {
	return Value{Type: Array, Array: vs}
}

func Simple(s string) Value {
	return Value{Type: SimpleString, Str: s}
}

func Err(msg string) Value {
	return Value{Type: Error, Str: msg}
}

func Int(n int64) Value {
	return Value{Type: Integer, Int: n}
}

func NullBulk() Value {
	return Value{Type: BulkString, Null: true}
}

func readLine(r *bufio.Reader) (string, error) {
	s, err := r.ReadString('\n')
	if errors.Is(err, io.EOF) {
		return "", io.ErrUnexpectedEOF
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(s, "\r\n"), nil
}

func Read(r *bufio.Reader) (Value, error) {
	prefix, err := r.ReadByte()
	if err != nil {
		return Value{}, err
	}
	switch Type(prefix) {
	case SimpleString:
		s, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		return Value{Type: SimpleString, Str: s}, nil

	case Error:
		s, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		return Value{Type: Error, Str: s}, nil

	case Integer:
		s, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return Value{}, err
		}
		return Value{Type: Integer, Int: i}, nil

	case BulkString:
		s, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		length, err := strconv.Atoi(s)
		if err != nil {
			return Value{}, err
		}
		if length == -1 {
			return Value{Type: BulkString, Null: true}, nil
		}

		buf := make([]byte, length+2) // +2 for \r\n
		if _, err := io.ReadFull(r, buf); err != nil {
			if errors.Is(err, io.EOF) {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		return Value{Type: BulkString, Str: string(buf[:length])}, nil

	case Array:
		s, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return Value{}, err
		}
		if n < 0 {
			return Value{}, fmt.Errorf("negative array length: %d", n)
		}
		items := make([]Value, 0, n)
		for i := 0; i < n; i++ {
			item, err := Read(r)

			if errors.Is(err, io.EOF) {
				return Value{}, io.ErrUnexpectedEOF
			}

			if err != nil {
				return Value{}, err
			}
			items = append(items, item)

		}
		return Value{Type: Array, Array: items}, nil

	default:
		return Value{}, fmt.Errorf("unexpected RESP type: %w", ErrProtocol)
	}

}

func Write(w io.Writer, v Value) error {

	switch v.Type {
	case SimpleString:
		_, err := fmt.Fprintf(w, "+%s\r\n", v.Str)
		return err
	case Error:
		_, err := fmt.Fprintf(w, "-%s\r\n", v.Str)
		return err
	case Integer:
		_, err := fmt.Fprintf(w, ":%d\r\n", v.Int)
		return err
	case BulkString:
		if v.Null {
			_, err := fmt.Fprintf(w, "$%d\r\n", -1)
			return err
		}
		_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n", len(v.Str), v.Str)
		return err
	case Array:
		_, err := fmt.Fprintf(w, "*%d\r\n", len(v.Array))
		if err != nil {
			return err
		}
		for _, item := range v.Array {
			err := Write(w, item)
			if err != nil {
				return err
			}
		}
		return nil
	default:
		return nil
	}
}
