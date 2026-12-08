package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exec(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func TestCompileFromStdin(t *testing.T) {
	code, out, _ := exec(t, "(a: 1; b: x y;)", "-indent", "0", "-")
	if code != 0 || out != "{\"a\":1,\"b\":\"x y\"}\n" {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestReverse(t *testing.T) {
	code, out, _ := exec(t, `{"a":[1,"x y"]}`, "-json", "-indent", "0", "-")
	if code != 0 || out != "(a:[1;x y;];)\n" {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestValidate(t *testing.T) {
	if code, out, _ := exec(t, "(a: 1;)", "-validate", "-"); code != 0 || !strings.Contains(out, "valid") {
		t.Fatalf("code %d out %q", code, out)
	}
	if code, _, errs := exec(t, "(a 1;)", "-validate", "-"); code != 1 || !strings.Contains(errs, "-:1:4") {
		t.Fatalf("code %d err %q", code, errs)
	}
	if code, _, _ := exec(t, `{"a":`, "-json", "-validate", "-"); code != 1 {
		t.Fatalf("code %d", code)
	}
}

func TestFileInOut(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.bald")
	outp := filepath.Join(dir, "out.json")
	if err := os.WriteFile(in, []byte("a: 1;"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := exec(t, "", "-indent", "0", "-o", outp, in); code != 0 {
		t.Fatalf("code %d", code)
	}
	got, err := os.ReadFile(outp)
	if err != nil || string(got) != "{\"a\":1}\n" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestErrorsAndFlags(t *testing.T) {
	if code, _, _ := exec(t, ""); code != 2 {
		t.Fatalf("no args: %d", code)
	}
	if code, _, _ := exec(t, "", "-indent", "-1", "-"); code != 2 {
		t.Fatalf("negative indent: %d", code)
	}
	if code, _, _ := exec(t, "", "-nope"); code != 2 {
		t.Fatalf("bad flag: %d", code)
	}
	if code, _, errs := exec(t, "", "missing.bald"); code != 1 || !strings.Contains(errs, "cannot read") {
		t.Fatalf("missing file: %d %q", code, errs)
	}
	if code, out, _ := exec(t, "", "-version"); code != 0 || !strings.HasPrefix(out, "baldjson v") {
		t.Fatalf("version: %d %q", code, out)
	}
	txt := filepath.Join(t.TempDir(), "x.txt")
	if err := os.WriteFile(txt, []byte("a: 1;"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := exec(t, "", "-indent", "0", txt); code != 0 || out != "{\"a\":1}\n" || !strings.Contains(errs, "extension") {
		t.Fatalf("extension warning: %d %q %q", code, out, errs)
	}
}
