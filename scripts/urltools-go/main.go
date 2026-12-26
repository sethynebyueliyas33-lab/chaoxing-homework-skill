// Command urltools is a small generic URL utility: it masks sensitive
// query parameters in a URL and extracts well-known ID parameters.
// It is the Go counterpart of mask() and parse_ids() in ../_common.py,
// with one deliberate difference: enc/standardEnc values are never
// printed, only reported as present (masked). Values stop at &, #
// (fragment) and ; (alternate separator) so masking never swallows
// the fragment or a following parameter.
package main

import (
	"fmt"
	"os"
	"regexp"
)

// Masking requires a parameter boundary (start, ?, &, ; or #) and is
// case-insensitive: ENC=/StandardEnc= must not leak, while an innocent
// key that merely ends in "enc" (xenc=) must not be mangled. parseIDs
// matches keys case-insensitively too: a URL the masker treats as
// carrying ENC= must not report "no enc present" from ids, and a
// CourseId= spelling must still yield the course id. Boundaries match
// mask too (? & ; #): a ;courseId= after a masked enc, or a #enc=
// fragment pair, must not be invisible to ids while mask treats it
// as a real parameter.
var reMaskEnc = regexp.MustCompile(`(?i)(^|[?&;#])(standardEnc|enc)=[^&#;]*`)

type paramSpec struct {
	key    string
	re     *regexp.Regexp
	masked bool
}

var idSpecs = []paramSpec{
	{key: "courseId", re: regexp.MustCompile(`(?i)[?&;#]courseId=([^&#;]+)`)},
	{key: "classId", re: regexp.MustCompile(`(?i)[?&;#]classId=([^&#;]+)`)},
	{key: "workId", re: regexp.MustCompile(`(?i)[?&;#]workId=([^&#;]+)`)},
	{key: "answerId", re: regexp.MustCompile(`(?i)[?&;#]answerId=([^&#;]+)`)},
	{key: "enc", re: regexp.MustCompile(`(?i)[?&;#]enc=([^&#;]+)`), masked: true},
	{key: "standardEnc", re: regexp.MustCompile(`(?i)[?&;#]standardEnc=([^&#;]+)`), masked: true},
}

func maskURL(rawURL string) string {
	return reMaskEnc.ReplaceAllString(rawURL, "${1}${2}=<masked>")
}

func parseIDs(rawURL string) [][2]string {
	var out [][2]string
	for _, spec := range idSpecs {
		m := spec.re.FindStringSubmatch(rawURL)
		if len(m) > 1 {
			val := m[1]
			if spec.masked {
				val = "<masked>"
			}
			out = append(out, [2]string{spec.key, val})
		}
	}
	return out
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: urltools <mask|ids> <url>")
}

func main() {
	if len(os.Args) != 3 {
		usage()
		os.Exit(2)
	}

	subcmd := os.Args[1]
	targetURL := os.Args[2]

	switch subcmd {
	case "mask":
		fmt.Println(maskURL(targetURL))
	case "ids":
		for _, kv := range parseIDs(targetURL) {
			fmt.Printf("%s=%s\n", kv[0], kv[1])
		}
	default:
		usage()
		os.Exit(2)
	}
}
