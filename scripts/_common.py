#!/usr/bin/env python3
"""Shared helpers for the Chaoxing submit scripts.

- load_cookies(): reads the user's own cookies file (JSON or Netscape
  txt). Refuses files that are not mode 0600. Values are never printed.
- Curl: curl wrapper; the Cookie header lives in a 0600 temp config
  that is deleted after use.
- goto_detail(): Playwright + relay browser path to the assignment
  detail popup; returns the popup URL (courseId/classId/workId/
  answerId/enc as the site itself built them). Read-only navigation;
  submits nothing.

The detail page warns the attachment can only be opened a limited
number of times. These helpers open it once per run, only for the
assignment the user asked to do.
"""
import json
import os
import re
import signal
import subprocess
import sys
import tempfile
import time

sys.path.insert(0, "/home/hatch/.local/lib/python3.12/site-packages")

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/120.0 Safari/537.36")
BASE = "https://mooc1.chaoxing.com"
COURSE_SHELL = ("https://mooc1.chaoxing.com/mooc-ans/visit/stucoursemiddle"
                "?courseid={course}&clazzid={clazz}&vc=1&cpi={cpi}"
                "&ismooc2=1&v=2")


def load_cookies(path):
    """Return full cookie entries (name/value/domain/path/expires/secure).

    Accepts JSON (list of {name, value, domain, path, ...}) or a
    Netscape cookies.txt. Refuses files that are not mode 0600.
    """
    st = os.stat(path)
    if st.st_mode & 0o077:
        print(f"refusing: cookies file {path} is not mode 0600",
              file=sys.stderr)
        sys.exit(2)
    with open(path, encoding="utf-8") as f:
        text = f.read()
    entries = []
    try:
        raw = json.loads(text)
        items = raw if isinstance(raw, list) else raw.get("cookies", [])
        for c in items:
            if c.get("name"):
                entries.append({
                    "name": c["name"], "value": c.get("value", ""),
                    "domain": c.get("domain", ".chaoxing.com"),
                    "path": c.get("path", "/"),
                    "expires": c.get("expires", 0) or 0,
                    "secure": bool(c.get("secure"))})
    except json.JSONDecodeError:
        for line in text.splitlines():
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            parts = line.split("\t")
            if len(parts) >= 7:
                entries.append({
                    "name": parts[5], "value": parts[6],
                    "domain": parts[0], "path": parts[2],
                    "expires": int(parts[4]) if parts[4].isdigit() else 0,
                    "secure": parts[3].upper() == "TRUE"})
    if not entries:
        print("no cookies found in file", file=sys.stderr)
        sys.exit(2)
    return entries


def cookie_header(entries):
    return "; ".join(f"{e['name']}={e['value']}" for e in entries)


def playwright_cookies(entries):
    cookies = []
    for e in entries:
        ck = {"name": e["name"], "value": e["value"],
              "domain": e["domain"], "path": e["path"]}
        if e["expires"]:
            ck["expires"] = e["expires"]
        cookies.append(ck)
    return cookies


class Curl:
    """curl wrapper using a Netscape cookie jar.

    The Cookie header is NOT built as a string: some cookie values
    contain characters (e.g. a literal quote) that break curl's config
    file quoting and silently truncate the header, which drops session
    cookies and looks like a dead login (302 to passport login). A
    cookie jar file (-b) carries values verbatim. The jar is 0600 and
    is deleted after use.
    """

    def __init__(self, entries):
        fd, self.jar = tempfile.mkstemp(prefix="cx-jar-", suffix=".txt")
        with os.fdopen(fd, "w") as f:
            f.write("# Netscape HTTP Cookie File\n")
            for e in entries:
                flag = "TRUE" if e["domain"].startswith(".") else "FALSE"
                secure = "TRUE" if e["secure"] else "FALSE"
                f.write(f"{e['domain']}\t{flag}\t{e['path']}\t{secure}\t"
                        f"{e['expires']}\t{e['name']}\t{e['value']}\n")
        os.chmod(self.jar, 0o600)
        self.base = ["curl", "-s", "-b", self.jar,
                     "-A", UA,
                     "-H", "Accept: text/html,application/xhtml+xml,"
                           "application/xml;q=0.9,*/*;q=0.8",
                     "-H", "Accept-Language: zh-CN,zh;q=0.9,en;q=0.8"]

    def _run(self, args, timeout=120):
        r = subprocess.run(self.base + args,
                           capture_output=True, text=True, timeout=timeout)
        return r.stdout

    def get(self, url):
        out = tempfile.mktemp(prefix="cx-body-")
        r = subprocess.run(
            self.base + ["-o", out, "-w", "%{http_code}",
                         "--max-time", "120", url],
            capture_output=True, text=True)
        body = ""
        if os.path.exists(out):
            with open(out, encoding="utf-8", errors="ignore") as f:
                body = f.read()
            os.unlink(out)
        return r.stdout.strip(), body

    def post_form(self, url, fields):
        args = []
        for k, v in fields.items():
            args += ["--data-urlencode", f"{k}={v}"]
        args += [url]
        return self._run(args)

    def post_multipart(self, url, file_field, file_path, extra=None):
        args = ["-F", f"{file_field}=@{file_path}"]
        for k, v in (extra or {}).items():
            args += ["-F", f"{k}={v}"]
        args += [url]
        return self._run(args)

    def close(self):
        try:
            os.unlink(self.jar)
        except OSError:
            pass


def mask(url):
    url = re.sub(r"enc=[^&]*", "enc=<masked>", url)
    url = re.sub(r"standardEnc=[^&]*", "standardEnc=<masked>", url)
    return url


def goto_detail(pairs, course_id, class_id, cpi, work_title,
                with_relay=True, relay_port=18081):
    """Navigate to the assignment detail popup; return its URL.

    Uses the verified in-site path (course shell -> 作业 tab ->
    work/list iframe -> click the assignment row). The site builds enc
    itself; this only reads the resulting URL. Raises on failure.
    """
    relay = None
    if with_relay:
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
                proxy={"server": f"http://127.0.0.1:{relay_port}"},
                args=["--ignore-certificate-errors"])
            ctx = browser.new_context(ignore_https_errors=True,
                                      viewport={"width": 1280, "height": 900})
            ctx.add_cookies(playwright_cookies(pairs))
            page = ctx.new_page()
            try:
                page.goto(COURSE_SHELL.format(
                    course=course_id, clazz=class_id, cpi=cpi),
                    wait_until="commit", timeout=20000)
            except Exception as e:
                print("goto slow; continuing:", str(e)[:100])
            page.wait_for_timeout(12000)
            page.locator("a:visible", has_text="作业").first.click(
                timeout=15000)
            page.wait_for_timeout(7000)
            frame = next(fr for fr in page.frames if "work/list" in fr.url)
            with page.expect_popup(timeout=15000) as pop_info:
                frame.get_by_text(work_title, exact=True).first.click(
                    timeout=8000)
            detail = pop_info.value
            detail.wait_for_timeout(6000)
            url = detail.url
            html = detail.content()
            browser.close()
            return url, html
    finally:
        if relay is not None:
            relay.send_signal(signal.SIGTERM)


def parse_ids(detail_url):
    """Extract courseId/classId/workId/answerId/enc from a detail URL."""
    out = {}
    for key in ("courseId", "classId", "workId", "answerId", "enc",
                "standardEnc"):
        m = re.search(r"[?&]" + key + r"=([^&]+)", detail_url)
        if m:
            out[key] = m.group(1)
    return out
