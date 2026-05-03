package emitter

import (
	"encoding/json"
	"fmt"
	"github.com/tyowk/baldjson/compile/ast"
	"strconv"
	"strings"
)

func Emit(doc *ast.Document, indent int) (string, error) {
	val, err := emitNode(doc.Root, indent, 0)
	if err != nil {
		return "", err
	}
	return val, nil
}

func emitNode(node ast.Node, indent, depth int) (string, error) {
	switch n := node.(type) {
	case *ast.Object:
		return emitObject(n, indent, depth)
	case *ast.Array:
		return emitArray(n, indent, depth)
	case *ast.String:
		return emitString(n.Value), nil
	case *ast.Number:
		return n.Value, nil
	case *ast.Bool:
		if n.Value {
			return "true", nil
		}
		return "false", nil
	case *ast.Null:
		return "null", nil
	default:
		return "null", fmt.Errorf("unknown node type: %T", node)
	}
}

func emitObject(obj *ast.Object, indent, depth int) (string, error) {
	if len(obj.Pairs) == 0 {
		return "{}", nil
	}

	prefix := strings.Repeat(" ", indent*depth)
	innerPrefix := strings.Repeat(" ", indent*(depth+1))

	var sb strings.Builder
	sb.WriteString("{\n")

	for i, pair := range obj.Pairs {
		val, err := emitNode(pair.Value, indent, depth+1)
		if err != nil {
			return "", err
		}
		sb.WriteString(innerPrefix)
		sb.WriteString(emitString(pair.Key))
		sb.WriteString(": ")
		sb.WriteString(val)
		if i < len(obj.Pairs)-1 {
			sb.WriteString(",")
		}
		sb.WriteString("\n")
	}

	sb.WriteString(prefix)
	sb.WriteString("}")
	return sb.String(), nil
}

func emitArray(arr *ast.Array, indent, depth int) (string, error) {
	if len(arr.Items) == 0 {
		return "[]", nil
	}

	prefix := strings.Repeat(" ", indent*depth)
	innerPrefix := strings.Repeat(" ", indent*(depth+1))

	var sb strings.Builder
	sb.WriteString("[\n")

	for i, item := range arr.Items {
		val, err := emitNode(item, indent, depth+1)
		if err != nil {
			return "", err
		}
		sb.WriteString(innerPrefix)
		sb.WriteString(val)
		if i < len(arr.Items)-1 {
			sb.WriteString(",")
		}
		sb.WriteString("\n")
	}

	sb.WriteString(prefix)
	sb.WriteString("]")
	return sb.String(), nil
}

func emitString(s string) string {

	b, err := json.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return string(b)
}
