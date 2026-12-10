#!/usr/bin/env python3
"""Chaoxing (Xuexitong) read-only client.

Commands:
  check    --cookies <file>   Verify the login state: fetch the course page
                              (expect 200, no login redirect) and the course
                              list. Prints only statuses and course names/ids.
  courses  --cookies <file>   Print courses as courseId / classId / cpi.

The cookies file may be JSON (list of {name, value, domain, path}) or a
Netscape cookies.txt. It must be mode 0600 and owned by the user.
Cookie values are NEVER printed, logged, or written anywhere by this script.
curl is used for HTTP because its cookie handling works against Chaoxing
(Python requests was observed being redirected to login with the same
cookies). The curl config file holding the Cookie header is 0600 and is
deleted after each call.
"""
import argparse
import json
import os
import re
import subprocess
import sys
import tempfile

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/120.0 Safari/537.36")
BASE = "https://mooc1.chaoxing.com"


def load_cookies(path):
    """Return full cookie entries (name/value/domain/path/expires).

    Accepts JSON (list of {name, value, domain, path, ...}) or a
    Netscape cookies.txt. Refuses files that are not mode 0600.
    """
    st = os.stat(path)
    if st.st_mode & 0o077:
        print(f"refusing: cookies file {path} is not mode 0600 "
              f"(mode is {oct(st.st_mode & 0o777)})", file=sys.stderr)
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

    def get(self, url, timeout=60):
        out = tempfile.mktemp(prefix="cx-body-")
        r = subprocess.run(
            self.base + ["-o", out, "-w", "%{http_code} %{size_download}",
                         "--max-time", str(timeout), url],
            capture_output=True, text=True)
        body = ""
        if os.path.exists(out):
            with open(out, encoding="utf-8", errors="ignore") as f:
                body = f.read()
            os.unlink(out)
        code = r.stdout.strip().split()[0] if r.stdout.strip() else "000"
        return code, body

    def close(self):
        try:
            os.unlink(self.jar)
        except OSError:
            pass


def cmd_check(curl):
    code, body = curl.get(f"{BASE}/visit/interaction")
    logged_in = code == "200" and "登录" not in body[:2000] \
        and "我学的课" in body
    print(f"course page: HTTP {code}, logged_in={logged_in}")
    if not logged_in:
        print("login state looks dead (redirect to login or no course "
              "list). Re-export cookies and overwrite the file.",
              file=sys.stderr)
        return 1
    code2, body2 = curl.get(
        f"{BASE}/mooc-ans/visit/courselistdata"
        "?courseType=1&courseFolderId=0&courseFolderSize=0")
    links = sorted(set(re.findall(
        r"stucoursemiddle\?courseid=(\d+)&clazzid=(\d+)&vc=1&cpi=(\d+)",
        body2)))
    print(f"course list: HTTP {code2}, courses found: {len(links)}")
    return 0 if links else 1


def cmd_courses(curl):
    _, body = curl.get(
        f"{BASE}/mooc-ans/visit/courselistdata"
        "?courseType=1&courseFolderId=0&courseFolderSize=0")
    links = sorted(set(re.findall(
        r"stucoursemiddle\?courseid=(\d+)&clazzid=(\d+)&vc=1&cpi=(\d+)",
        body)))
    names = re.findall(r'title="([^"]{2,40})"', body)
    print(f"{'courseId':<12} {'classId':<12} {'cpi':<12} name")
    for course_id, class_id, cpi in links:
        name = next((n for n in names if n), "")
        print(f"{course_id:<12} {class_id:<12} {cpi:<12} {name}")
    if not links:
        print("no courses parsed; the login state may be dead or the "
              "page format changed", file=sys.stderr)
        return 1
    return 0


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("command", choices=["check", "courses"])
    ap.add_argument("--cookies", required=True,
                    help="path to the user's own cookies file (0600)")
    a = ap.parse_args()
    entries = load_cookies(a.cookies)
    curl = Curl(entries)
    try:
        rc = cmd_check(curl) if a.command == "check" else cmd_courses(curl)
    finally:
        curl.close()
    sys.exit(rc)


if __name__ == "__main__":
    main()
