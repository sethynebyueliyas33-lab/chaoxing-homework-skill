# htmlfields-go

Go port of the `page_fields()` helper that was duplicated in
`submit_oral.py` and `submit_written.py`: extract form field names
(`input` / `select` / `textarea` with a single- or double-quoted
`name="..."`; tag/attribute names are case-insensitive, and the
`name` attribute must follow whitespace so `data-name` does not count)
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
flag, unreadable file, or input over the 16 MiB cap.

## Equivalence

Deliberate differences from the original Python regex (restored after
the v1.7.0 rollback lost them): tag/attribute names match
case-insensitively, single-quoted `name='...'` counts, whitespace
around `=` is allowed, `data-name`/`surname` do not count as a field
name, and `<inputx name="...">` does not match (word boundary after
the tag name). Verified by `go test ./...`.
