"""scripts/check-alert-delivery.py against an in-process fake of Grafana.

The fake answers only GET instant queries on the VictoriaMetrics data source
proxy path, with a canned value per expression, and refuses anything without
the expected bearer token -- the way Grafana answers a missing or
under-privileged token. The query semantics themselves (increase, subquery
min_over_time) were exercised against a real VictoriaMetrics v1.152.0 with
imported healthy, pre-D25, 12-minute-gap and failed-delivery histories; that
needs the binary, so it is not repeated here.
"""

import importlib.util
import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlparse

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("check_alert_delivery", ROOT / "scripts" / "check-alert-delivery.py")
check = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check)

TOKEN = "glsa_read_token_value"
PATH = "/api/datasources/proxy/uid/victoriametrics/api/v1/query"
# Matched in order, so the H2 subquery (which contains H1's expression) is
# listed before H1.
HEALTHY = {
    "up{": 1, "config_last_reload_successful": 1, "failed_total": 0,
    "min_over_time": 10, "sum(increase(alertmanager_notifications_total": 30,
}


class FakeGrafana:
    def __init__(self):
        self.values = dict(HEALTHY)  # expression substring -> value, or None for no data
        self.status = 200
        self.requests = []

    def answer(self, method, path, query, headers):
        self.requests.append((method, path, query, headers.get("Authorization")))
        if headers.get("Authorization") != f"Bearer {TOKEN}":
            return 401, {"message": "Unauthorized"}
        if self.status != 200:
            return self.status, {"message": "Permission denied"}
        if method != "GET" or path != PATH:
            return 404, {"message": "not found"}
        expr = query["query"][0]
        for needle, value in self.values.items():
            if needle in expr:
                result = [] if value is None else [{"metric": {}, "value": [0, str(value)]}]
                return 200, {"status": "success", "data": {"resultType": "vector", "result": result}}
        return 200, {"status": "error", "error": f"unexpected expression {expr}"}


def serve(fake):
    class Handler(BaseHTTPRequestHandler):
        def _go(self, method):
            url = urlparse(self.path)
            code, payload = fake.answer(method, url.path, parse_qs(url.query), dict(self.headers))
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

        def log_message(self, *args):
            pass

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


class CheckAlertDeliveryTest(unittest.TestCase):
    def setUp(self):
        self.fake = FakeGrafana()
        self.server = serve(self.fake)
        self.url = f"http://127.0.0.1:{self.server.server_port}"

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()

    def run_check(self, *extra, env=None):
        lines = []
        code = check.run(["--grafana-url", self.url, *extra],
                         environ={"GRAFANA_READ_TOKEN": TOKEN} if env is None else env, log=lines.append)
        output = "\n".join(lines)
        self.assertNotIn(TOKEN, output, "the token leaked into output")
        return code, output

    def test_healthy_passes(self):
        code, output = self.run_check()
        self.assertEqual(code, 0)
        self.assertEqual(output.count("PASS"), 5)

    def test_read_only_and_authenticated(self):
        self.run_check()
        self.assertTrue(self.fake.requests)
        for method, path, _, auth in self.fake.requests:
            self.assertEqual((method, path, auth), ("GET", PATH, f"Bearer {TOKEN}"))

    def test_pre_d25_rate_fails(self):
        # 5m/5m route and one webhook: about 3 sends in 30 minutes.
        self.fake.values["sum(increase(alertmanager_notifications_total"] = 3
        code, output = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("FAIL            H1", output)

    def test_a_ten_minute_gap_fails(self):
        self.fake.values["min_over_time"] = 0
        code, output = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("FAIL            H2", output)

    def test_any_failed_notification_fails(self):
        self.fake.values["failed_total"] = 1
        code, output = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("FAIL            A3", output)

    def test_failed_reload_fails(self):
        self.fake.values["config_last_reload_successful"] = 0
        self.assertEqual(self.run_check()[0], 1)

    def test_missing_receiver_label_is_no_data_not_pass(self):
        # Without --enable-feature=receiver-name-in-metrics the selector matches nothing.
        self.fake.values["sum(increase(alertmanager_notifications_total"] = None
        self.fake.values["min_over_time"] = None
        code, output = self.run_check()
        self.assertEqual(code, 1)
        self.assertEqual(output.count("FAIL (no data)"), 2)

    def test_alertmanager_absent_is_a_failure(self):
        self.fake.values["up{"] = None
        code, output = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("FAIL (no data)  A1", output)

    def test_threshold_scales_with_window(self):
        self.fake.values["sum(increase(alertmanager_notifications_total"] = 90
        code, output = self.run_check("--window", "2h")
        self.assertEqual(code, 1)
        self.assertIn("want >= 96", output)

    def test_forbidden_token_is_a_query_error(self):
        self.fake.status = 403
        code, output = self.run_check()
        self.assertEqual(code, 2)
        self.assertIn("HTTP 403", output)
        self.assertIn("Viewer role", output)

    def test_rejected_query_is_a_query_error(self):
        self.fake.values = {}
        code, output = self.run_check()
        self.assertEqual(code, 2)
        self.assertIn("query rejected", output)

    def test_missing_token_makes_no_request(self):
        code, output = self.run_check(env={})
        self.assertEqual(code, 2)
        self.assertIn("GRAFANA_READ_TOKEN", output)
        self.assertEqual(self.fake.requests, [])

    def test_window_shorter_than_the_heartbeat_timeout_is_refused(self):
        code, output = self.run_check("--window", "5m")
        self.assertEqual(code, 2)
        self.assertEqual(self.fake.requests, [])

    def test_malformed_window_is_refused(self):
        self.assertEqual(self.run_check("--window", "30")[0], 2)
        self.assertEqual(self.run_check("--window", "30m) or vector(1")[0], 2)


if __name__ == "__main__":
    unittest.main()
