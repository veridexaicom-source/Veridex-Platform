"""scripts/irm-bootstrap.py against an in-process fake of the IRM API.

The fake keeps only what the script touches, shaped like the documented
responses (paginated `results`/`next`, integration `link`, `heartbeat` and
`default_route`). The heartbeat mirrors Grafana OnCall: created with the
integration, link = integration link + "heartbeat/". Every write is recorded so a re-run can be proven to write
nothing, and every line the script prints is checked for the webhook link.
"""

import importlib.util
import json
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlparse

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("irm_bootstrap", ROOT / "scripts" / "irm-bootstrap.py")
irm = importlib.util.module_from_spec(spec)
spec.loader.exec_module(irm)

TOKEN = "glsa_test_token_value"
STACK = "https://example.grafana.net"


class FakeIrm:
    def __init__(self):
        self.users = [{"id": "U1", "username": "responder"}]
        self.chains, self.policies, self.integrations = [], [], []
        self.writes, self.headers = [], []
        self.base = ""
        self.page_size = 1  # force pagination on every list

    def link(self, n):
        return f"{self.base}/integrations/v1/alertmanager/SECRETLINK{n}/"

    def handle(self, method, path, query, body, headers):
        self.headers.append(headers)
        if method != "GET":
            self.writes.append((method, path, body))
        rows = None
        if path == "/api/v1/users/":
            rows = [u for u in self.users if u["username"] == query.get("username", [None])[0]]
        elif path == "/api/v1/escalation_chains/":
            if method == "POST":
                chain = {"id": f"C{len(self.chains) + 1}", "name": body["name"], "team_id": None}
                self.chains.append(chain)
                return 201, chain
            rows = self.chains
        elif path == "/api/v1/escalation_policies/":
            if method == "POST":
                policy = dict(body, id=f"P{len(self.policies) + 1}")
                self.policies.append(policy)
                return 201, policy
            chain_id = query.get("escalation_chain_id", [None])[0]
            rows = [p for p in self.policies if p["escalation_chain_id"] == chain_id]
        elif path == "/api/v1/integrations/":
            if method == "POST":
                n = len(self.integrations) + 1
                integration = {"id": f"I{n}", "name": body["name"], "type": body["type"], "link": self.link(n),
                               "heartbeat": {"link": self.link(n) + "heartbeat/"},
                               "default_route": {"id": f"R{n}", "escalation_chain_id": None}}
                self.integrations.append(integration)
                return 201, integration
            rows = self.integrations
        elif path.startswith("/api/v1/routes/") and method == "PUT":
            route_id = path.split("/")[4]
            for integration in self.integrations:
                if integration["default_route"]["id"] == route_id:
                    integration["default_route"]["escalation_chain_id"] = body["escalation_chain_id"]
                    return 200, integration["default_route"]
            return 404, {"detail": "not found"}
        if rows is None:
            return 404, {"detail": "not found"}
        page = int(query.get("page", ["1"])[0])
        start = (page - 1) * self.page_size
        more = start + self.page_size < len(rows)
        nxt = f"{self.base}{path}?{'&'.join(f'{k}={v[0]}' for k, v in query.items() if k != 'page')}&page={page + 1}"
        return 200, {"count": len(rows), "next": nxt if more else None, "previous": None,
                     "results": rows[start:start + self.page_size]}


def serve(fake):
    class Handler(BaseHTTPRequestHandler):
        def _go(self, method):
            url = urlparse(self.path)
            length = int(self.headers.get("Content-Length") or 0)
            body = json.loads(self.rfile.read(length)) if length else None
            code, payload = fake.handle(method, url.path, parse_qs(url.query), body, dict(self.headers))
            data = json.dumps(payload).encode()
            self.send_response(code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def do_GET(self):
            self._go("GET")

        def do_POST(self):
            self._go("POST")

        def do_PUT(self):
            self._go("PUT")

        def log_message(self, *args):
            pass

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    fake.base = f"http://127.0.0.1:{server.server_port}"
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


class IrmBootstrapTest(unittest.TestCase):
    def setUp(self):
        self.fake = FakeIrm()
        self.server = serve(self.fake)
        self.tmp = tempfile.TemporaryDirectory()
        self.out = Path(self.tmp.name) / "secret.yaml"

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()
        self.tmp.cleanup()

    def run_script(self, *extra, env=None):
        lines = []
        argv = ["--api-url", self.fake.base, "--stack-url", STACK, "--responder", "responder", *extra]
        code = irm.run(argv, environ={"GRAFANA_IRM_TOKEN": TOKEN} if env is None else env, log=lines.append)
        output = "\n".join(lines)
        self.assertNotIn("SECRETLINK", output, "the webhook link leaked into output")
        self.assertNotIn(TOKEN, output, "the token leaked into output")
        return code, output

    def test_fresh_run_creates_everything_and_writes_secret(self):
        code, _ = self.run_script("--secret-out", str(self.out))
        self.assertEqual(code, 0)
        self.assertEqual([c["name"] for c in self.fake.chains], [irm.CHAIN_NAME])
        [policy] = self.fake.policies
        self.assertEqual((policy["type"], policy["important"], policy["persons_to_notify"]),
                         ("notify_persons", True, ["U1"]))
        [integration] = self.fake.integrations
        self.assertEqual((integration["name"], integration["type"]), (irm.INTEGRATION_NAME, "alertmanager"))
        self.assertEqual(integration["default_route"]["escalation_chain_id"], "C1")
        secret = json.loads(self.out.read_text())
        self.assertEqual((secret["kind"], secret["metadata"]["namespace"], secret["metadata"]["name"]),
                         ("Secret", "monitoring", irm.SECRET_NAME))
        self.assertEqual(secret["stringData"]["url"], integration["link"])
        self.assertEqual(secret["stringData"]["heartbeat-url"], integration["link"] + "heartbeat/")

    def test_auth_headers(self):
        self.run_script("--dry-run")
        headers = {k.lower(): v for k, v in self.fake.headers[0].items()}
        self.assertEqual(headers["authorization"], f"Bearer {TOKEN}")
        self.assertEqual(headers["x-grafana-url"], STACK)

    def test_rerun_writes_nothing(self):
        self.assertEqual(self.run_script()[0], 0)
        before = len(self.fake.writes)
        code, output = self.run_script("--secret-out", str(self.out))
        self.assertEqual(code, 0)
        self.assertEqual(len(self.fake.writes), before, "a converged re-run must not write")
        self.assertNotIn("creating", output)
        self.assertTrue(self.out.exists())

    def test_dry_run_writes_nothing(self):
        code, output = self.run_script("--dry-run")
        self.assertEqual(code, 0)
        self.assertEqual(self.fake.writes, [])
        self.assertIn("would create", output)

    def test_drifted_route_fails_without_overwriting(self):
        self.run_script()
        self.fake.chains.append({"id": "C9", "name": "someone-elses", "team_id": None})
        self.fake.integrations[0]["default_route"]["escalation_chain_id"] = "C9"
        before = len(self.fake.writes)
        code, output = self.run_script()
        self.assertEqual(code, 2)
        self.assertIn("DRIFT", output)
        self.assertEqual(len(self.fake.writes), before)
        self.assertEqual(self.fake.integrations[0]["default_route"]["escalation_chain_id"], "C9")

    def test_drifted_policy_fails(self):
        self.run_script()
        self.fake.policies[0]["important"] = False
        code, output = self.run_script()
        self.assertEqual(code, 2)
        self.assertIn("DRIFT", output)

    def test_wrong_integration_type_fails(self):
        self.fake.integrations.append({"id": "I1", "name": irm.INTEGRATION_NAME, "type": "webhook",
                                       "link": self.fake.link(1), "default_route": {"id": "R1"}})
        code, output = self.run_script()
        self.assertEqual(code, 2)
        self.assertIn("type webhook", output)

    def test_unknown_responder_fails(self):
        self.fake.users = []
        code, output = self.run_script()
        self.assertEqual(code, 1)
        self.assertEqual(self.fake.writes, [])

    def test_missing_token_fails(self):
        code, output = self.run_script(env={})
        self.assertEqual(code, 1)
        self.assertIn("GRAFANA_IRM_TOKEN", output)

    def test_missing_heartbeat_fails_without_writing_secret(self):
        self.run_script()
        self.fake.integrations[0]["heartbeat"] = None
        code, output = self.run_script("--secret-out", str(self.out))
        self.assertEqual(code, 1)
        self.assertIn("no heartbeat link", output)
        self.assertFalse(self.out.exists(), "a Secret without the heartbeat key must not be written")

    def test_heartbeat_of_another_integration_fails(self):
        # A link that is well-formed but not this integration's: pinging it
        # would keep some other heartbeat alive and leave ours unwatched.
        self.run_script()
        self.fake.integrations[0]["heartbeat"] = {"link": self.fake.link(9) + "heartbeat/"}
        code, _ = self.run_script("--secret-out", str(self.out))
        self.assertEqual(code, 1)
        self.assertFalse(self.out.exists())

    def test_heartbeat_link_not_a_url_fails(self):
        self.run_script()
        self.fake.integrations[0]["heartbeat"] = {"link": "heartbeat/"}
        code, _ = self.run_script("--secret-out", str(self.out))
        self.assertEqual(code, 1)
        self.assertFalse(self.out.exists())

    def test_empty_links_are_not_a_heartbeat(self):
        # "" + "heartbeat/" == "heartbeat/": equality alone would accept it.
        self.run_script()
        self.fake.integrations[0]["link"] = ""
        self.fake.integrations[0]["heartbeat"] = {"link": "heartbeat/"}
        code, output = self.run_script("--dry-run")
        self.assertEqual(code, 0)
        self.assertIn("heartbeat link: MISSING", output)

    def test_dry_run_reports_heartbeat_without_printing_it(self):
        self.run_script()
        before = len(self.fake.writes)
        code, output = self.run_script("--dry-run")
        self.assertEqual(code, 0)
        self.assertIn("heartbeat link: present", output)
        self.assertEqual(len(self.fake.writes), before)
        self.fake.integrations[0]["heartbeat"] = None
        code, output = self.run_script("--dry-run")
        self.assertEqual(code, 0)
        self.assertIn("heartbeat link: MISSING", output)

    def test_api_error_redacts_link(self):
        original = self.fake.handle

        def failing(method, path, query, body, headers):
            if path == "/api/v1/escalation_chains/":
                return 500, {"detail": f"boom {self.fake.link(7)}"}
            return original(method, path, query, body, headers)

        self.fake.handle = failing
        with self.assertRaises(SystemExit) as raised:
            self.run_script()
        self.assertIn("HTTP 500", str(raised.exception))
        self.assertNotIn("SECRETLINK", str(raised.exception))


if __name__ == "__main__":
    unittest.main()
