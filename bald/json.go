package bald

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

var reservedWords = map[string]bool{
	"true": true, "false": true,
	"null": true, "nil": true, "none": true,
}

func needsQuoting(s string) bool {
	if s == "" {
		return true
	}
	if reservedWords[strings.ToLower(s)] {
		return true
	}
	if looksLikeNumber(s) {
		return true
	}
	for _, r := range s {
		if r == ';' || r == ':' || r == '(' || r == ')' || r == '[' || r == ']' || r == '"' || r == '\\' {
			return true
		}
		if r < 0x20 {
			return true
		}
	}
	return false
}

func looksLikeNumber(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '-' {
		i++
	}
	if i >= len(s) {
		return false
	}
	if !unicode.IsDigit(rune(s[i])) {
		return false
	}
	for i < len(s) {
		c := s[i]
		if !unicode.IsDigit(rune(c)) && c != '.' && c != 'e' && c != 'E' && c != '+' && c != '-' {
			return false
		}
		i++
	}
	return true
}

func quoteString(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\t':
			sb.WriteString(`\t`)
		case '\r':
			sb.WriteString(`\r`)
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func writeValue(sb *strings.Builder, v any, indent, depth int) {
	switch val := v.(type) {
	case nil:
		sb.WriteString("null")

	case bool:
		if val {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}

	case float64:
		sb.WriteString(formatNumber(val))

	case string:
		if needsQuoting(val) {
			sb.WriteString(quoteString(val))
		} else {
			sb.WriteString(val)
		}

	case map[string]any:
		writeObject(sb, val, indent, depth)

	case []any:
		writeArray(sb, val, indent, depth)

	default:
		sb.WriteString(fmt.Sprintf("%v", v))
	}
}

func writeObject(sb *strings.Builder, obj map[string]any, indent, depth int) {
	if len(obj) == 0 {
		sb.WriteString("()")
		return
	}

	pad := strings.Repeat(" ", indent*depth)
	inner := strings.Repeat(" ", indent*(depth+1))
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	sb.WriteString("(\n")
	for _, k := range keys {
		sb.WriteString(inner)
		if needsQuoting(k) {
			sb.WriteString(quoteString(k))
		} else {
			sb.WriteString(k)
		}
		sb.WriteString(": ")
		writeValue(sb, obj[k], indent, depth+1)
		sb.WriteString(";\n")
	}
	sb.WriteString(pad)
	sb.WriteString(")")
}

func writeArray(sb *strings.Builder, arr []any, indent, depth int) {
	if len(arr) == 0 {
		sb.WriteString("[]")
		return
	}

	pad := strings.Repeat(" ", indent*depth)
	inner := strings.Repeat(" ", indent*(depth+1))

	sb.WriteString("[\n")
	for _, item := range arr {
		sb.WriteString(inner)
		writeValue(sb, item, indent, depth+1)
		sb.WriteString(";\n")
	}
	sb.WriteString(pad)
	sb.WriteString("]")
}

func formatNumber(f float64) string {
	if math.IsInf(f, 1) {
		return "null"
	}
	if math.IsInf(f, -1) {
		return "null"
	}
	if math.IsNaN(f) {
		return "null"
	}
	if f == math.Trunc(f) && f >= math.MinInt64 && f <= math.MaxInt64 {
		return fmt.Sprintf("%d", int64(f))
	}
	return fmt.Sprintf("%g", f)
}
