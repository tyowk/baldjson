package bald

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/tyowk/baldjson/compile/emitter"
	"github.com/tyowk/baldjson/compile/lexer"
	"github.com/tyowk/baldjson/compile/parser"
	"io"
	"os"
	"strings"
)

type ParseError struct {
	File   string
	Errors []string
}

type Decoder struct {
	r   io.Reader
	buf []byte
}

type Encoder struct {
	w      io.Writer
	indent int
}

func (e *ParseError) Error() string {
	label := e.File
	if label == "" {
		label = "<input>"
	}
	return fmt.Sprintf("baldjson: %d error(s) in %s:\n  %s", len(e.Errors), label, strings.Join(e.Errors, "\n  "))
}

func compile(src []byte, filename string, indent int) ([]byte, error) {
	l := lexer.New(string(src))
	tokens := l.Tokenize()
	if len(l.Errors) > 0 {
		return nil, &ParseError{File: filename, Errors: l.Errors}
	}

	p := parser.New(tokens)
	doc := p.Parse()
	if len(p.Errors) > 0 {
		return nil, &ParseError{File: filename, Errors: p.ErrorStrings()}
	}

	out, err := emitter.Emit(doc, indent)
	if err != nil {
		return nil, fmt.Errorf("baldjson: emit: %w", err)
	}
	return []byte(out), nil
}

func ToJSON(src []byte) ([]byte, error) {
	expanded, err := compile(src, "", 2)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, expanded); err != nil {
		return nil, fmt.Errorf("baldjson: compact json: %w", err)
	}
	return buf.Bytes(), nil
}

func ToJSONIndent(src []byte, indent int) ([]byte, error) {
	return compile(src, "", indent)
}

func Unmarshal(data []byte, v any) error {
	jsonBytes, err := ToJSON(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonBytes, v)
}

func UnmarshalFile(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("baldjson: read file %q: %w", path, err)
	}
	jsonBytes, err := compile(data, path, 2)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonBytes, v)
}

func Marshal(v any) ([]byte, error) {
	jsonBytes, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("baldjson: marshal to json: %w", err)
	}
	return FromJSON(jsonBytes)
}

func MarshalIndent(v any, indent int) ([]byte, error) {
	jsonBytes, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("baldjson: marshal to json: %w", err)
	}
	return fromJSONIndent(jsonBytes, indent)
}

func FromJSON(jsonBytes []byte) ([]byte, error) {
	return fromJSONIndent(jsonBytes, 4)
}

func fromJSONIndent(jsonBytes []byte, indent int) ([]byte, error) {
	var v any
	if err := json.Unmarshal(jsonBytes, &v); err != nil {
		return nil, fmt.Errorf("baldjson: parse input json: %w", err)
	}
	var sb strings.Builder
	writeValue(&sb, v, indent, 0)
	sb.WriteByte('\n')
	return []byte(sb.String()), nil
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r}
}

func (d *Decoder) Decode(v any) error {
	if d.buf == nil {
		var err error
		d.buf, err = io.ReadAll(d.r)
		if err != nil {
			return fmt.Errorf("baldjson: read: %w", err)
		}
	}
	return Unmarshal(d.buf, v)
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w, indent: 4}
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
