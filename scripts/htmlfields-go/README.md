# htmlfields-go

Go port of the `page_fields()` helper that was duplicated in
`submit_oral.py` and `submit_written.py`: extract form field names
(`input` / `select` / `textarea` with a double-quoted `name="..."`)
from an HTML document, deduplicated in document order.

Pure text processing: no network, no cookies, no login, no submit.
Useful to check which fields a saved page actually carries before
wiring anything else up.

## Build

```sh
go build -o htmlfields .
```

## Usage

```sh
./htmlfields page.html        # one field name per line
./htmlfields --json page.html # JSON array
cat page.html | ./htmlfields  # stdin when no file is given
```

Exit codes: `0` on success (including zero fields), `2` on unknown
flag or unreadable file.

## Equivalence

Semantics match the Python regex exactly, including its quirks:
case-sensitive tag names (uppercase `<INPUT>` is not matched),
single-quoted `name='...'` is not matched, and `<inputx name="...">`
does match (the regex has no word boundary after the tag name).
Verified by differential testing against the Python implementation
plus `go test ./...`.
