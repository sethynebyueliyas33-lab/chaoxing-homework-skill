// Command healthcheck verifies a cookies file is readable and well-formed
// without printing any cookie value. It reports entry count and domains.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type cookie struct {
	Domain string `json:"domain"`
	Name   string `json:"name"`
}

func summarize(cookies []cookie) (int, []string) {
	seen := map[string]bool{}
	for _, c := range cookies {
		if c.Domain != "" {
			seen[c.Domain] = true
		}
	}
	domains := make([]string, 0, len(seen))
	for d := range seen {
		domains = append(domains, d)
	}
	sort.Strings(domains)
	return len(cookies), domains
}

func loadJSON(path string) ([]cookie, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cookies []cookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	return cookies, nil
}

func loadNetscape(path string) ([]cookie, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cookies []cookie
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 7 {
			continue
		}
		cookies = append(cookies, cookie{Domain: parts[0], Name: parts[5]})
	}
	return cookies, sc.Err()
}

func run(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cookies file not found: %s", path)
	}
	if info.Mode().Perm()&0o077 != 0 {
		fmt.Println("warning: cookies file is group/world readable; chmod 600 recommended")
	}
	cookies, err := loadJSON(path)
	if err != nil {
		cookies, err = loadNetscape(path)
		if err != nil {
			return err
		}
	}
	if len(cookies) == 0 {
		return fmt.Errorf("no cookies parsed from %s", path)
	}
	count, domains := summarize(cookies)
	fmt.Printf("ok: %d cookies, %d domains\n", count, len(domains))
	for _, d := range domains {
		fmt.Println(" -", d)
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: healthcheck <cookies.json|cookies.txt>")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		os.Exit(1)
	}
}
