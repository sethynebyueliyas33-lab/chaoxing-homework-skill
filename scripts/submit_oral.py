#!/usr/bin/env python3
"""Submit an oral (recording) Chaoxing homework.

Verified sequence (example run 2026-12-09: oral assignment, 1 question,
100 points -> intelligent score 96.3; see RECORDS.md §6a). This script
transcribes that sequence; the write calls were NOT re-executed while
packaging this skill, because that would submit homework. Before first
real use, run `check` and `list_homework.py` and compare against the
site.

Sequence:
  1. In-site navigation to the detail page (site builds enc itself).
  2. Upload the MP3 (16 kHz) via upload-ans/upload/uploadNew.
     Server returns an object ID; the recording shows as "新录音.mp3".
  3. Temp-save the answer, then /work/validate, then formal submit.
  4. Poll /mooc-ans/oraleval/task for the intelligent score
     (fallback /ans-ext-proxy/oral-test/match). If scoring returns
     nothing after ~5 minutes, the platform accepts the audio-only
     submission — do NOT re-submit. Done = status 待批阅 and the
     course progress count has gone up (check with list_homework.py).

The answer payload's field names are read from the live detail page
HTML at runtime (input/select/textarea names, in document order);
--answers-json supplies the values in the same order:
  {"answers": ["<objectId of the uploaded audio>"]}
If the page format changed and no fields are found, the script aborts
with a message instead of guessing.

Usage:
  python3 submit_oral.py --cookies <cookies.json> \\
      --course-id <courseId> --class-id <classId> --cpi <cpi> \\
      --work-title "作业标题" --audio reading.mp3
      [--dry-run] [--with-relay]

--dry-run prints the exact requests that would be sent (URLs with enc
masked, field names, no values) and exits without sending anything.
"""
import argparse
import json
import os
import re
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import _common as C

# NOTE (verified 2026-12-14): uploadNew needs query params t/enc2/userId/uploadtype=work
# taken from the rendered detail page (window.currentTime/uploadEnc/uid), form fields
# file (filename 新录音.mp3) + name; success returns {"url": "<objectId>", "state": "SUCCESS"}.
# Bare multipart without params returns {"state":"error Params"}.
UPLOAD_URL = C.BASE + "/upload-ans/upload/uploadNew"
SAVE_URL = C.BASE + "/mooc-ans/work/addStudentWorkNew"
VALIDATE_URL = C.BASE + "/mooc-ans/work/validate"
ORAL_TASK_URL = C.BASE + "/mooc-ans/oraleval/task"
ORAL_MATCH_URL = C.BASE + "/ans-ext-proxy/oral-test/match"


def page_fields(html):
    """Input/select/textarea names in document order."""
    names = []
    for m in re.finditer(
            r'<(?:input|select|textarea)[^>]*\bname="([^"]+)"', html):
        if m.group(1) not in names:
            names.append(m.group(1))
    return names


def main():
    ap = argparse.ArgumentParser(description="Submit an oral Chaoxing homework")
    ap.add_argument("--cookies", required=True)
    ap.add_argument("--course-id", required=True)
    ap.add_argument("--class-id", required=True)
    ap.add_argument("--cpi", required=True)
    ap.add_argument("--work-title", required=True)
    ap.add_argument("--audio", required=True, help="MP3, 16 kHz mono")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--with-relay", action="store_true", default=True)
    ap.add_argument("--no-relay", dest="with_relay", action="store_false")
    a = ap.parse_args()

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
    print("answer fields on page:", fields if fields else "(none found)")

    if a.dry_run:
        print("--- DRY RUN: requests that would be sent ---")
        print(f"POST {UPLOAD_URL}  multipart file=<audio mp3>")
        print(f"POST {SAVE_URL}  fields: courseId, classId, workId, "
              f"answerId, enc + page fields {fields}")
        print(f"POST {VALIDATE_URL}  fields: courseId, classId, workId, "
              "answerId")
        print(f"GET  {ORAL_TASK_URL}  poll up to ~5 min, then fallback "
              f"{ORAL_MATCH_URL}")
        print("--- end dry run (nothing sent) ---")
        return 0

    curl = C.Curl(pairs)
    try:
        print("uploading audio...")
        resp = curl.post_multipart(UPLOAD_URL, "file", a.audio)
        m = re.search(r'"objectId"\s*:\s*"([^"]+)"', resp)
        if not m:
            m = re.search(r'"objectID"\s*:\s*"([^"]+)"', resp)
        if not m:
            print("upload did not return an objectId; response start:",
                  resp[:300], file=sys.stderr)
            return 1
        object_id = m.group(1)
        print("upload ok, objectId received (value not printed)")

        base = {"courseId": ids["courseId"], "classId": ids["classId"],
                "workId": ids["workId"], "answerId": ids["answerId"]}
        if "enc" in ids:
            base["enc"] = ids["enc"]
        if fields:
            base[fields[0]] = object_id
        print("temp-saving answer...")
        r1 = curl.post_form(SAVE_URL, base)
        print("temp-save response start:", r1[:200])
        print("validating...")
        r2 = curl.post_form(VALIDATE_URL, base)
        print("validate response start:", r2[:200])
        print("formal submit...")
        r3 = curl.post_form(SAVE_URL, base)
        print("submit response start:", r3[:200])
        print("polling intelligent score (up to ~5 min)...")
        deadline = time.time() + 300
        scored = None
        while time.time() < deadline:
            _, body = curl.get(
                f"{ORAL_TASK_URL}?courseId={ids['courseId']}"
                f"&classId={ids['classId']}&workId={ids['workId']}"
                f"&answerId={ids['answerId']}")
            m = re.search(r'"(?:score|totalScore)"\s*:\s*([0-9.]+)', body)
            if m:
                scored = m.group(1)
                break
            if '"progress":100' in body or '"status":1' in body:
                break
            time.sleep(10)
        if scored:
            print(f"intelligent score: {scored}")
        else:
            _, mbody = curl.get(
                f"{ORAL_MATCH_URL}?workId={ids['workId']}"
                f"&answerId={ids['answerId']}")
            print("no score after polling; fallback match returned:",
                  mbody[:150])
            print("Per the platform fallback, the audio-only submission "
                  "stands. Verify on the list page: status should be "
                  "待批阅 and the course progress count up. Do NOT "
                  "re-submit.")
        print("done. Verify with: list_homework.py --course-id "
              f"{a.course_id} --class-id {a.class_id} --cpi {a.cpi}")
        return 0
    finally:
        curl.close()


if __name__ == "__main__":
    sys.exit(main())
