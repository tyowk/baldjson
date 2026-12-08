package bald

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/tyowk/baldjson/compile/emitter"
	"github.com/tyowk/baldjson/compile/parser"
)

const DefaultIndent = 4

type ParseError struct {
	File string
	Line int
	Col  int
	Msg  string
}

func (e *ParseError) Error() string {
	label := e.File
	if label == "" {
		label = "<input>"
	}
	return fmt.Sprintf("baldjson: %s:%d:%d: %s", label, e.Line, e.Col, e.Msg)
}

func compile(src []byte, filename string, indent int) ([]byte, error) {
	doc, err := parser.Parse(string(src))
	if err != nil {
		var pe *parser.Error
		if errors.As(err, &pe) {
			return nil, &ParseError{File: filename, Line: pe.Line, Col: pe.Col, Msg: pe.Msg}
		}
		return nil, err
	}
	out, err := emitter.Emit(doc, indent)
	if err != nil {
		return nil, fmt.Errorf("baldjson: emit: %w", err)
	}
	return []byte(out), nil
}

func ToJSON(src []byte) ([]byte, error) {
	return compile(src, "", 0)
}

func ToJSONIndent(src []byte, indent int) ([]byte, error) {
	return compile(src, "", indent)
}

func Valid(src []byte) bool {
	_, err := parser.Parse(string(src))
	return err == nil
}

func Unmarshal(data []byte, v any) error {
	out, err := compile(data, "", 0)
	if err != nil {
		return err
	}
	return json.Unmarshal(out, v)
}

func UnmarshalFile(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("baldjson: read file %q: %w", path, err)
	}
	out, err := compile(data, path, 0)
	if err != nil {
		return err
	}
	return json.Unmarshal(out, v)
}

func Marshal(v any) ([]byte, error) {
	return MarshalIndent(v, DefaultIndent)
}

func MarshalIndent(v any, indent int) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("baldjson: marshal to json: %w", err)
	}
	return FromJSONIndent(data, indent)
}

func FromJSON(data []byte) ([]byte, error) {
	return FromJSONIndent(data, DefaultIndent)
}

func FromJSONIndent(data []byte, indent int) ([]byte, error) {
	return fromJSON(data, indent)
}

type Decoder struct {
	r    io.Reader
	done bool
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r}
}

func (d *Decoder) Decode(v any) error {
	if d.done {
		return io.EOF
	}
	d.done = true
	data, err := io.ReadAll(d.r)
	if err != nil {
		return fmt.Errorf("baldjson: read: %w", err)
	}
	return Unmarshal(data, v)
}

type Encoder struct {
	w      io.Writer
	indent int
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w, indent: DefaultIndent}
}

func (e *Encoder) SetIndent(spaces int) {
	e.indent = spaces
}

func (e *Encoder) Encode(v any) error {
	data, err := MarshalIndent(v, e.indent)
	if err != nil {
		return err
	}
	_, err = e.w.Write(append(data, '\n'))
	return err
}
