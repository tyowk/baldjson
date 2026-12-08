package emitter

import (
	"fmt"
	"strings"

	"github.com/tyowk/baldjson/compile/ast"
)

func Emit(doc *ast.Document, indent int) (string, error) {
	if doc == nil || doc.Root == nil {
		return "", fmt.Errorf("empty document")
	}
	e := &emitter{indent: indent}
	if err := e.node(doc.Root, 0); err != nil {
		return "", err
	}
	return e.sb.String(), nil
}

type emitter struct {
	sb     strings.Builder
	indent int
}

func (e *emitter) newline(depth int) {
	if e.indent <= 0 {
		return
	}
	e.sb.WriteByte('\n')
	e.sb.WriteString(strings.Repeat(" ", e.indent*depth))
}

func (e *emitter) node(n ast.Node, depth int) error {
	switch v := n.(type) {
	case *ast.Object:
		return e.object(v, depth)
	case *ast.Array:
		return e.array(v, depth)
	case *ast.String:
		Quote(&e.sb, v.Value)
	case *ast.Number:
		e.sb.WriteString(v.Value)
	case *ast.Bool:
		if v.Value {
			e.sb.WriteString("true")
		} else {
			e.sb.WriteString("false")
		}
	case *ast.Null:
		e.sb.WriteString("null")
	default:
		return fmt.Errorf("unknown node type %T", n)
	}
	return nil
}

func (e *emitter) object(o *ast.Object, depth int) error {
	if len(o.Pairs) == 0 {
		e.sb.WriteString("{}")
		return nil
	}
	e.sb.WriteByte('{')
	for i, pair := range o.Pairs {
		if i > 0 {
			e.sb.WriteByte(',')
		}
		e.newline(depth + 1)
		Quote(&e.sb, pair.Key)
		e.sb.WriteByte(':')
		if e.indent > 0 {
			e.sb.WriteByte(' ')
		}
		if err := e.node(pair.Value, depth+1); err != nil {
			return err
		}
	}
	e.newline(depth)
	e.sb.WriteByte('}')
	return nil
}

func (e *emitter) array(a *ast.Array, depth int) error {
	if len(a.Items) == 0 {
		e.sb.WriteString("[]")
		return nil
	}
	e.sb.WriteByte('[')
	for i, item := range a.Items {
		if i > 0 {
			e.sb.WriteByte(',')
		}
		e.newline(depth + 1)
		if err := e.node(item, depth+1); err != nil {
			return err
		}
	}
	e.newline(depth)
	e.sb.WriteByte(']')
	return nil
}

func Quote(sb *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		default:
			if r < 0x20 || r == 0x7f {
				sb.WriteString(`\u00`)
				sb.WriteByte(hex[r>>4])
				sb.WriteByte(hex[r&0xF])
			} else {
				sb.WriteRune(r)
			}
		}
	}
	sb.WriteByte('"')
}
