#!/usr/bin/env python3
"""Local CONNECT relay: Chromium -> 127.0.0.1:18081 -> upstream egress proxy.
Reads upstream proxy URL from env (HTTPS_PROXY). No secrets are written anywhere."""
import base64, os, socket, threading, urllib.parse

UP = urllib.parse.urlparse(os.environ.get("HTTPS_PROXY") or os.environ.get("https_proxy"))
UP_HOST, UP_PORT = UP.hostname, UP.port or 3128
AUTH = None
if UP.username:
    raw = f"{urllib.parse.unquote(UP.username)}:{urllib.parse.unquote(UP.password or '')}"
    AUTH = "Basic " + base64.b64encode(raw.encode()).decode()

def handle(client):
    try:
        data = b""
        while b"\r\n\r\n" not in data:
            chunk = client.recv(4096)
            if not chunk:
                return
            data += chunk
        line = data.split(b"\r\n", 1)[0].decode(errors="ignore")
        parts = line.split()
        if len(parts) < 2 or parts[0].upper() != "CONNECT":
            client.sendall(b"HTTP/1.1 405 Method Not Allowed\r\n\r\n")
            return
        hostport = parts[1]
        upstream = socket.create_connection((UP_HOST, UP_PORT), timeout=30)
        req = f"CONNECT {hostport} HTTP/1.1\r\nHost: {hostport}\r\n"
        if AUTH:
            req += f"Proxy-Authorization: {AUTH}\r\n"
        req += "\r\n"
        upstream.sendall(req.encode())
        resp = b""
        while b"\r\n\r\n" not in resp:
            chunk = upstream.recv(4096)
            if not chunk:
                return
            resp += chunk
        if b" 200 " not in resp.split(b"\r\n", 1)[0]:
            client.sendall(resp)
            return
        client.sendall(b"HTTP/1.1 200 Connection Established\r\n\r\n")
        def pump(src, dst):
            try:
                while True:
                    d = src.recv(65536)
                    if not d:
                        break
                    dst.sendall(d)
            except OSError:
                pass
            finally:
                try:
                    dst.shutdown(socket.SHUT_WR)
                except OSError:
                    pass
        t = threading.Thread(target=pump, args=(upstream, client), daemon=True)
        t.start()
        pump(client, upstream)
        t.join(timeout=5)
    except OSError:
        pass
    finally:
        try:
            client.close()
        except OSError:
            pass

srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
srv.bind(("127.0.0.1", 18081))
srv.listen(50)
print("relay listening on 127.0.0.1:18081 -> upstream proxy", flush=True)
while True:
    c, _ = srv.accept()
    threading.Thread(target=handle, args=(c,), daemon=True).start()
