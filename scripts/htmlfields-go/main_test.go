package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExtractFields(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []string
	}{
		{
			name: "dedup and preserve document order",
			html: `<form>
				<input type="text" name="zeta">
				<input type="text" name="alpha">
				<input type="hidden" name="zeta">
				<input type="email" name="beta">
				<input type="text" name="alpha">
			</form>`,
			want: []string{"zeta", "alpha", "beta"},
		},
		{
			name: "ignores div name attr",
			html: `<div name="not_a_field"><span name="also_not"></span><input name="real_field"></div>`,
			want: []string{"real_field"},
		},
		{
			name: "single-quoted name included",
			html: `<input name='single'><select name='single_sel'></select><input name="double">`,
			want: []string{"single", "single_sel", "double"},
		},
		{
			name: "empty input",
			html: ``,
			want: []string{},
		},
		{
			name: "name before other attrs",
			html: `<input name="first_attr" type="text" id="f1" required>`,
			want: []string{"first_attr"},
		},
		{
			name: "textarea and select included",
			html: `<input type="text" name="in_field"><select class="c" name="sel_field"><option>1</option></select><textarea rows="4" name="ta_field"></textarea>`,
			want: []string{"in_field", "sel_field", "ta_field"},
		},
		{
			name: "uppercase tag and attr matched",
			html: `<INPUT NAME="upper_in"><SELECT name="upper_sel"></SELECT><TEXTAREA name = 'upper_ta'></TEXTAREA><input name="lower_in">`,
			want: []string{"upper_in", "upper_sel", "upper_ta", "lower_in"},
		},
		{
			name: "data-name alone is not a field",
			html: `<input data-name="fake" surname="fake2">`,
			want: []string{},
		},
		{
			name: "word boundary respected on attribute name",
			html: `<input data-name="fake" surname="fake2" name="actual">`,
			want: []string{"actual"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := extractFields(tc.html)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("extractFields() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestCLI(t *testing.T) {
	t.Run("stdin default line output", func(t *testing.T) {
		stdin := strings.NewReader(`<input name="user"><textarea name="bio"></textarea><input name="user">`)
		var stdout, stderr bytes.Buffer
		code := run(nil, stdin, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		if got, want := stdout.String(), "user\nbio\n"; got != want {
			t.Fatalf("stdout = %q, want %q", got, want)
		}
	})

	t.Run("json output empty is empty array not null", func(t *testing.T) {
		stdin := strings.NewReader(`<p>no fields here</p>`)
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json"}, stdin, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		if got, want := strings.TrimSpace(stdout.String()), "[]"; got != want {
			t.Fatalf("stdout = %q, want %q", got, want)
		}
	})

	t.Run("file input with json flag", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "form.html")
		if err := os.WriteFile(p, []byte(`<select name="role"></select><input name="email">`), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json", p}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		if got, want := strings.TrimSpace(stdout.String()), `["role","email"]`; got != want {
			t.Fatalf("stdout = %q, want %q", got, want)
		}
	})

	t.Run("unknown flag exits 2 with usage", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--unknown"}, strings.NewReader(""), &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "Usage:") {
			t.Fatalf("expected usage on stderr, got %q", stderr.String())
		}
	})

	t.Run("unreadable file exits 2 with usage", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"/nonexistent/path/to/missing.html"}, strings.NewReader(""), &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "Usage:") {
			t.Fatalf("expected usage on stderr, got %q", stderr.String())
		}
	})
}

func TestOversizedInputRejected(t *testing.T) {
	old := maxInputBytes
	maxInputBytes = 16
	t.Cleanup(func() { maxInputBytes = old })
	big := strings.NewReader(`<input name="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa">`)
	var stdout, stderr bytes.Buffer
	if code := run(nil, big, &stdout, &stderr); code != 2 {
		t.Fatalf("stdin exit code = %d, want 2 (stdout: %s)", code, stdout.String())
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "big.html")
	if err := os.WriteFile(p, []byte(`<input name="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa">`), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{p}, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("file exit code = %d, want 2 (stdout: %s)", code, stdout.String())
	}
	// At/under the cap still parses normally.
	stdout.Reset()
	stderr.Reset()
	if code := run(nil, strings.NewReader(`<input name="a">`), &stdout, &stderr); code != 0 || stdout.String() != "a\n" {
		t.Fatalf("small input code=%d stdout=%q, want 0 and \"a\\n\"", code, stdout.String())
	}
}
