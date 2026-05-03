package parser

import (
	"fmt"
	"github.com/tyowk/baldjson/compile/ast"
	"github.com/tyowk/baldjson/compile/token"
	"strings"
)

type ParseError struct {
	Line    int
	Col     int
	Message string
}

func (e ParseError) Error() string {
	return fmt.Sprintf("line %d col %d: %s", e.Line, e.Col, e.Message)
}

type Parser struct {
	tokens []token.Token
	pos    int
	Errors []ParseError
}

func New(tokens []token.Token) *Parser {
	return &Parser{tokens: tokens, pos: 0}
}

func (p *Parser) ErrorStrings() []string {
	out := make([]string, len(p.Errors))
	for i, e := range p.Errors {
		out[i] = e.Error()
	}
	return out
}

func (p *Parser) peek() token.Token {
	if p.pos >= len(p.tokens) {
		return token.New(token.EOF, "", 0, 0)
	}
	return p.tokens[p.pos]
}

func (p *Parser) peekAt(offset int) token.Token {
	i := p.pos + offset
	if i >= len(p.tokens) {
		return token.New(token.EOF, "", 0, 0)
	}
	return p.tokens[i]
}

func (p *Parser) advance() token.Token {
	t := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return t
}

func (p *Parser) addError(tok token.Token, msg string) {
	p.Errors = append(p.Errors, ParseError{Line: tok.Line, Col: tok.Col, Message: msg})
}

func (p *Parser) expect(t token.Type) (token.Token, bool) {
	tok := p.peek()
	if tok.Type != t {
		p.addError(tok, fmt.Sprintf("expected '%s', got %s", t, describeToken(tok)))
		return tok, false
	}
	return p.advance(), true
}

func (p *Parser) skipSemicolons() {
	for p.peek().Type == token.SEMICOLON {
		p.advance()
	}
}

func isReserved(t token.Type) bool {
	switch t {
	case token.COLON, token.SEMICOLON, token.RPAREN, token.RBRACKET:
		return true
	}
	return false
}

func describeToken(tok token.Token) string {
	switch tok.Type {
	case token.LPAREN:
		return "reserved token '(' (start of object)"
	case token.RPAREN:
		return "reserved token ')' (end of object)"
	case token.LBRACKET:
		return "reserved token '[' (start of array)"
	case token.RBRACKET:
		return "reserved token ']' (end of array)"
	case token.COLON:
		return "reserved token ':' (key-value separator)"
	case token.SEMICOLON:
		return "reserved token ';' (statement terminator)"
	case token.EOF:
		return "end of file"
	default:
		return fmt.Sprintf("%s %q", tok.Type, tok.Literal)
	}
}

func (p *Parser) Parse() *ast.Document {
	doc := &ast.Document{}
	p.skipSemicolons()

	tok := p.peek()
	if tok.Type == token.EOF {
		doc.Root = &ast.Object{}
		return doc
	}

	if tok.Type == token.LPAREN {
		doc.Root = p.parseObject()
	} else if tok.Type == token.LBRACKET {
		doc.Root = p.parseArray()
	} else {
		doc.Root = p.parseBareObject()
	}

	p.skipSemicolons()
	if p.peek().Type != token.EOF {
		tok := p.peek()
		p.addError(tok, fmt.Sprintf("unexpected content after root value: %s", describeToken(tok)))
	}

	return doc
}

func (p *Parser) parseBareObject() *ast.Object {
	obj := &ast.Object{}
	for p.peek().Type != token.EOF {
		p.skipSemicolons()
		if p.peek().Type == token.EOF {
			break
		}
		pair := p.parsePair()
		if pair != nil {
			obj.Pairs = append(obj.Pairs, pair)
		}
	}
	return obj
}

func (p *Parser) parseObject() *ast.Object {
	p.advance()
	obj := &ast.Object{}

	for p.peek().Type != token.RPAREN && p.peek().Type != token.EOF {
		p.skipSemicolons()
		if p.peek().Type == token.RPAREN || p.peek().Type == token.EOF {
			break
		}

		if isReserved(p.peek().Type) {
			tok := p.peek()
			p.addError(tok, fmt.Sprintf("unexpected %s where a key was expected; keys must be identifiers or quoted strings", describeToken(tok)))
			p.advance()
			continue
		}

		pair := p.parsePair()
		if pair != nil {
			obj.Pairs = append(obj.Pairs, pair)
		}
	}

	p.expect(token.RPAREN)
	return obj
}

func (p *Parser) parsePair() *ast.Pair {
	tok := p.peek()

	switch tok.Type {
	case token.IDENT, token.STRING, token.NUMBER:

	case token.BOOL, token.NULL:

	default:
		p.addError(tok, fmt.Sprintf("expected a key (identifier or string), got %s", describeToken(tok)))
		p.advance()
		return nil
	}

	keyTok := p.advance()
	key := keyTok.Literal

	if _, ok := p.expect(token.COLON); !ok {

		p.syncToNextStatement()
		return nil
	}

	val := p.parseValue()

	if p.peek().Type == token.SEMICOLON {
		p.advance()
	}

	return &ast.Pair{Key: key, Value: val}
}

func (p *Parser) syncToNextStatement() {
	for {
		t := p.peek().Type
		if t == token.SEMICOLON || t == token.RPAREN || t == token.RBRACKET || t == token.EOF {
			if t == token.SEMICOLON {
				p.advance()
			}
			return
		}
		p.advance()
	}
}

func (p *Parser) isRawContinuation(offset int) bool {
	t := p.peekAt(offset)
	switch t.Type {
	case token.IDENT, token.STRING:

		return p.peekAt(offset+1).Type != token.COLON
	case token.NUMBER, token.BOOL, token.NULL:
		return true
	}
	return false
}

func (p *Parser) parseValue() ast.Node {
	tok := p.peek()

	if tok.Type == token.SEMICOLON || tok.Type == token.RPAREN || tok.Type == token.RBRACKET {
		return &ast.Null{}
	}

	if tok.Type == token.EOF {
		p.addError(tok, "unexpected end of file while reading value")
		return &ast.Null{}
	}

	if tok.Type == token.COLON {
		p.addError(tok, fmt.Sprintf("unexpected %s in value position; did you forget to add a value?", describeToken(tok)))
		p.advance()
		return &ast.Null{}
	}

	switch tok.Type {
	case token.LPAREN:
		return p.parseObject()

	case token.LBRACKET:
		return p.parseArray()

	case token.STRING:

		if !p.isRawContinuation(1) {
			p.advance()
			return &ast.String{Value: tok.Literal}
		}
		return p.parseRawValue()

	case token.NUMBER:
		if !p.isRawContinuation(1) {
			p.advance()
			return &ast.Number{Value: tok.Literal}
		}
		return p.parseRawValue()

	case token.BOOL:
		if !p.isRawContinuation(1) {
			p.advance()
			return &ast.Bool{Value: tok.Literal == "true"}
		}
		return p.parseRawValue()

	case token.NULL:
		if !p.isRawContinuation(1) {
			p.advance()
			return &ast.Null{}
		}
		return p.parseRawValue()

	case token.IDENT:
		return p.parseRawValue()

	default:
		p.addError(tok, fmt.Sprintf("unexpected %s in value position", describeToken(tok)))
		p.advance()
		return &ast.Null{}
	}
}

func (p *Parser) parseRawValue() ast.Node {
	var parts []string

loop:
	for {
		tok := p.peek()

		switch tok.Type {
		case token.EOF, token.SEMICOLON, token.RPAREN, token.RBRACKET, token.LPAREN, token.LBRACKET:
			break loop

		case token.COLON:

			p.addError(tok, "unexpected ':' inside a value; if your value contains colons, wrap it in quotes")
			break loop

		case token.IDENT, token.STRING:

			if p.peekAt(1).Type == token.COLON {
				break loop
			}
			if tok.Type == token.STRING {
				parts = append(parts, `"`+tok.Literal+`"`)
			} else {
				parts = append(parts, tok.Literal)
			}
			p.advance()

		case token.NUMBER, token.BOOL, token.NULL:
			parts = append(parts, tok.Literal)
			p.advance()

		default:

			p.addError(tok, fmt.Sprintf("unexpected %s inside value", describeToken(tok)))
			break loop
		}
	}

	return &ast.String{Value: strings.Join(parts, " ")}
}

func (p *Parser) parseArray() *ast.Array {
	p.advance()
	arr := &ast.Array{}

	for p.peek().Type != token.RBRACKET && p.peek().Type != token.EOF {
		p.skipSemicolons()
		if p.peek().Type == token.RBRACKET || p.peek().Type == token.EOF {
			break
		}

		if p.peek().Type == token.COLON {
			tok := p.peek()
			p.addError(tok, fmt.Sprintf("unexpected %s inside array; array items are separated by ';'", describeToken(tok)))
			p.advance()
			continue
		}

		item := p.parseArrayItem()
		if item != nil {
			arr.Items = append(arr.Items, item)
		}
	}

	p.expect(token.RBRACKET)
	return arr
}

func (p *Parser) parseArrayItem() ast.Node {
	tok := p.peek()

	switch tok.Type {
	case token.LPAREN:
		node := p.parseObject()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	case token.LBRACKET:
		node := p.parseArray()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	case token.STRING:
		if !p.isRawContinuation(1) {
			p.advance()
			if p.peek().Type == token.SEMICOLON {
				p.advance()
			}
			return &ast.String{Value: tok.Literal}
		}
		node := p.parseRawArrayValue()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	case token.NUMBER:
		if !p.isRawContinuation(1) {
			p.advance()
			if p.peek().Type == token.SEMICOLON {
				p.advance()
			}
			return &ast.Number{Value: tok.Literal}
		}
		node := p.parseRawArrayValue()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	case token.BOOL:
		if !p.isRawContinuation(1) {
			p.advance()
			if p.peek().Type == token.SEMICOLON {
				p.advance()
			}
			return &ast.Bool{Value: tok.Literal == "true"}
		}
		node := p.parseRawArrayValue()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	case token.NULL:
		if !p.isRawContinuation(1) {
			p.advance()
			if p.peek().Type == token.SEMICOLON {
				p.advance()
			}
			return &ast.Null{}
		}
		node := p.parseRawArrayValue()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	case token.IDENT:
		node := p.parseRawArrayValue()
		if p.peek().Type == token.SEMICOLON {
			p.advance()
		}
		return node

	default:
		p.addError(tok, fmt.Sprintf("unexpected %s as array item", describeToken(tok)))
		p.advance()
		return nil
	}
}

func (p *Parser) parseRawArrayValue() ast.Node {
	var parts []string

loop:
	for {
		tok := p.peek()

		switch tok.Type {
		case token.EOF, token.SEMICOLON, token.RBRACKET, token.RPAREN, token.LPAREN, token.LBRACKET:
			break loop

		case token.COLON:
			p.addError(tok, "unexpected ':' inside array item; if your value contains colons, wrap it in quotes")
			break loop

		case token.IDENT, token.STRING:
			if tok.Type == token.STRING {
				parts = append(parts, `"`+tok.Literal+`"`)
			} else {
				parts = append(parts, tok.Literal)
			}
			p.advance()

		case token.NUMBER, token.BOOL, token.NULL:
			parts = append(parts, tok.Literal)
			p.advance()

		default:
			p.addError(tok, fmt.Sprintf("unexpected %s inside array item", describeToken(tok)))
			break loop
		}
	}

	return &ast.String{Value: strings.Join(parts, " ")}
}
