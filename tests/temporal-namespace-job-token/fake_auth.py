# Fake auth-service for run.sh: POST /v1/workload/temporal-token. Logs the
# caller's Authorization header to /log/auth.log. MODE picks the reply;
# "down" exits at once, so the service name does not resolve.
import http.server
import os
import time

MODE = os.environ["MODE"]
if MODE == "down":
    raise SystemExit(0)
# Shaped like a JWT, but not one: the second segment is not base64 JSON.
TOKEN = "eyJhbGciOiJSUzI1NiJ9.TEMPORALTOKEN.c2lnbmF0dXJl"

REPLIES = {
    "ok": (200, '{"access_token":"%s","token_type":"Bearer","expires_in":300,"permissions":["veridex:admin"]}' % TOKEN),
    "pretty": (200, '{\n  "token_type": "Bearer",\n  "access_token": "%s",\n  "expires_in": 300\n}\n' % TOKEN),
    "multi": (200, '{"access_token":"%s"}\n{"access_token":"SECOND.TOKEN.x"}\n' % TOKEN),
    "forbidden": (403, '{"error":"workload-not-permitted"}'),
    "notoken": (200, '{"token_type":"Bearer"}'),
    "emptytoken": (200, '{"access_token":""}'),
    "inject": (200, '{"access_token":"$(touch /tmp/pwned)`touch /tmp/pwned2`;touch /tmp/pwned3"}'),
    # JSON-escaped CR LF, as a hostile issuer would send it.
    "crlf": (200, '{"access_token":"abc.def\\r\\nx-evil: 1"}'),
}


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_POST(self):
        with open("/log/auth.log", "a") as f:
            f.write(f"{self.command} {self.path} {self.headers.get('Authorization', '')}\n")
        if self.path != "/v1/workload/temporal-token":
            return self.reply(404, '{"error":"not found"}')
        if MODE == "hang":
            time.sleep(60)
        return self.reply(*REPLIES.get(MODE, (500, "{}")))

    def reply(self, code, body):
        data = body.encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


http.server.ThreadingHTTPServer(("", 8080), Handler).serve_forever()
