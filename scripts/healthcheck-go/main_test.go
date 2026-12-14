package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSummarize(t *testing.T) {
	count, domains := summarize([]cookie{
		{Domain: ".chaoxing.com", Name: "UID"},
		{Domain: ".chaoxing.com", Name: "_d"},
		{Domain: "i.chaoxing.com", Name: "fid"},
	})
	if count != 3 || len(domains) != 2 {
		t.Fatalf("count=%d domains=%v", count, domains)
	}
}

func TestLoadNetscape(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cookies.txt")
	content := "# Netscape HTTP Cookie File\n.chaoxing.com\tTRUE\t/\tTRUE\t0\tUID\tsecret-value\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cookies, err := loadNetscape(p)
	if err != nil || len(cookies) != 1 || cookies[0].Domain != ".chaoxing.com" {
		t.Fatalf("cookies=%v err=%v", cookies, err)
	}
}

func TestRunMissingFile(t *testing.T) {
	if err := run(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("expected error for missing file")
	}
}
