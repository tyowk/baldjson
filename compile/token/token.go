package token

type Type string

const (
	ILLEGAL Type = "ILLEGAL"
	EOF     Type = "EOF"
	COMMENT Type = "COMMENT"

	IDENT  Type = "IDENT"
	STRING Type = "STRING"
	NUMBER Type = "NUMBER"
	BOOL   Type = "BOOL"
	NULL   Type = "NULL"

	COLON     Type = ":"
	SEMICOLON Type = ";"
	LPAREN    Type = "("
	RPAREN    Type = ")"
	LBRACKET  Type = "["
	RBRACKET  Type = "]"

	RAW_VALUE Type = "RAW_VALUE"
)

type Token struct {
	Type    Type
	Literal string
	Line    int
	Col     int
}

func New(t Type, lit string, line, col int) Token {
	return Token{Type: t, Literal: lit, Line: line, Col: col}
}
