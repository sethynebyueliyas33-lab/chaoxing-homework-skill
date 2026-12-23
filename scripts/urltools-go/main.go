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

var (
	reMaskEnc         = regexp.MustCompile(`enc=[^&#;]*`)
	reMaskStandardEnc = regexp.MustCompile(`standardEnc=[^&#;]*`)
)

type paramSpec struct {
	key    string
	re     *regexp.Regexp
	masked bool
}

var idSpecs = []paramSpec{
	{key: "courseId", re: regexp.MustCompile(`[?&]courseId=([^&#;]+)`)},
	{key: "classId", re: regexp.MustCompile(`[?&]classId=([^&#;]+)`)},
	{key: "workId", re: regexp.MustCompile(`[?&]workId=([^&#;]+)`)},
	{key: "answerId", re: regexp.MustCompile(`[?&]answerId=([^&#;]+)`)},
	{key: "enc", re: regexp.MustCompile(`[?&]enc=([^&#;]+)`), masked: true},
	{key: "standardEnc", re: regexp.MustCompile(`[?&]standardEnc=([^&#;]+)`), masked: true},
}

func maskURL(rawURL string) string {
	res := reMaskEnc.ReplaceAllLiteralString(rawURL, "enc=<masked>")
	res = reMaskStandardEnc.ReplaceAllLiteralString(res, "standardEnc=<masked>")
	return res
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
