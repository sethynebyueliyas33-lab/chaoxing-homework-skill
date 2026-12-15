# courselinks-go

Pure-parsing core of `scripts/chaoxing.py` (`cmd_check` / `cmd_courses`)
as a single static Go binary, stdlib only. Page HTML goes in on stdin,
results come out on stdout. It never touches the network, cookies, or
credentials — save a page first, then parse it offline.

## Build

```sh
cd scripts/courselinks-go
go build -o courselinks .
```

## Usage

```sh
# course links, deduplicated, sorted lexicographically (same order as
# Python's sorted(set(...)) in chaoxing.py — deliberately not numeric)
./courselinks links < courselist.html
# 10	100	1000
# 2	20	200

# title="..." values (2-40 runes), in order, duplicates kept
./courselinks titles < courselist.html

# logged-in classification: HTTP 200, no 登录 in the first 2000 runes,
# 我学的课 present. Prints true/false; exit 0 = logged in, 1 = not.
./courselinks login-state 200 < interaction.html
```

Exit codes: `0` ok (or logged in), `1` not logged in (`login-state`
only), `2` usage / stdin error. `links` and `titles` exit `0` even when
nothing matches.

## Equivalence notes

- Link regex, title regex, and the logged-in markers are copied
  verbatim from `chaoxing.py`; both `cmd_check` and `cmd_courses`
  duplicated the link regex, this binary is the single implementation.
- Python `body[:2000]` counts characters; the Go version counts runes.
  Same result for valid UTF-8 pages.
- A 41-rune `title="..."` does not match (the `{2,40}` bound plus the
  closing quote), same as Python.

## Tests

```sh
go vet ./... && go test ./...
```
