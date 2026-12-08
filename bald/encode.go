package bald

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/tyowk/baldjson/compile/emitter"
	"github.com/tyowk/baldjson/compile/parser"
)

type writer struct {
	sb     strings.Builder
	indent int
}

func fromJSON(data []byte, indent int) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	w := &writer{indent: indent}
	if err := w.value(dec, 0); err != nil {
		return nil, fmt.Errorf("baldjson: parse input json: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("unexpected data after top-level value")
		}
		return nil, fmt.Errorf("baldjson: parse input json: %w", err)
	}
	return []byte(w.sb.String()), nil
}

func (w *writer) newline(depth int) {
	if w.indent <= 0 {
		return
	}
	w.sb.WriteByte('\n')
	w.sb.WriteString(strings.Repeat(" ", w.indent*depth))
}

func (w *writer) value(dec *json.Decoder, depth int) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch t := tok.(type) {
	case json.Delim:
		if depth >= parser.MaxDepth {
			return fmt.Errorf("nesting is deeper than %d levels", parser.MaxDepth)
		}
		if t == '{' {
			return w.object(dec, depth)
		}
		return w.array(dec, depth)
	case string:
		w.sb.WriteString(encodeValue(t))
	case json.Number:
		w.sb.WriteString(t.String())
	case bool:
		if t {
			w.sb.WriteString("true")
		} else {
			w.sb.WriteString("false")
		}
	case nil:
		w.sb.WriteString("null")
	default:
		return fmt.Errorf("unexpected token %v", tok)
	}
	return nil
}

func (w *writer) object(dec *json.Decoder, depth int) error {
	if !dec.More() {
		if _, err := dec.Token(); err != nil {
			return err
		}
		w.sb.WriteString("()")
		return nil
	}
	w.sb.WriteByte('(')
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := tok.(string)
		if !ok {
			return fmt.Errorf("unexpected object key %v", tok)
		}
		w.newline(depth + 1)
		w.sb.WriteString(encodeKey(key))
		w.sb.WriteByte(':')
		if w.indent > 0 {
			w.sb.WriteByte(' ')
		}
		if err := w.value(dec, depth+1); err != nil {
			return err
		}
		w.sb.WriteByte(';')
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	w.newline(depth)
	w.sb.WriteByte(')')
	return nil
}

func (w *writer) array(dec *json.Decoder, depth int) error {
	if !dec.More() {
		if _, err := dec.Token(); err != nil {
			return err
		}
		w.sb.WriteString("[]")
		return nil
	}
	w.sb.WriteByte('[')
	for dec.More() {
		w.newline(depth + 1)
		if err := w.value(dec, depth+1); err != nil {
			return err
		}
		w.sb.WriteByte(';')
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	w.newline(depth)
	w.sb.WriteByte(']')
	return nil
}

func quote(s string) string {
	var sb strings.Builder
	emitter.Quote(&sb, s)
	return sb.String()
}

func needsValueQuote(s string) bool {
	if s == "" || parser.IsReserved(s) || parser.IsNumber(s) {
		return true
	}
	if strings.Contains(s, "//") || strings.Contains(s, "/*") {
		return true
	}
	prev := rune(0)
	for i, r := range s {
		if r == ' ' && (i == 0 || prev == ' ') {
			return true
		}
		if r != ' ' && !unicode.IsPrint(r) {
			return true
		}
		switch r {
		case ':', ';', '(', ')', '[', ']', '"', '\\', '#':
			return true
		}
		prev = r
	}
	return prev == ' '
}

func encodeValue(s string) string {
	if needsValueQuote(s) {
		return quote(s)
	}
	return s
}

func needsKeyQuote(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' && r != '.' {
			return true
		}
	}
	return false
}

func encodeKey(s string) string {
	if needsKeyQuote(s) {
		return quote(s)
	}
	return s
}
