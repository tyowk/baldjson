package parser

import (
	"strings"
	"testing"

	"github.com/tyowk/baldjson/compile/ast"
)

func TestIsNumber(t *testing.T) {
	yes := []string{"0", "-0", "1", "-12", "1.5", "0.1", "1e5", "1E+5", "1e-5", "10.25e3"}
	no := []string{"", "-", "01", "007", "1.", ".5", "1e", "1e+", "+1", "1-2", "1.2.3", "0x1", "١٢", "1 2", "NaN", "Infinity"}
	for _, s := range yes {
		if !IsNumber(s) {
			t.Errorf("%q should be a number", s)
		}
	}
	for _, s := range no {
		if IsNumber(s) {
			t.Errorf("%q should not be a number", s)
		}
	}
}

func TestIsReserved(t *testing.T) {
	for _, s := range []string{"true", "FALSE", "Null", "nil", "NONE"} {
		if !IsReserved(s) {
			t.Errorf("%q should be reserved", s)
		}
	}
	for _, s := range []string{"", "truee", "yes", "no"} {
		if IsReserved(s) {
			t.Errorf("%q should not be reserved", s)
		}
	}
}

func TestParseKinds(t *testing.T) {
	doc, err := Parse("(s: hi there; n: 4; b: false; z: nil; a: [1;]; o: (x: y;);)")
	if err != nil {
		t.Fatal(err)
	}
	obj := doc.Root.(*ast.Object)
	want := []struct {
		key  string
		kind ast.NodeKind
	}{
		{"s", ast.KindString}, {"n", ast.KindNumber}, {"b", ast.KindBool},
		{"z", ast.KindNull}, {"a", ast.KindArray}, {"o", ast.KindObject},
	}
	if len(obj.Pairs) != len(want) {
		t.Fatalf("got %d pairs", len(obj.Pairs))
	}
	for i, w := range want {
		if obj.Pairs[i].Key != w.key || obj.Pairs[i].Value.Kind() != w.kind {
			t.Errorf("pair %d: %s %s", i, obj.Pairs[i].Key, obj.Pairs[i].Value.Kind())
		}
	}
	if doc.Kind() != ast.KindDocument {
		t.Error("document kind")
	}
}

func TestErrorPositions(t *testing.T) {
	cases := []struct {
		src       string
		line, col int
		contains  string
	}{
		{"(a: 1;\n b 2;)", 2, 4, "expected ':'"},
		{"(a: \"x", 1, 5, "unterminated string"},
		{"(a: 1;", 1, 7, "unterminated object"},
		{"[1;", 1, 4, "unterminated array"},
		{"/* x", 1, 1, "unterminated block comment"},
		{"(a: 1; a: 2;)", 1, 8, "duplicate key"},
		{"(a: http://x;)", 1, 9, "wrap the value in quotes"},
		{"(a: ;)", 1, 5, "missing value"},
		{"(a: \"\\q\";)", 1, 8, "invalid escape"},
		{"(a: 1;) x", 1, 9, "after the root value"},
	}
	for _, c := range cases {
		_, err := Parse(c.src)
		pe, ok := err.(*Error)
		if !ok {
			t.Errorf("%q: got %v", c.src, err)
			continue
		}
		if pe.Line != c.line || pe.Col != c.col || !strings.Contains(pe.Msg, c.contains) {
			t.Errorf("%q: got %d:%d %q", c.src, pe.Line, pe.Col, pe.Msg)
		}
		if !strings.HasPrefix(pe.Error(), "line ") {
			t.Errorf("error format %q", pe.Error())
		}
	}
}

func TestDepthLimit(t *testing.T) {
	ok := strings.Repeat("[", MaxDepth) + strings.Repeat("]", MaxDepth)
	if _, err := Parse(ok); err != nil {
		t.Fatalf("depth %d should parse: %v", MaxDepth, err)
	}
	bad := strings.Repeat("[", MaxDepth+1) + strings.Repeat("]", MaxDepth+1)
	if _, err := Parse(bad); err == nil {
		t.Fatal("expected depth error")
	}
}

func TestInvalidUTF8(t *testing.T) {
	if _, err := Parse("(a: \xff;)"); err == nil {
		t.Fatal("expected error")
	}
}
