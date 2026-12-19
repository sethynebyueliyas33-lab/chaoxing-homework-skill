package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestFlattenOrderAndJoin(t *testing.T) {
	data := map[string]any{
		"fill":     []any{"x"},
		"mcq":      []any{"C", "A"},
		"matching": []any{[]any{"1", "B"}, []any{"2", "D"}},
		"other":    []any{"ignored"},
	}
	got := flattenAnswers(data)
	want := []string{"1/B", "2/D", "C", "A", "x"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestFlattenScalars(t *testing.T) {
	data := map[string]any{"mcq": []any{float64(2), 2.5, true, nil, ""}}
	got := flattenAnswers(data)
	want := []string{"2", "2.5", "True", "None", ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestFlattenMissingAndBadSection(t *testing.T) {
	if got := flattenAnswers(map[string]any{}); len(got) != 0 {
		t.Fatalf("empty: %q", got)
	}
	data := map[string]any{"mcq": "notalist", "fill": []any{"y"}}
	if got := flattenAnswers(data); !reflect.DeepEqual(got, []string{"y"}) {
		t.Fatalf("bad section: %q", got)
	}
}

func TestFlattenNestedListItem(t *testing.T) {
	data := map[string]any{"matching": []any{[]any{[]any{"a", "b"}, "c"}}}
	got := flattenAnswers(data)
	want := []string{"['a', 'b']/c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestVerdict(t *testing.T) {
	cases := []struct {
		fields, answers int
		want            string
	}{
		{0, 0, "abort-no-fields"},
		{0, 3, "abort-no-fields"},
		{3, 3, "ok"},
		{3, 2, "warn-mismatch"},
		{2, 3, "warn-mismatch"},
	}
	for _, c := range cases {
		if got := verdict(c.fields, c.answers); got != c.want {
			t.Errorf("verdict(%d,%d)=%s want %s", c.fields, c.answers, got, c.want)
		}
	}
}

func TestRunCLI(t *testing.T) {
	js := `{"matching":[["1","B"]],"mcq":["C"],"fill":["ans"]}`
	var out, errb bytes.Buffer
	if rc := run([]string{"flatten"}, strings.NewReader(js), &out, &errb); rc != 0 || out.String() != "1/B\nC\nans\n" {
		t.Fatalf("flatten rc/out: %d %q", rc, out.String())
	}
	out.Reset()
	if rc := run([]string{"check", "3"}, strings.NewReader(js), &out, &errb); rc != 0 || out.String() != "count=3 verdict=ok\n" {
		t.Fatalf("check ok: %d %q", rc, out.String())
	}
	out.Reset()
	if rc := run([]string{"check", "0"}, strings.NewReader(js), &out, &errb); rc != 1 || !strings.Contains(out.String(), "abort-no-fields") {
		t.Fatalf("check abort: %d %q", rc, out.String())
	}
	if rc := run([]string{"check", "-1"}, strings.NewReader(js), &out, &errb); rc != 2 {
		t.Fatalf("check negative rc=%d", rc)
	}
	if rc := run([]string{"flatten"}, strings.NewReader("{bad"), &out, &errb); rc != 2 {
		t.Fatalf("bad json rc=%d", rc)
	}
	if rc := run(nil, strings.NewReader(js), &out, &errb); rc != 2 {
		t.Fatalf("usage rc=%d", rc)
	}
}

func TestRunRejectsOversizedInput(t *testing.T) {
	old := maxInputBytes
	maxInputBytes = 16
	t.Cleanup(func() { maxInputBytes = old })
	var out, errb bytes.Buffer
	big := `{"mcq":["` + strings.Repeat("A", 64) + `"]}`
	if rc := run([]string{"flatten"}, strings.NewReader(big), &out, &errb); rc != 2 {
		t.Fatalf("oversized rc=%d want 2", rc)
	}
	if !strings.Contains(errb.String(), "too large") {
		t.Fatalf("stderr %q want too large", errb.String())
	}
	// Exactly at the limit still parses.
	atLimit := `{"mcq":["AB"]}` + strings.Repeat(" ", 16-len(`{"mcq":["AB"]}`))
	out.Reset()
	if rc := run([]string{"flatten"}, strings.NewReader(atLimit), &out, &errb); rc != 0 || out.String() != "AB\n" {
		t.Fatalf("at-limit rc/out: %d %q", rc, out.String())
	}
}
