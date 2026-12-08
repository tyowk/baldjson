package bald

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func mustJSON(t *testing.T, src string) any {
	t.Helper()
	out, err := ToJSON([]byte(src))
	if err != nil {
		t.Fatalf("ToJSON(%q): %v", src, err)
	}
	var v any
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("invalid json %q from %q: %v", out, src, err)
	}
	return v
}

func TestScalarInference(t *testing.T) {
	src := `(
		a: 123 Main St;
		b: 007;
		c: 2026-12-08;
		d: -0;
		e: 1.5;
		f: 1e3;
		g: True;
		h: NIL;
		i: 1.2.3;
		j: application/json;
		k: user@example.com;
		l: hello, world?;
		m: "42";
		n: "";
	)`
	want := map[string]any{
		"a": "123 Main St", "b": "007", "c": "2026-12-08", "d": float64(0),
		"e": 1.5, "f": float64(1000), "g": true, "h": nil, "i": "1.2.3",
		"j": "application/json", "k": "user@example.com", "l": "hello, world?",
		"m": "42", "n": "",
	}
	if got := mustJSON(t, src); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestMultilineAndComments(t *testing.T) {
	src := "# top\n(\n bio: Software   engineer\n  who loves   syntax // trailing\n  and more;\n /* block */ x: 1; # end\n)"
	want := map[string]any{"bio": "Software engineer who loves syntax and more", "x": float64(1)}
	if got := mustJSON(t, src); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestRoots(t *testing.T) {
	cases := map[string]any{
		"":                      map[string]any{},
		"a: 1; b: x y;":         map[string]any{"a": float64(1), "b": "x y"},
		"[1; 2; three;]":        []any{float64(1), float64(2), "three"},
		"42":                    float64(42),
		"hello world":           "hello world",
		`"quoted: text"`:        "quoted: text",
		"()":                    map[string]any{},
		"[]":                    []any{},
		"\uFEFF(a: 1;)":         map[string]any{"a": float64(1)},
		`"my key": 1;`:          map[string]any{"my key": float64(1)},
		"(a: [(b: 1;); [c];];)": map[string]any{"a": []any{map[string]any{"b": float64(1)}, []any{"c"}}},
	}
	for src, want := range cases {
		if got := mustJSON(t, src); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %#v want %#v", src, got, want)
		}
	}
}

func TestEscapes(t *testing.T) {
	got := mustJSON(t, `(s: "a\"b\\c\nd\te\u00e9\ud83d\ude00\/";)`)
	want := map[string]any{"s": "a\"b\\c\nd\te\u00e9\U0001F600/"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestErrors(t *testing.T) {
	bad := []string{
		`(a: 1`,
		`(a: 1;`,
		`(a 1;)`,
		`(a: ;)`,
		`(a: "x;)`,
		`(a: 1; a: 2;)`,
		`(a: http://x;)`,
		`(a: "bad \q";)`,
		`(a: "\ud800";)`,
		`(a: "\u12";)`,
		`(a: 1;) extra`,
		`(a: 1 b: 2;)`,
		`[1; 2`,
		`[a: 1;]`,
		`(a: [1; 2);)`,
		`/* never closed`,
		"(a: \xff;)",
		`(: 1;)`,
		`)`,
		strings.Repeat("[", 600) + strings.Repeat("]", 600),
	}
	for _, src := range bad {
		if _, err := ToJSON([]byte(src)); err == nil {
			t.Errorf("expected error for %q", src)
		}
	}
}

func TestParseErrorPosition(t *testing.T) {
	_, err := ToJSON([]byte("(\n  a: 1;\n  b 2;\n)"))
	pe, ok := err.(*ParseError)
	if !ok || pe.Line != 3 {
		t.Fatalf("got %v", err)
	}
}

var nasty = []string{
	"", " ", "  ", " a", "a ", "a  b", "a\tb", "a\nb", "a\r\nb", "true", "TRUE", "null", "None", "nil",
	"42", "-1", "1.5e10", "007", "2026-12-08", "1.2.3", "a:b", "a;b", "(x)", "[x]", `"q"`, `a\b`,
	"# not a comment", "a # b", "a // b", "a /* b */ c", "http://x.com/a?b=c", "application/json",
	"user@example.com", "hello, world!", "100%", "$5", "&amp;", "<b>x</b>", "é", "日本語", "😀",
	"\u00a0", "a\u00a0b", "\u2028", "\u200b", "\x00", "\x1f", "\x7f", "-", "--", ".", "/", "//", "/*", "*/",
	"a/", "/a", "true story", "null pointer", "42 is the answer", "- item", "key: value",
}

func TestRoundTripStrings(t *testing.T) {
	for _, s := range nasty {
		in := map[string]any{"v": s, "a": []any{s, s}, s: s, "n": map[string]any{s: []any{s}}}
		for _, indent := range []int{0, 2, 4} {
			data, err := MarshalIndent(in, indent)
			if err != nil {
				t.Fatalf("%q: %v", s, err)
			}
			var out map[string]any
			if err := Unmarshal(data, &out); err != nil {
				t.Fatalf("%q indent %d: %v\n%s", s, indent, err, data)
			}
			if !reflect.DeepEqual(in, out) {
				t.Fatalf("%q indent %d mismatch\n%s\ngot %#v", s, indent, data, out)
			}
		}
	}
}

func TestRoundTripScalarRoots(t *testing.T) {
	for _, s := range nasty {
		data, err := Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		var out string
		if err := Unmarshal(data, &out); err != nil {
			t.Fatalf("%q: %v\n%s", s, err, data)
		}
		if out != s {
			t.Fatalf("%q != %q (%s)", out, s, data)
		}
	}
}

func TestBigNumbersPreserved(t *testing.T) {
	in := `{"id":9007199254740993,"f":1.10,"e":1E+2,"neg":-12345678901234567890}`
	b, err := FromJSON([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	back, err := ToJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":9007199254740993,"f":1.10,"e":1E+2,"neg":-12345678901234567890}`
	if string(back) != want {
		t.Fatalf("got %s want %s", back, want)
	}
	var s struct {
		ID int64 `json:"id"`
	}
	if err := Unmarshal(b, &s); err != nil || s.ID != 9007199254740993 {
		t.Fatalf("id %d err %v", s.ID, err)
	}
}

func TestKeyOrderPreserved(t *testing.T) {
	type S struct {
		Z int `json:"z"`
		A int `json:"a"`
		M int `json:"m"`
	}
	b, err := MarshalIndent(S{1, 2, 3}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "(z:1;a:2;m:3;)" {
		t.Fatalf("got %s", b)
	}
}

func TestFromJSONErrors(t *testing.T) {
	for _, in := range []string{``, `{`, `{"a":}`, `[1,]`, `{} {}`, `1 2`, strings.Repeat("[", 600) + strings.Repeat("]", 600)} {
		if _, err := FromJSON([]byte(in)); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

func TestStructRoundTrip(t *testing.T) {
	type Item struct {
		Name  string            `json:"name"`
		Tags  []string          `json:"tags"`
		Meta  map[string]any    `json:"meta"`
		Ptr   *string           `json:"ptr"`
		Extra map[string]string `json:"extra"`
	}
	s := "x"
	in := Item{Name: "a b: c", Tags: []string{"x", "", "true"}, Meta: map[string]any{"n": 1.5, "b": true, "z": nil}, Ptr: &s, Extra: map[string]string{}}
	b, err := Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Item
	if err := Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("got %#v want %#v\n%s", out, in, b)
	}
}

func TestCodecs(t *testing.T) {
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "(\n  a: 1;\n)\n" {
		t.Fatalf("got %q", buf.String())
	}
	dec := NewDecoder(&buf)
	var v map[string]any
	if err := dec.Decode(&v); err != nil || v["a"] != float64(1) {
		t.Fatalf("%v %v", v, err)
	}
	if err := dec.Decode(&v); err == nil {
		t.Fatal("expected EOF on second decode")
	}
}

func TestValid(t *testing.T) {
	if !Valid([]byte("(a: 1;)")) || Valid([]byte("(a: 1")) {
		t.Fatal("Valid misbehaves")
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"(a: 1;)", "[1;2;]", "a: b;", `"x"`, "# c\n(a: [b; (c: d;);];)", "(a: \"\\u00e9\";)"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		out, err := ToJSON([]byte(src))
		if err != nil {
			return
		}
		var v any
		if err := json.Unmarshal(out, &v); err != nil {
			t.Fatalf("invalid json %q from %q", out, src)
		}
		for _, indent := range []int{0, 2} {
			b, err := FromJSONIndent(out, indent)
			if err != nil {
				t.Fatalf("FromJSON failed for %q: %v", out, err)
			}
			back, err := ToJSON(b)
			if err != nil {
				t.Fatalf("reparse failed for %q: %v", b, err)
			}
			var v2 any
			if err := json.Unmarshal(back, &v2); err != nil || !reflect.DeepEqual(v, v2) {
				t.Fatalf("round trip mismatch for %q:\n%s\n%s", src, out, back)
			}
		}
	})
}

func FuzzString(f *testing.F) {
	for _, s := range nasty {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		s = strings.ToValidUTF8(s, "\uFFFD")
		in := map[string]any{"k": s, s: []any{s}}
		for _, indent := range []int{0, 2} {
			b, err := MarshalIndent(in, indent)
			if err != nil {
				t.Fatal(err)
			}
			var out map[string]any
			if err := Unmarshal(b, &out); err != nil {
				t.Fatalf("%q: %v\n%s", s, err, b)
			}
			if !reflect.DeepEqual(in, out) {
				t.Fatalf("%q mismatch\n%s\n%#v", s, b, out)
			}
		}
	})
}

func TestSampleFiles(t *testing.T) {
	var p struct {
		Name     string              `json:"name"`
		Age      int                 `json:"age"`
		Nickname *string             `json:"nickname"`
		Tags     []any               `json:"tags"`
		Bio      string              `json:"bio"`
		Greeting string              `json:"greeting"`
		Matrix   [][]int             `json:"matrix"`
		Address  map[string]any      `json:"address"`
		Config   map[string]any      `json:"config"`
		Contacts []map[string]string `json:"contacts"`
	}
	if err := UnmarshalFile("../.exs/sample.bald", &p); err != nil {
		t.Fatal(err)
	}
	if p.Name != "John Doe" || p.Age != 30 || p.Nickname != nil || len(p.Tags) != 5 || p.Tags[2] != "bald json user" {
		t.Fatalf("%+v", p)
	}
	if p.Bio != "Software engineer who loves clean syntax and hates unnecessary punctuation" {
		t.Fatalf("bio %q", p.Bio)
	}
	if p.Greeting != "Hello, \"world\"!\nWelcome to BaldJSON." || p.Matrix[2][2] != 9 || p.Address["zip"] != float64(12345) {
		t.Fatalf("%+v", p)
	}
	if p.Contacts[1]["email"] != "tono@miaw.com" || p.Config["server"].(map[string]any)["port"] != float64(4444) {
		t.Fatalf("%+v", p)
	}

	var simple map[string]any
	if err := UnmarshalFile("../.exs/simple.bald", &simple); err != nil {
		t.Fatal(err)
	}
	if simple["longassvalue"] != "hello this is a json clone support new line" || len(simple["array"].([]any)) != 5 {
		t.Fatalf("%#v", simple)
	}
}

func TestUnmarshalFileErrors(t *testing.T) {
	if err := UnmarshalFile("../.exs/missing.bald", new(any)); err == nil {
		t.Fatal("expected read error")
	}
	bad := t.TempDir() + "/bad.bald"
	if err := os.WriteFile(bad, []byte("(a 1;)"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := UnmarshalFile(bad, new(any))
	pe, ok := err.(*ParseError)
	if !ok || pe.File != bad || !strings.Contains(err.Error(), bad+":1:4") {
		t.Fatalf("got %v", err)
	}
}

func TestMarshalError(t *testing.T) {
	if _, err := Marshal(make(chan int)); err == nil {
		t.Fatal("expected marshal error")
	}
	if err := NewEncoder(&bytes.Buffer{}).Encode(func() {}); err == nil {
		t.Fatal("expected encode error")
	}
}

func TestHashStartsCommentInsideRawValue(t *testing.T) {
	if _, err := ToJSON([]byte("(a: foo#bar;\n b: 1;)")); err == nil {
		t.Fatal("expected error because the comment swallows the semicolon")
	}
	got := mustJSON(t, "(a: foo #bar\n baz;)")
	if !reflect.DeepEqual(got, map[string]any{"a": "foo baz"}) {
		t.Fatalf("%#v", got)
	}
}
