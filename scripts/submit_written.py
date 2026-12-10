#!/usr/bin/env python3
"""Submit a written (no recording) Chaoxing homework.

Verified sequence (2026-12-09 real run, written exercise -> 95.2/100;
see RECORDS.md §6b). This script transcribes that sequence; the write
calls were NOT re-executed while packaging this skill, because that
would submit homework.

Key behavior (observed, do not "fix" it):
  - The temp-save call (addStudentWorkNew) ITSELF submits and
    auto-grades. The score comes back immediately.
  - A follow-up formal submit then returns "已批阅作业，不允许重复
    提交". That is the duplicate being refused, NOT a failure.
    The already-graded score stands. Do NOT retry.

Sequence:
  1. In-site navigation to the detail page (site builds enc itself).
  2. Temp-save via addStudentWorkNew with the answers -> score.
  3. Formal submit -> expect the "already graded" refusal.
  4. Verify on the list page (list_homework.py): 已完成 + score.

Answers file (--answers-json), values in question order:
  {"matching": [["1","B"],["2","D"]],
   "mcq": ["C","B","D"],
   "fill": ["run out of", "graduating from"]}
The field names are read from the live detail page HTML at runtime
(input/select/textarea names, in document order) and the answers are
mapped onto them positionally. If the page format changed and no
fields are found, the script aborts instead of guessing.
Use --dry-run to print the exact requests first (URLs with enc masked,
field names, no values).

Usage:
  python3 submit_written.py --cookies <cookies.json> \\
      --course-id 255592367 --class-id 153089097 --cpi 511447510 \\
      --work-title "第三单元练习题" --answers-json answers.json
      [--dry-run] [--with-relay]
"""
import argparse
import json
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import _common as C

SAVE_URL = C.BASE + "/mooc-ans/work/addStudentWorkNew"


def page_fields(html):
    names = []
    for m in re.finditer(
            r'<(?:input|select|textarea)[^>]*\bname="([^"]+)"', html):
        if m.group(1) not in names:
            names.append(m.group(1))
    return names


def flatten_answers(data):
    out = []
    for section in ("matching", "mcq", "fill"):
        for item in data.get(section, []):
            if isinstance(item, list):
                out.append("/".join(str(x) for x in item))
            else:
                out.append(str(item))
    return out


def main():
    ap = argparse.ArgumentParser(description="Submit a written Chaoxing homework")
    ap.add_argument("--cookies", required=True)
    ap.add_argument("--course-id", required=True)
    ap.add_argument("--class-id", required=True)
    ap.add_argument("--cpi", required=True)
    ap.add_argument("--work-title", required=True)
    ap.add_argument("--answers-json", required=True)
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--with-relay", action="store_true", default=True)
    ap.add_argument("--no-relay", dest="with_relay", action="store_false")
    a = ap.parse_args()

    with open(a.answers_json, encoding="utf-8") as f:
        answers = flatten_answers(json.load(f))
    pairs = C.load_cookies(a.cookies)
    print("navigating to detail page (one open only)...")
    url, html = C.goto_detail(pairs, a.course_id, a.class_id, a.cpi,
                              a.work_title, with_relay=a.with_relay)
    ids = C.parse_ids(url)
    print("detail url:", C.mask(url))
    print("ids present:", sorted(ids.keys()))
    for k in ("courseId", "classId", "workId", "answerId"):
        if k not in ids:
            print(f"missing {k} in detail URL; the page format may have "
                  "changed — aborting", file=sys.stderr)
            return 1
    fields = page_fields(html)
    print(f"answer fields on page: {len(fields)}, answers given: "
          f"{len(answers)}")
    if not fields:
        print("no answer fields found on the detail page; aborting "
              "instead of guessing", file=sys.stderr)
        return 1
    if len(answers) != len(fields):
        print("WARNING: answer count does not match field count; "
              "mapping positionally and stopping at the shorter list",
              file=sys.stderr)

    base = {"courseId": ids["courseId"], "classId": ids["classId"],
            "workId": ids["workId"], "answerId": ids["answerId"]}
    if "enc" in ids:
        base["enc"] = ids["enc"]
    for name, value in zip(fields, answers):
        base[name] = value

    if a.dry_run:
        print("--- DRY RUN: request that would be sent ---")
        print(f"POST {SAVE_URL}")
        print("fields:", sorted(base.keys()))
        print("answer values: <not printed>")
        print("--- end dry run (nothing sent) ---")
        return 0

    curl = C.Curl(pairs)
    try:
        print("temp-saving (this submits + auto-grades)...")
        r1 = curl.post_form(SAVE_URL, base)
        print("temp-save response start:", r1[:300])
        m = re.search(r'"(?:score|totalScore)"\s*:\s*([0-9.]+)', r1)
        if m:
            print(f"auto-graded score: {m.group(1)}")
        print("formal submit (expecting the duplicate refusal)...")
        r2 = curl.post_form(SAVE_URL, base)
        print("formal submit response start:", r2[:300])
        if "已批阅" in r2 or "不允许重复提交" in r2:
            print("Got the expected 'already graded' refusal: the "
                  "duplicate was refused, the graded score stands. "
                  "Do NOT retry.")
        print("done. Verify with: list_homework.py --course-id "
              f"{a.course_id} --class-id {a.class_id} --cpi {a.cpi}")
        return 0
    finally:
        curl.close()


if __name__ == "__main__":
    sys.exit(main())
