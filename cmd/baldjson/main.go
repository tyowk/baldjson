package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tyowk/baldjson/bald"
)

const version = "0.3.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("baldjson", flag.ContinueOnError)
	fs.SetOutput(stderr)
	output := fs.String("o", "", "output file (default: stdout)")
	indent := fs.Int("indent", 2, "indentation spaces, 0 for compact output")
	validate := fs.Bool("validate", false, "validate only, don't output")
	showVersion := fs.Bool("version", false, "print version")
	reverse := fs.Bool("json", false, "convert JSON to BaldJSON instead")
	fs.Usage = func() { usage(fs, stderr) }

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "baldjson v%s\n", version)
		return 0
	}

	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	input := fs.Arg(0)

	if *indent < 0 {
		fmt.Fprintln(stderr, "error: -indent must not be negative")
		return 2
	}

	data, err := readInput(input, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "error: cannot read input: %v\n", err)
		return 1
	}

	var out []byte
	if *reverse {
		out, err = bald.FromJSONIndent(data, *indent)
	} else {
		if input != "-" && !strings.HasSuffix(input, ".bald") {
			fmt.Fprintf(stderr, "warning: %q does not have a .bald extension\n", input)
		}
		out, err = bald.ToJSONIndent(data, *indent)
		var pe *bald.ParseError
		if errors.As(err, &pe) {
			pe.File = input
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if *validate {
		fmt.Fprintf(stdout, "%s is valid\n", filepath.Base(input))
		return 0
	}

	out = append(out, '\n')
	if *output == "" {
		if _, err := stdout.Write(out); err != nil {
			fmt.Fprintf(stderr, "error: writing output: %v\n", err)
			return 1
		}
		return 0
	}
	if err := os.WriteFile(*output, out, 0o644); err != nil {
		fmt.Fprintf(stderr, "error: writing output: %v\n", err)
		return 1
	}
	fmt.Fprintf(stderr, "wrote %s\n", *output)
	return 0
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

func usage(fs *flag.FlagSet, w io.Writer) {
	fmt.Fprintf(w, `BaldJSON v%s

Usage:
  baldjson [flags] <file.bald|->          compile BaldJSON to JSON
  baldjson --json [flags] <file.json|->   convert JSON to BaldJSON

Flags:
`, version)
	fs.PrintDefaults()
	fmt.Fprint(w, `
Format:
  Objects   ( key: value; key2: value2; )
  Arrays    [ item; item; [ nested; ] ]
  Strings   unquoted text until ';' or "quoted" with escapes
  Numbers   42  3.14  -1  1e5
  Booleans  true / false
  Null      null / nil / none
  Comments  // line   /* block */   # hash

Unquoted values cannot contain : ; ( ) [ ] or ", wrap them in quotes.
`)
}
