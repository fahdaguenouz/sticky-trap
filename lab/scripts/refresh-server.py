#!/usr/bin/env python3
"""Tiny local helper behind the Grafana "Pull new logs from server" link.

    ./scripts/refresh-server.py          (then open http://127.0.0.1:8099/)

Clicking the button runs scripts/pull-logs.sh; Alloy notices the new lines
and Grafana shows them on the next refresh. Start it from a terminal where
your SSH key is loaded (ssh-add), because the pull uses SSH.

Safety:
- listens on 127.0.0.1 only (not reachable from the network);
- runs one fixed script, never anything taken from the request;
- the button needs a random token from the page plus a same-origin request,
  so another website open in your browser cannot trigger it;
- only one pull at a time.
"""
import html
import secrets
import subprocess
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs

HOST, PORT = "127.0.0.1", 8099
ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "pull-logs.sh"
DASHBOARD = "http://127.0.0.1:3000/d/sticky-trap-honeypot"
ALLOWED_ORIGINS = {f"http://{HOST}:{PORT}", f"http://localhost:{PORT}"}
TOKEN = secrets.token_urlsafe(32)
LOCK = threading.Lock()

PAGE = """<!doctype html><html><head><meta charset="utf-8">
<title>Pull honeypot logs</title>
<style>body{{font-family:sans-serif;background:#111217;color:#ccc;max-width:860px;margin:40px auto}}
button{{font-size:18px;padding:10px 22px;cursor:pointer}} a{{color:#6e9fff}}
pre{{background:#000;padding:12px;white-space:pre-wrap}} .ok{{color:#73bf69}} .bad{{color:#f2495c}}</style>
</head><body><h2>Sticky Trap honeypot: pull new logs</h2>
<form method="post" action="/pull"><input type="hidden" name="token" value="{token}">
<button type="submit">Pull logs from server now</button></form>
{result}
<p><a href="{dash}">&larr; back to the dashboard</a> (new events appear within ~30 s)</p>
</body></html>"""


class Handler(BaseHTTPRequestHandler):
    def _send(self, code, body):
        data = body.encode()
        self.send_response(code)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.send_header("X-Frame-Options", "DENY")
        self.send_header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'")
        self.end_headers()
        self.wfile.write(data)

    def _page(self, result=""):
        return PAGE.format(token=TOKEN, result=result, dash=DASHBOARD)

    def do_GET(self):
        if self.path != "/":
            return self._send(404, "not found")
        self._send(200, self._page())

    def do_POST(self):
        if self.path != "/pull":
            return self._send(404, "not found")
        if self.headers.get("Origin") not in ALLOWED_ORIGINS:
            return self._send(403, "forbidden: bad origin")
        length = min(int(self.headers.get("Content-Length") or 0), 1024)
        form = parse_qs(self.rfile.read(length).decode(errors="replace"))
        if not secrets.compare_digest(form.get("token", [""])[0], TOKEN):
            return self._send(403, "forbidden: bad token")
        if not LOCK.acquire(blocking=False):
            return self._send(409, self._page('<p class="bad">A pull is already running.</p>'))
        try:
            proc = subprocess.run([str(SCRIPT)], cwd=ROOT, capture_output=True,
                                  text=True, timeout=300)
            ok = proc.returncode == 0
            out = (proc.stdout + proc.stderr).strip()
            if not ok and ("Permission denied" in out or "agent" in out.lower()):
                out += ("\n\nHint: the terminal running this helper has no key loaded.\n"
                        "Stop it (Ctrl+C), then in that terminal run:\n"
                        "  eval \"$(ssh-agent -s)\" && ssh-add -t 4h ~/.ssh/sticky-trap\n"
                        "  ./scripts/refresh-server.py")
        except subprocess.TimeoutExpired:
            ok, out = False, "Timed out after 5 minutes (is the server reachable over Tailscale?)"
        finally:
            LOCK.release()
        status = '<p class="ok">Done.</p>' if ok else '<p class="bad">Pull failed.</p>'
        self._send(200, self._page(f"{status}<pre>{html.escape(out)}</pre>"))

    def log_message(self, fmt, *args):
        print("[refresh] " + fmt % args)


def key_loaded():
    """True if this terminal's ssh-agent holds at least one key."""
    try:
        return subprocess.run(["ssh-add", "-l"], capture_output=True, timeout=5).returncode == 0
    except (OSError, subprocess.TimeoutExpired):
        return False


if __name__ == "__main__":
    if not key_loaded():
        print("WARNING: no SSH key in this terminal's agent, so pulls will fail.\n"
              "  Fix:  eval \"$(ssh-agent -s)\" && ssh-add -t 4h ~/.ssh/sticky-trap\n"
              "  then start this helper again from the same terminal.\n")
    print(f"Refresh helper on http://{HOST}:{PORT}/  (Ctrl+C to stop)")
    ThreadingHTTPServer((HOST, PORT), Handler).serve_forever()
