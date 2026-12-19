package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
)

var fieldRe = regexp.MustCompile(`<(?:input|select|textarea)[^>]*\bname="([^"]+)"`)

// maxInputBytes caps stdin/file input: a saved form page is well under
// 16 MiB, so anything larger is not buffered whole into memory.
// A var so tests can shrink it.
var maxInputBytes int64 = 16 << 20

func readLimited(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxInputBytes {
		return nil, fmt.Errorf("input too large (limit %d bytes)", maxInputBytes)
	}
	return data, nil
}

func extractFields(html string) []string {
	matches := fieldRe.FindAllStringSubmatch(html, -1)
	names := []string{}
	seen := make(map[string]struct{}, len(matches))
	for _, m := range matches {
		name := m[1]
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	return names
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("htmlfields", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: htmlfields [--json] [file]")
		fs.PrintDefaults()
	}

	jsonOut := fs.Bool("json", false, "output field names as a JSON array")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return 2
	}

	var (
		data []byte
		err  error
	)
	if fs.NArg() == 1 {
		var f *os.File
		f, err = os.Open(fs.Arg(0))
		if err == nil {
			data, err = readLimited(f)
			f.Close()
		}
		if err != nil {
			fmt.Fprintf(stderr, "htmlfields: %v\n", err)
			fs.Usage()
			return 2
		}
	} else {
		data, err = readLimited(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "htmlfields: %v\n", err)
			fs.Usage()
			return 2
		}
	}

	fields := extractFields(string(data))
	if *jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(fields); err != nil {
			fmt.Fprintf(stderr, "htmlfields: %v\n", err)
			return 2
		}
		return 0
	}

	for _, name := range fields {
		fmt.Fprintln(stdout, name)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
