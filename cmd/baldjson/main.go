package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/tyowk/baldjson/bald"
	"github.com/tyowk/baldjson/compile/emitter"
	"github.com/tyowk/baldjson/compile/lexer"
	"github.com/tyowk/baldjson/compile/parser"
	"os"
	"path/filepath"
	"strings"
)

const version = "MIAW"

func main() {
	var (
		outputFlag   = flag.String("o", "", "output file (default: stdout)")
		indentFlag   = flag.Int("indent", 2, "JSON indentation spaces")
		validateFlag = flag.Bool("validate", false, "validate only, don't output")
		versionFlag  = flag.Bool("version", false, "print version")
		reverseFlag  = flag.Bool("json", false, "convert JSON to BaldJSON instead")
	)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, `
BaldJSON Compiler v`+version+`
a human-friendly JSON-like format (maybe)

Usage:
  baldjson [flags] <file.bald>          compile .bald to JSON
  baldjson --json [flags] <file>        convert JSON to .bald

Flags:`)
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Format overview:
  Objects   : ( key: value; key2: value2; )
  Arrays    : [ item; item; [ nested; ] ]
  Strings   : unquoted multi-word/multi-line until ;  OR  "quoted"
  Numbers   : 42  3.14  -1
  Booleans  : true / false
  Null      : null / nil / none
  Comments  : // line    /* block */    # hash

Reserved tokens ( ) [ ] : ; cannot appear unquoted in value or key position.

Go library:
  import "github.com/tyowk/baldjson/bald"

  bald.Unmarshal(data, &v)       // .bald bytes to Go value
  bald.Marshal(v)                // Go value    to .bald bytes
  bald.ToJSON(data)              // .bald bytes to JSON bytes
  bald.FromJSON(data)            // JSON bytes  to .bald bytes
  bald.NewDecoder(r).Decode(&v)  // streaming decode
  bald.NewEncoder(w).Encode(v)   // streaming encode`)
	}
	flag.Parse()

	if *versionFlag {
		fmt.Printf("baldjson v%s\n", version)
		return
	}

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	inputFile := args[0]

	if *reverseFlag {
		data, err := os.ReadFile(inputFile)
		if err != nil {
			fatalf("cannot read file: %v", err)
		}
		out, err := bald.FromJSON(data)
		if err != nil {
			fatalf("from-json: %v", err)
		}
		writeOutput(*outputFlag, out)
		return
	}

	if !strings.HasSuffix(inputFile, ".bald") {
		fmt.Fprintf(os.Stderr, "warning: %q does not have .bald extension\n", inputFile)
	}

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fatalf("cannot read file: %v", err)
	}

	l := lexer.New(string(data))
	tokens := l.Tokenize()
	if len(l.Errors) > 0 {
		fmt.Fprintf(os.Stderr, "lexer errors in %s:\n", inputFile)
		for _, e := range l.Errors {
			fmt.Fprintf(os.Stderr, "  %s\n", e)
		}
		os.Exit(1)
	}

	p := parser.New(tokens)
	doc := p.Parse()
	if len(p.Errors) > 0 {
		fmt.Fprintf(os.Stderr, "parse errors in %s:\n", inputFile)
		for _, e := range p.Errors {
			fmt.Fprintf(os.Stderr, "  %s\n", e.Error())
		}
		os.Exit(1)
	}

	if *validateFlag {
		fmt.Printf("dw, %s is valid BaldJSON\n", filepath.Base(inputFile))
		return
	}
	jsonStr, err := emitter.Emit(doc, *indentFlag)
	if err != nil {
		fatalf("emit: %v", err)
	}
	jsonOut := []byte(jsonStr)
	if !json.Valid(jsonOut) {
		fatalf("internal error: emitted invalid JSON, dont report a bug\n%s", jsonStr)
	}

	writeOutput(*outputFlag, append(jsonOut, '\n'))
}

func writeOutput(path string, data []byte) {
	if path != "" {
		if err := os.WriteFile(path, data, 0644); err != nil {
			fatalf("writing output: %v", err)
		}
		fmt.Fprintf(os.Stderr, "wrote %s\n", path)
	} else {
		os.Stdout.Write(data)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
