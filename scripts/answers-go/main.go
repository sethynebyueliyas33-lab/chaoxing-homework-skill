// answers-go: pure flattening of an answers JSON file, ported from
// submit_written.py flatten_answers(). No network, no cookies, no
// submission — it only turns {"matching":[[..]],"mcq":[..],"fill":[..]}
// into the positional answer list and can sanity-check the count
// against the number of fields found on a page.
//
// Usage:
//
//	answers-go flatten        < answers.json   # one answer per line
//	answers-go check <fields> < answers.json   # count + verdict
//
// Exit codes: 0 ok, 1 verdict not ok (check), 2 usage / bad JSON.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

var sections = []string{"matching", "mcq", "fill"}

// maxInputBytes caps stdin: an answers file is a few KB of JSON, so
// anything past 16 MiB is a mistake or abuse, not input worth buffering
// whole into memory. A var so tests can shrink it.
var maxInputBytes int64 = 16 << 20

func readLimited(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxInputBytes {
		return nil, fmt.Errorf("input too large (limit %d bytes)", maxInputBytes)
	}
	return raw, nil
}

// pyStr renders a JSON value the way Python str() would for the types
// an answers file can hold: strings verbatim, bools True/False, None,
// integral floats without a decimal point (str(2.0) is "2.0" in Python,
// but JSON 2 decodes as float64(2) here and the answers file writes
// plain ints, so integral values print as ints to match str(2)).
func pyStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return x
	case float64:
		if x == math.Trunc(x) && !math.IsInf(x, 0) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'g', -1, 64)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = pyRepr(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func pyRepr(v any) string {
	if s, ok := v.(string); ok {
		return "'" + s + "'"
	}
	return pyStr(v)
}

// flattenAnswers mirrors flatten_answers(): sections in fixed order,
// list items joined with "/", scalars stringified. A section that is
// missing or not a list contributes nothing (deliberate hardening:
// Python would raise on a non-list section value).
func flattenAnswers(data map[string]any) []string {
	out := []string{}
	for _, section := range sections {
		items, ok := data[section].([]any)
		if !ok {
			continue
		}
		for _, item := range items {
			if list, ok := item.([]any); ok {
				parts := make([]string, len(list))
				for i, e := range list {
					parts[i] = pyStr(e)
				}
				out = append(out, strings.Join(parts, "/"))
			} else {
				out = append(out, pyStr(item))
			}
		}
	}
	return out
}

// verdict mirrors submit_written.py's guards: no fields on the page
// aborts; a count mismatch only warns (positional mapping, shorter
// list wins); equal counts are ok.
func verdict(fields, answers int) string {
	if fields == 0 {
		return "abort-no-fields"
	}
	if answers != fields {
		return "warn-mismatch"
	}
	return "ok"
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) < 1 || (args[0] != "flatten" && args[0] != "check") {
		fmt.Fprintln(stderr, "usage: answers-go flatten|check <fields>  (answers JSON on stdin)")
		return 2
	}
	fields := 0
	if args[0] == "check" {
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: answers-go check <fields>")
			return 2
		}
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 0 {
			fmt.Fprintln(stderr, "fields must be a non-negative integer")
			return 2
		}
		fields = n
	} else if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: answers-go flatten")
		return 2
	}
	raw, err := readLimited(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "read stdin:", err)
		return 2
	}
	var data map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&data); err != nil {
		fmt.Fprintln(stderr, "bad JSON:", err)
		return 2
	}
	answers := flattenAnswers(data)
	if args[0] == "flatten" {
		for _, a := range answers {
			fmt.Fprintln(stdout, a)
		}
		return 0
	}
	v := verdict(fields, len(answers))
	fmt.Fprintf(stdout, "count=%d verdict=%s\n", len(answers), v)
	if v != "ok" {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
