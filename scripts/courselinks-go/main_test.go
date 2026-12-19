package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestParseCourseLinks(t *testing.T) {
	body := `
<a href="stucoursemiddle?courseid=2&clazzid=20&vc=1&cpi=200">b</a>
<a href="stucoursemiddle?courseid=10&clazzid=100&vc=1&cpi=1000">a</a>
<a href="stucoursemiddle?courseid=2&clazzid=20&vc=1&cpi=200">dup</a>
<a href="stucoursemiddle?courseid=3&clazzid=30&vc=2&cpi=300">wrong vc</a>
<a href="stucoursemiddle?courseid=4&clazzid=40&vc=1&cpi=400&extra=1">extra</a>`
	want := []CourseLink{
		{CourseID: "10", ClassID: "100", CPI: "1000"}, // lexicographic: "10" < "2"
		{CourseID: "2", ClassID: "20", CPI: "200"},
		{CourseID: "4", ClassID: "40", CPI: "400"},
	}
	if got := ParseCourseLinks(body); !reflect.DeepEqual(got, want) {
		t.Errorf("ParseCourseLinks = %v, want %v", got, want)
	}
}

func TestParseCourseLinksEmpty(t *testing.T) {
	for _, body := range []string{"", "no links here", "stucoursemiddle?courseid=x&clazzid=1&vc=1&cpi=1"} {
		if got := ParseCourseLinks(body); len(got) != 0 {
			t.Errorf("ParseCourseLinks(%q) = %v, want empty", body, got)
		}
	}
}

func TestParseTitles(t *testing.T) {
	body := `<a title="大学英语">x</a><a title="a">one char ignored</a>` +
		`<a title="大学英语">dup kept</a><a title="">empty ignored</a>`
	want := []string{"大学英语", "大学英语"}
	if got := ParseTitles(body); !reflect.DeepEqual(got, want) {
		t.Errorf("ParseTitles = %v, want %v", got, want)
	}
}

func TestParseTitlesLengthBounds(t *testing.T) {
	forty := strings.Repeat("课", 40)
	fortyOne := strings.Repeat("课", 41)
	if got := ParseTitles(`title="` + forty + `"`); len(got) != 1 || got[0] != forty {
		t.Errorf("40-rune title: got %v", got)
	}
	// 41 runes: {2,40} then a closing quote cannot match at this position.
	if got := ParseTitles(`title="` + fortyOne + `"`); len(got) != 0 {
		t.Errorf("41-rune title: got %v, want empty", got)
	}
	if got := ParseTitles(""); len(got) != 0 {
		t.Errorf("empty body: got %v", got)
	}
}

func TestLoggedIn(t *testing.T) {
	cases := []struct {
		name string
		code string
		body string
		want bool
	}{
		{"ok", "200", "<h1>我学的课</h1>", true},
		{"bad code", "302", "<h1>我学的课</h1>", false},
		{"login marker early", "200", "请登录 我学的课", false},
		{"missing marker", "200", "<h1>课程</h1>", false},
		{"empty", "200", "", false},
		{"login marker after 2000 runes", "200",
			strings.Repeat("x", 2000) + "登录 我学的课", true},
		{"login marker straddling 2000 is cut off", "200",
			strings.Repeat("x", 1999) + "登录 我学的课", true},
		{"login marker ending exactly at 2000", "200",
			strings.Repeat("x", 1998) + "登录 我学的课", false},
	}
	for _, c := range cases {
		if got := LoggedIn(c.code, c.body); got != c.want {
			t.Errorf("%s: LoggedIn = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRunRejectsOversizedInput(t *testing.T) {
	old := maxInputBytes
	maxInputBytes = 16
	t.Cleanup(func() { maxInputBytes = old })
	var out, errb bytes.Buffer
	big := strings.Repeat("a", 64)
	if rc := run([]string{"titles"}, strings.NewReader(big), &out, &errb); rc != 2 {
		t.Fatalf("oversized rc=%d want 2", rc)
	}
	if !strings.Contains(errb.String(), "too large") {
		t.Fatalf("stderr %q want too large", errb.String())
	}
	out.Reset()
	if rc := run([]string{"links"}, strings.NewReader(""), &out, &errb); rc != 0 {
		t.Fatalf("empty rc=%d want 0", rc)
	}
	if rc := run(nil, strings.NewReader(""), &out, &errb); rc != 2 {
		t.Fatalf("usage rc=%d want 2", rc)
	}
}
