package lexer

import (
	"fmt"
	"github.com/tyowk/baldjson/compile/token"
	"strings"
	"unicode"
)

type Lexer struct {
	input  []rune
	pos    int
	line   int
	col    int
	Errors []string
}

func New(input string) *Lexer {
	return &Lexer{
		input: []rune(input),
		pos:   0,
		line:  1,
		col:   1,
	}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) peekAt(offset int) rune {
	p := l.pos + offset
	if p >= len(l.input) {
		return 0
	}
	return l.input[p]
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	ch := l.input[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *Lexer) skipWhitespaceAndNewlines() {
	for l.pos < len(l.input) {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *Lexer) skipLineComment() {
	for l.pos < len(l.input) && l.peek() != '\n' {
		l.advance()
	}
}

func (l *Lexer) skipBlockComment() {
	for l.pos < len(l.input) {
		if l.peek() == '*' && l.peekAt(1) == '/' {
			l.advance()
			l.advance()
			return
		}
		l.advance()
	}
	l.Errors = append(l.Errors, fmt.Sprintf("line %d: unterminated block comment", l.line))
}

func (l *Lexer) readString() token.Token {
	line, col := l.line, l.col
	l.advance()
	var sb strings.Builder
	for l.pos < len(l.input) {
		ch := l.peek()
		if ch == '"' {
			l.advance()
			break
		}
		if ch == '\\' {
			l.advance()
			esc := l.advance()
			switch esc {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case 'r':
				sb.WriteRune('\r')
			case '"':
				sb.WriteRune('"')
			case '\\':
				sb.WriteRune('\\')
			default:
				sb.WriteRune('\\')
				sb.WriteRune(esc)
			}
			continue
		}
		sb.WriteRune(l.advance())
	}
	return token.New(token.STRING, sb.String(), line, col)
}

func (l *Lexer) readNumber() token.Token {
	line, col := l.line, l.col
	var sb strings.Builder
	if l.peek() == '-' {
		sb.WriteRune(l.advance())
	}
	for l.pos < len(l.input) && (unicode.IsDigit(l.peek()) || l.peek() == '.' || l.peek() == 'e' || l.peek() == 'E' || l.peek() == '+' || l.peek() == '-') {
		sb.WriteRune(l.advance())
	}
	return token.New(token.NUMBER, sb.String(), line, col)
}

func (l *Lexer) readIdent() string {
	var sb strings.Builder
	for l.pos < len(l.input) {
		ch := l.peek()
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '-' || ch == '.' {
			sb.WriteRune(l.advance())
		} else {
			break
		}
	}
	return sb.String()
}

func (l *Lexer) Tokenize() []token.Token {
	var tokens []token.Token

	for {
		l.skipWhitespaceAndNewlines()
		if l.pos >= len(l.input) {
			tokens = append(tokens, token.New(token.EOF, "", l.line, l.col))
			break
		}

		ch := l.peek()
		line, col := l.line, l.col

		if ch == '/' {
			if l.peekAt(1) == '/' {
				l.advance()
				l.advance()
				l.skipLineComment()
				continue
			}
			if l.peekAt(1) == '*' {
				l.advance()
				l.advance()
				l.skipBlockComment()
				continue
			}
		}
		if ch == '#' {
			l.advance()
			l.skipLineComment()
			continue
		}

		switch ch {
		case '(':
			l.advance()
			tokens = append(tokens, token.New(token.LPAREN, "(", line, col))
		case ')':
			l.advance()
			tokens = append(tokens, token.New(token.RPAREN, ")", line, col))
		case '[':
			l.advance()
			tokens = append(tokens, token.New(token.LBRACKET, "[", line, col))
		case ']':
			l.advance()
			tokens = append(tokens, token.New(token.RBRACKET, "]", line, col))
		case ':':
			l.advance()
			tokens = append(tokens, token.New(token.COLON, ":", line, col))
		case ';':
			l.advance()
			tokens = append(tokens, token.New(token.SEMICOLON, ";", line, col))
		case '"':
			tokens = append(tokens, l.readString())
		default:
			if ch == '-' && unicode.IsDigit(l.peekAt(1)) {
				tokens = append(tokens, l.readNumber())
				continue
			}
			if unicode.IsDigit(ch) {
				tokens = append(tokens, l.readNumber())
				continue
			}
			if unicode.IsLetter(ch) || ch == '_' {
				ident := l.readIdent()
				switch strings.ToLower(ident) {
				case "true", "false":
					tokens = append(tokens, token.New(token.BOOL, strings.ToLower(ident), line, col))
				case "null", "nil", "none":
					tokens = append(tokens, token.New(token.NULL, "null", line, col))
				default:
					tokens = append(tokens, token.New(token.IDENT, ident, line, col))
				}
			} else {
				l.Errors = append(l.Errors, fmt.Sprintf("line %d col %d: unexpected character '%c'", line, col, ch))
				l.advance()
			}
		}
	}

	return tokens
}
