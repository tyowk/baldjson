package parser

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/tyowk/baldjson/compile/ast"
)

const MaxDepth = 512

const eof rune = -1

type Error struct {
	Line int
	Col  int
	Msg  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("line %d col %d: %s", e.Line, e.Col, e.Msg)
}

type parser struct {
	src   []rune
	pos   int
	line  int
	col   int
	depth int
}

func Parse(src string) (doc *ast.Document, err error) {
	if !utf8.ValidString(src) {
		return nil, &Error{Line: 1, Col: 1, Msg: "input is not valid UTF-8"}
	}
	src = strings.TrimPrefix(src, "\uFEFF")
	p := &parser{src: []rune(src), line: 1, col: 1}
	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			doc, err = nil, pe
		}
	}()
	return &ast.Document{Root: p.parseRoot()}, nil
}

func IsNumber(s string) bool {
	n := len(s)
	i := 0
	if i < n && s[i] == '-' {
		i++
	}
	if i >= n {
		return false
	}
	switch {
	case s[i] == '0':
		i++
	case s[i] >= '1' && s[i] <= '9':
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	default:
		return false
	}
	if i < n && s[i] == '.' {
		i++
		start := i
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < n && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	return i == n
}

func IsReserved(s string) bool {
	switch strings.ToLower(s) {
	case "true", "false", "null", "nil", "none":
		return true
	}
	return false
}

func (p *parser) peek() rune {
	if p.pos >= len(p.src) {
		return eof
	}
	return p.src[p.pos]
}

func (p *parser) peekAt(n int) rune {
	if p.pos+n >= len(p.src) {
		return eof
	}
	return p.src[p.pos+n]
}

func (p *parser) next() rune {
	if p.pos >= len(p.src) {
		return eof
	}
	r := p.src[p.pos]
	p.pos++
	if r == '\n' {
		p.line++
		p.col = 1
	} else {
		p.col++
	}
	return r
}

func (p *parser) failAt(line, col int, format string, args ...any) {
	panic(&Error{Line: line, Col: col, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) fail(format string, args ...any) {
	p.failAt(p.line, p.col, format, args...)
}

func describe(r rune) string {
	if r == eof {
		return "end of input"
	}
	return fmt.Sprintf("%q", r)
}

func isSpecial(r rune) bool {
	switch r {
	case ':', ';', '(', ')', '[', ']', '"':
		return true
	}
	return false
}

func (p *parser) atComment() bool {
	switch p.peek() {
	case '#':
		return true
	case '/':
		n := p.peekAt(1)
		return n == '/' || n == '*'
	}
	return false
}

func (p *parser) skipComment() {
	if p.peek() == '#' || p.peekAt(1) == '/' {
		for p.peek() != eof && p.peek() != '\n' {
			p.next()
		}
		return
	}
	line, col := p.line, p.col
	p.next()
	p.next()
	for p.peek() != eof {
		if p.peek() == '*' && p.peekAt(1) == '/' {
			p.next()
			p.next()
			return
		}
		p.next()
	}
	p.failAt(line, col, "unterminated block comment")
}

func (p *parser) skipSpace() {
	for {
		r := p.peek()
		switch {
		case r == eof:
			return
		case unicode.IsSpace(r):
			p.next()
		case p.atComment():
			p.skipComment()
		default:
			return
		}
	}
}

func (p *parser) skipSeparators() {
	for {
		p.skipSpace()
		if p.peek() != ';' {
			return
		}
		p.next()
	}
}

func (p *parser) enter() {
	p.depth++
	if p.depth > MaxDepth {
		p.fail("nesting is deeper than %d levels", MaxDepth)
	}
}

func (p *parser) leave() {
	p.depth--
}

func (p *parser) parseRoot() ast.Node {
	p.skipSpace()
	if p.peek() == eof {
		return &ast.Object{}
	}
	var root ast.Node
	switch p.peek() {
	case '(':
		root = p.parseObject()
	case '[':
		root = p.parseArray()
	default:
		save := *p
		isObject := p.looksLikeKey()
		*p = save
		if isObject {
			root = p.parseBareObject()
		} else {
			root = p.parseValue()
		}
	}
	p.skipSeparators()
	if p.peek() != eof {
		p.fail("unexpected %s after the root value", describe(p.peek()))
	}
	return root
}

func (p *parser) looksLikeKey() bool {
	if p.peek() == '"' {
		p.readQuoted()
	} else if p.readBare() == "" {
		return false
	}
	p.skipSpace()
	return p.peek() == ':'
}

func (p *parser) parseBareObject() *ast.Object {
	obj := &ast.Object{}
	seen := map[string]struct{}{}
	for {
		p.skipSeparators()
		if p.peek() == eof {
			return obj
		}
		p.parsePair(obj, seen, eof)
	}
}

func (p *parser) parseObject() *ast.Object {
	p.enter()
	p.next()
	obj := &ast.Object{}
	seen := map[string]struct{}{}
	for {
		p.skipSeparators()
		switch p.peek() {
		case ')':
			p.next()
			p.leave()
			return obj
		case eof:
			p.fail("unterminated object, missing ')'")
		}
		p.parsePair(obj, seen, ')')
	}
}

func (p *parser) parsePair(obj *ast.Object, seen map[string]struct{}, closer rune) {
	line, col := p.line, p.col
	key := p.parseKey()
	if _, dup := seen[key]; dup {
		p.failAt(line, col, "duplicate key %q", key)
	}
	seen[key] = struct{}{}
	p.skipSpace()
	if p.peek() != ':' {
		p.fail("expected ':' after key %q, found %s", key, describe(p.peek()))
	}
	p.next()
	val := p.parseValue()
	obj.Pairs = append(obj.Pairs, ast.Pair{Key: key, Value: val})
	p.skipSpace()
	switch p.peek() {
	case ';':
		p.next()
	case closer:
	default:
		p.fail("expected ';' after value of key %q, found %s", key, describe(p.peek()))
	}
}

func (p *parser) parseKey() string {
	if p.peek() == '"' {
		return p.readQuoted()
	}
	key := p.readBare()
	if key == "" {
		p.fail("expected a key, found %s", describe(p.peek()))
	}
	return key
}

func (p *parser) readBare() string {
	var sb strings.Builder
	for {
		r := p.peek()
		if r == eof || unicode.IsSpace(r) || isSpecial(r) || p.atComment() {
			return sb.String()
		}
		sb.WriteRune(r)
		p.next()
	}
}

func (p *parser) parseArray() *ast.Array {
	p.enter()
	p.next()
	arr := &ast.Array{}
	for {
		p.skipSeparators()
		switch p.peek() {
		case ']':
			p.next()
			p.leave()
			return arr
		case eof:
			p.fail("unterminated array, missing ']'")
		}
		arr.Items = append(arr.Items, p.parseValue())
		p.skipSpace()
		switch p.peek() {
		case ';':
			p.next()
		case ']':
		default:
			p.fail("expected ';' or ']' after array item, found %s", describe(p.peek()))
		}
	}
}

func (p *parser) parseValue() ast.Node {
	p.skipSpace()
	switch r := p.peek(); r {
	case eof:
		p.fail("unexpected end of input, expected a value")
	case '(':
		return p.parseObject()
	case '[':
		return p.parseArray()
	case '"':
		return &ast.String{Value: p.readQuoted()}
	case ';', ')', ']', ':':
		p.fail("missing value, found %s", describe(r))
	}
	return p.parseRaw()
}

func (p *parser) parseRaw() ast.Node {
	var sb strings.Builder
	pending := false
	for {
		r := p.peek()
		switch {
		case r == eof || r == ';' || r == ')' || r == ']':
			return classify(sb.String())
		case r == '(' || r == '[' || r == ':' || r == '"':
			p.fail("unexpected %s in an unquoted value, wrap the value in quotes", describe(r))
		case p.atComment():
			p.skipComment()
			pending = true
		case unicode.IsSpace(r):
			p.next()
			pending = true
		default:
			if pending && sb.Len() > 0 {
				sb.WriteByte(' ')
			}
			pending = false
			sb.WriteRune(r)
			p.next()
		}
	}
}

func classify(text string) ast.Node {
	switch strings.ToLower(text) {
	case "true":
		return &ast.Bool{Value: true}
	case "false":
		return &ast.Bool{Value: false}
	case "null", "nil", "none":
		return &ast.Null{}
	}
	if IsNumber(text) {
		return &ast.Number{Value: text}
	}
	return &ast.String{Value: text}
}

func (p *parser) readQuoted() string {
	line, col := p.line, p.col
	p.next()
	var sb strings.Builder
	for {
		r := p.peek()
		switch r {
		case eof:
			p.failAt(line, col, "unterminated string")
		case '"':
			p.next()
			return sb.String()
		case '\\':
			p.next()
			p.readEscape(&sb)
		default:
			sb.WriteRune(r)
			p.next()
		}
	}
}

func (p *parser) readEscape(sb *strings.Builder) {
	esc := p.peek()
	if esc == eof {
		p.fail("unterminated escape sequence")
	}
	p.next()
	switch esc {
	case 'n':
		sb.WriteByte('\n')
	case 't':
		sb.WriteByte('\t')
	case 'r':
		sb.WriteByte('\r')
	case 'b':
		sb.WriteByte('\b')
	case 'f':
		sb.WriteByte('\f')
	case '/':
		sb.WriteByte('/')
	case '\\':
		sb.WriteByte('\\')
	case '"':
		sb.WriteByte('"')
	case 'u':
		r1 := p.readHex4()
		if !utf16.IsSurrogate(r1) {
			sb.WriteRune(r1)
			return
		}
		if r1 >= 0xDC00 || p.peek() != '\\' || p.peekAt(1) != 'u' {
			p.fail("invalid surrogate in \\u escape")
		}
		p.next()
		p.next()
		r2 := p.readHex4()
		combined := utf16.DecodeRune(r1, r2)
		if combined == utf8.RuneError {
			p.fail("invalid surrogate pair in \\u escape")
		}
		sb.WriteRune(combined)
	default:
		p.fail("invalid escape sequence \\%c", esc)
	}
}

func (p *parser) readHex4() rune {
	var v rune
	for i := 0; i < 4; i++ {
		r := p.peek()
		var d rune
		switch {
		case r >= '0' && r <= '9':
			d = r - '0'
		case r >= 'a' && r <= 'f':
			d = r - 'a' + 10
		case r >= 'A' && r <= 'F':
			d = r - 'A' + 10
		default:
			p.fail("invalid \\u escape, expected 4 hex digits")
		}
		v = v<<4 | d
		p.next()
	}
	return v
}
