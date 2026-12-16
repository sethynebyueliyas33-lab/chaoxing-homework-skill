# answers-go

Go port of the pure answer-flattening step in `submit_written.py`
(`flatten_answers`) plus its field-count guards. It touches no
network, cookies, login or submission — JSON in on stdin, verdict out.

The answers file format is `{"matching": [["1","B"]], "mcq": ["C"],
"fill": ["<answer>"]}`. Flattening walks the sections in that fixed
order, joins matching pairs with `/`, and stringifies scalars the way
Python `str()` does, producing the positional answer list that gets
mapped onto the page's field names.

```sh
cd scripts/answers-go && go build -o answers .
./answers flatten < answers.json        # one answer per line
./answers check 21 < answers.json       # count=21 verdict=ok
```

`check <fields>` mirrors the guards in `submit_written.py`: zero
fields on the page is `abort-no-fields` (never guess), a count
mismatch is `warn-mismatch` (positional mapping stops at the shorter
list), equal counts are `ok`. Exit codes: 0 ok, 1 verdict not ok,
2 usage or bad JSON.

Deliberate hardening vs the Python original: a section that is not a
list contributes nothing instead of raising, and integral JSON numbers
print as ints (`2`, matching `str(2)` for the ints an answers file
actually contains).

`submit_written.py` stays authoritative; this is the equivalent
single-binary candidate for the pure step. CI coverage for this module
needs a `.github/workflows` edit (web UI).
