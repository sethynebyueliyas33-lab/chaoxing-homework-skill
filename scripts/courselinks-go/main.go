// Command courselinks extracts course links and page titles from saved
// course-list HTML, and classifies a saved page as logged-in or not.
//
// It is the pure-parsing core of scripts/chaoxing.py (cmd_check /
// cmd_courses) as a single static binary: text in on stdin, text out on
// stdout. It never touches the network, cookies, or credentials.
package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

// CourseLink is one stucoursemiddle entry from the course-list page.
type CourseLink struct {
	CourseID string
	ClassID  string
	CPI      string
}

var (
	courseLinkRe = regexp.MustCompile(`stucoursemiddle\?courseid=(\d+)&clazzid=(\d+)&vc=1&cpi=(\d+)`)
	titleRe      = regexp.MustCompile(`title="([^"]{2,40})"`)
)

// ParseCourseLinks returns the deduplicated course links in body, sorted
// lexicographically by (CourseID, ClassID, CPI) as strings — the same
// order as Python's sorted(set(...)) in chaoxing.py, deliberately not
// numeric.
func ParseCourseLinks(body string) []CourseLink {
	seen := map[CourseLink]bool{}
	var out []CourseLink
	for _, m := range courseLinkRe.FindAllStringSubmatch(body, -1) {
		link := CourseLink{CourseID: m[1], ClassID: m[2], CPI: m[3]}
		if !seen[link] {
			seen[link] = true
			out = append(out, link)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CourseID != out[j].CourseID {
			return out[i].CourseID < out[j].CourseID
		}
		if out[i].ClassID != out[j].ClassID {
			return out[i].ClassID < out[j].ClassID
		}
		return out[i].CPI < out[j].CPI
	})
	return out
}

// ParseTitles returns every title="..." attribute value of 2-40 runes in
// body, in order, duplicates kept — same regex as chaoxing.py.
func ParseTitles(body string) []string {
	var out []string
	for _, m := range titleRe.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

// LoggedIn classifies a saved page the way cmd_check does: HTTP 200, no
// 登录 marker in the first 2000 runes, and the course-list marker present
// somewhere in the body.
func LoggedIn(code, body string) bool {
	head := []rune(body)
	if len(head) > 2000 {
		head = head[:2000]
	}
	return code == "200" &&
		!strings.Contains(string(head), "登录") &&
		strings.Contains(body, "我学的课")
}

// maxInputBytes caps stdin: a saved course-list page is well under
// 16 MiB, so anything larger is not buffered whole into memory.
// A var so tests can shrink it.
var maxInputBytes int64 = 16 << 20

func readLimited(r io.Reader) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, maxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxInputBytes {
		return nil, fmt.Errorf("input too large (limit %d bytes)", maxInputBytes)
	}
	return body, nil
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: courselinks links|titles|login-state <code>  (page HTML on stdin)")
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		usage(stderr)
		return 2
	}
	body, err := readLimited(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "read stdin:", err)
		return 2
	}
	switch args[0] {
	case "links":
		if len(args) != 1 {
			usage(stderr)
			return 2
		}
		for _, l := range ParseCourseLinks(string(body)) {
			fmt.Fprintf(stdout, "%s\t%s\t%s\n", l.CourseID, l.ClassID, l.CPI)
		}
	case "titles":
		if len(args) != 1 {
			usage(stderr)
			return 2
		}
		for _, t := range ParseTitles(string(body)) {
			fmt.Fprintln(stdout, t)
		}
	case "login-state":
		if len(args) != 2 {
			usage(stderr)
			return 2
		}
		ok := LoggedIn(args[1], string(body))
		fmt.Fprintln(stdout, ok)
		if !ok {
			return 1
		}
	default:
		usage(stderr)
		return 2
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
