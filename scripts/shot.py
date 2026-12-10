#!/usr/bin/env python3
"""Screenshot a Chaoxing homework's score/detail page (READ-ONLY).

Same browser path as list_homework.py, then clicks the assignment row and
lets the site open the detail popup with its own enc. Direct URL assembly
does NOT work (list returns "无权限的操作！", detail without enc returns
403) — in-site navigation must carry enc.

Usage:
  python3 shot.py --cookies <cookies.json> \\
      --course-id 255592367 --class-id 153089097 --cpi 511447510 \\
      --work-title "第三单元练习题" --out shot.png [--with-relay]

Check the PNG for personal data (name, student ID, avatar, school,
phone, email) before using it anywhere. The relay is started/stopped
here only with --with-relay (see list_homework.py).
"""
import argparse
import json
import os
import re
import signal
import subprocess
import sys
import time

sys.path.insert(0, "/home/hatch/.local/lib/python3.12/site-packages")

COURSE_SHELL = ("https://mooc1.chaoxing.com/mooc-ans/visit/stucoursemiddle"
                "?courseid={course}&clazzid={clazz}&vc=1&cpi={cpi}"
                "&ismooc2=1&v=2")


def load_cookies(path):
    st = os.stat(path)
    if st.st_mode & 0o077:
        print(f"refusing: cookies file {path} is not mode 0600",
              file=sys.stderr)
        sys.exit(2)
    with open(path, encoding="utf-8") as f:
        raw = json.load(f)
    items = raw if isinstance(raw, list) else raw.get("cookies", [])
    cookies = []
    for c in items:
        if not c.get("name"):
            continue
        ck = {"name": c["name"], "value": c.get("value", ""),
              "domain": c.get("domain", ".chaoxing.com"),
              "path": c.get("path", "/")}
        if c.get("expires"):
            ck["expires"] = c["expires"]
        cookies.append(ck)
    return cookies


def main():
    ap = argparse.ArgumentParser(description="Screenshot a homework page (read-only)")
    ap.add_argument("--cookies", required=True)
    ap.add_argument("--course-id", required=True)
    ap.add_argument("--class-id", required=True)
    ap.add_argument("--cpi", required=True)
    ap.add_argument("--work-title", required=True,
                    help="exact assignment title as shown in the list")
    ap.add_argument("--out", required=True)
    ap.add_argument("--with-relay", action="store_true")
    ap.add_argument("--relay-port", type=int, default=18081)
    a = ap.parse_args()

    relay = None
    if a.with_relay:
        relay = subprocess.Popen(
            [sys.executable,
             os.path.join(os.path.dirname(os.path.abspath(__file__)),
                          "relay.py")],
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(2)

    from playwright.sync_api import sync_playwright
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(
                proxy={"server": f"http://127.0.0.1:{a.relay_port}"},
                args=["--ignore-certificate-errors"])
            ctx = browser.new_context(ignore_https_errors=True,
                                      viewport={"width": 1280, "height": 900})
            ctx.add_cookies(load_cookies(a.cookies))
            page = ctx.new_page()
            try:
                page.goto(COURSE_SHELL.format(
                    course=a.course_id, clazz=a.class_id, cpi=a.cpi),
                    wait_until="commit", timeout=20000)
            except Exception as e:
                print("goto slow; continuing:", str(e)[:100])
            page.wait_for_timeout(12000)
            page.locator("a:visible", has_text="作业").first.click(
                timeout=15000)
            page.wait_for_timeout(7000)
            frame = next(fr for fr in page.frames if "work/list" in fr.url)
            with page.expect_popup(timeout=15000) as pop_info:
                frame.get_by_text(a.work_title, exact=True).first.click(
                    timeout=8000)
            new_page = pop_info.value
            new_page.wait_for_timeout(8000)
            print("detail title:", new_page.title())
            body = new_page.inner_text("body")
            print("has title:", a.work_title in body)
            new_page.screenshot(path=a.out)
            print("saved:", a.out)
            browser.close()
    finally:
        if relay is not None:
            relay.send_signal(signal.SIGTERM)
    return 0


if __name__ == "__main__":
    sys.exit(main())
