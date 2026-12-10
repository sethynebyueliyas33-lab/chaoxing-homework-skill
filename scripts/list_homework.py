#!/usr/bin/env python3
"""List a Chaoxing course's homework (READ-ONLY).

Opens the course shell in Playwright, clicks the visible 作业 tab, and
prints the work/list iframe: each assignment's title + status (已完成 /
未交） and the completed count. Submits nothing and does NOT click any
assignment row — the detail page warns the attachment can only be opened
a limited number of times, so open only the assignment being done.

Usage:
  python3 list_homework.py --cookies <cookies.json> \\
      --course-id 255592367 --class-id 153089097 --cpi 511447510
      [--with-relay] [--relay-port 18081]

--with-relay starts scripts/relay.py (local CONNECT relay for machines
behind a MITM egress proxy) and stops it afterwards. Without it, Chromium
uses --proxy http://127.0.0.1:<port> and expects a relay already running.
Chromium is launched with --ignore-certificate-errors. Pages may never
reach load/networkidle (long connections); this uses wait_until="commit"
plus fixed waits, which renders completely.

Cookie values are never printed. enc values in URLs are masked.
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


def mask(url):
    url = re.sub(r"enc=[^&]*", "enc=<masked>", url)
    url = re.sub(r"standardEnc=[^&]*", "standardEnc=<masked>", url)
    return url[:220]


def main():
    ap = argparse.ArgumentParser(description="List Chaoxing homework (read-only)")
    ap.add_argument("--cookies", required=True)
    ap.add_argument("--course-id", required=True)
    ap.add_argument("--class-id", required=True)
    ap.add_argument("--cpi", required=True)
    ap.add_argument("--with-relay", action="store_true",
                    help="start scripts/relay.py and stop it afterwards")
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
                print("goto slow (long connections); continuing:",
                      str(e)[:100])
            page.wait_for_timeout(12000)
            print("course:", page.title())
            page.locator("a:visible", has_text="作业").first.click(
                timeout=15000)
            page.wait_for_timeout(7000)
            frames = [fr for fr in page.frames if "work/list" in fr.url]
            if not frames:
                print("no work/list frame appeared; the login state may "
                      "be dead or the page changed", file=sys.stderr)
                return 1
            print("list frame:", mask(frames[0].url))
            print("--- homework list ---")
            print(frames[0].inner_text("body"))
            browser.close()
    finally:
        if relay is not None:
            relay.send_signal(signal.SIGTERM)
    return 0


if __name__ == "__main__":
    sys.exit(main())
