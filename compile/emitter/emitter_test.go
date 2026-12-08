package emitter

import (
	"strings"
	"testing"

	"github.com/tyowk/baldjson/compile/ast"
)

func sample() *ast.Document {
	return &ast.Document{Root: &ast.Object{Pairs: []ast.Pair{
		{Key: "s", Value: &ast.String{Value: "a\"b\n\x01\x7f é"}},
		{Key: "n", Value: &ast.Number{Value: "1.50"}},
		{Key: "t", Value: &ast.Bool{Value: true}},
		{Key: "f", Value: &ast.Bool{Value: false}},
		{Key: "z", Value: &ast.Null{}},
		{Key: "a", Value: &ast.Array{Items: []ast.Node{&ast.Number{Value: "1"}, &ast.Array{}}}},
		{Key: "o", Value: &ast.Object{}},
	}}}
}

func TestCompact(t *testing.T) {
	got, err := Emit(sample(), 0)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":"a\"b\n\u0001\u007f é","n":1.50,"t":true,"f":false,"z":null,"a":[1,[]],"o":{}}`
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}

func TestPretty(t *testing.T) {
	got, err := Emit(&ast.Document{Root: &ast.Array{Items: []ast.Node{&ast.Object{Pairs: []ast.Pair{{Key: "k", Value: &ast.Null{}}}}}}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := "[\n  {\n    \"k\": null\n  }\n]"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestErrors(t *testing.T) {
	if _, err := Emit(nil, 0); err == nil {
		t.Fatal("nil document")
	}
	if _, err := Emit(&ast.Document{}, 0); err == nil {
		t.Fatal("nil root")
	}
	if _, err := Emit(&ast.Document{Root: &ast.Document{}}, 0); err == nil || !strings.Contains(err.Error(), "unknown node") {
		t.Fatalf("unknown node: %v", err)
	}
}
