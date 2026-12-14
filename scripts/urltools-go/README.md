# urltools-go

Generic URL utility in Go (stdlib only, single binary). Go counterpart of
`mask()` and `parse_ids()` in `../_common.py`.

## Usage

```sh
go build -o urltools .

# Mask sensitive query params before logging/sharing a URL
./urltools mask 'https://example.com/work?courseId=10&enc=SECRET&classId=20'
# https://example.com/work?courseId=10&enc=<masked>&classId=20

# Extract well-known ID params (enc/standardEnc values are never printed)
./urltools ids 'https://example.com/work?courseId=10&classId=20&workId=30&enc=SECRET'
# courseId=10
# classId=20
# workId=30
# enc=<masked>
```

## Equivalence notes

- `mask` matches the Python `re.sub` semantics exactly, including empty
  values and repeated params.
- `ids` matches `parse_ids` extraction (first occurrence wins, value stops
  at `&`, fixed key order), with one deliberate difference: `enc` and
  `standardEnc` values are reported as `<masked>` instead of verbatim, so
  the tool is safe to run in logs and shared terminals.

## Test

```sh
go vet ./... && go test ./...
```
