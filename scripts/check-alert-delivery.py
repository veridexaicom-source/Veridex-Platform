#!/usr/bin/env python3
"""Prove, from live metrics, that Alertmanager is delivering -- heartbeat included.

Reads VictoriaMetrics through Grafana's data source proxy with a Viewer-role
Grafana service account token (GRAFANA_READ_TOKEN). Read only: it issues GET
instant queries and nothing else.

Checks, over --window (default 30m):

  A1  Alertmanager is up (up{job="alertmanager"} == 1).
  A2  Its last config reload succeeded
      (alertmanager_config_last_reload_successful == 1).
  A3  No notification failed on any receiver
      (increase(alertmanager_notifications_failed_total) == 0).
  H1  The heartbeat-audit receiver sends at the D25 rate. Its two webhooks
      (alert sink + IRM heartbeat) each fire every 2 minutes, so the receiver
      makes about 1 send per minute. The pre-D25 config (5m/5m route, sink
      only) made 0.1 per minute. Requiring 80% of the D25 rate therefore
      proves the new route and the second webhook are live, and A3 proves the
      IRM heartbeat URL accepted every ping (a failed send counts there).
  H2  No 10-minute gap: in every 10-minute stretch of the window,
      heartbeat-audit sent at least twice. A 10-minute gap is exactly what
      makes IRM page (heartbeat timeout 600s).

H1/H2 need the receiver_name label, which Alertmanager v0.34.0 adds only with
--enable-feature=receiver-name-in-metrics (notify/metrics.go). Without it the
checks fail rather than guess.

No data is a failure, never a pass: "could not see" and "healthy" must not
look the same. The token is never printed.

Exit: 0 all checks pass, 1 a check failed, 2 the query itself failed.

  --window   PromQL duration, at least 10m (default 30m).
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

DATASOURCE_UID = "victoriametrics"  # grafana.yaml provisioning
RECEIVER = "heartbeat-audit"
SENDS_PER_MINUTE = 1.0  # 2 webhooks, each every 2 minutes
MIN_RATE_FRACTION = 0.8
GAP_WINDOW = "10m"  # IRM heartbeat timeout
MIN_SENDS_PER_GAP_WINDOW = 2

DURATION = re.compile(r"^(\d+)([mh])$")


class QueryError(Exception):
    pass


def minutes(duration: str) -> int:
    match = DURATION.match(duration)
    if not match:
        raise ValueError(f"window must look like 30m or 2h, got {duration!r}")
    value, unit = int(match.group(1)), match.group(2)
    return value * (60 if unit == "h" else 1)


class Grafana:
    def __init__(self, url: str, token: str) -> None:
        self.base = url.rstrip("/") + f"/api/datasources/proxy/uid/{DATASOURCE_UID}/api/v1/query"
        self.headers = {"Authorization": f"Bearer {token}", "Accept": "application/json"}

    def query(self, expr: str) -> list[dict]:
        url = self.base + "?" + urllib.parse.urlencode({"query": expr})
        request = urllib.request.Request(url, method="GET", headers=self.headers)
        try:
            with urllib.request.urlopen(request, timeout=30) as response:
                body = json.loads(response.read() or b"{}")
        except urllib.error.HTTPError as exc:
            hint = " (token missing the Viewer role or expired?)" if exc.code in (401, 403) else ""
            raise QueryError(f"HTTP {exc.code} from Grafana{hint}")
        except (urllib.error.URLError, TimeoutError, json.JSONDecodeError) as exc:
            raise QueryError(f"cannot query Grafana: {type(exc).__name__}")
        if body.get("status") != "success":
            raise QueryError(f"query rejected: {str(body.get('error', 'unknown'))[:200]}")
        return body.get("data", {}).get("result", [])


def scalar(result: list[dict]) -> float | None:
    """The single value of a one-series instant result, or None if there is none."""
    if len(result) != 1:
        return None
    return float(result[0]["value"][1])


def run(argv: list[str], environ=os.environ, log=print) -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--grafana-url", required=True, help="e.g. https://grafana.veridexeai.com")
    ap.add_argument("--window", default="30m")
    args = ap.parse_args(argv)

    token = environ.get("GRAFANA_READ_TOKEN", "")
    if not token:
        log("ERROR: GRAFANA_READ_TOKEN is not set.")
        return 2
    try:
        window_minutes = minutes(args.window)
    except ValueError as exc:
        log(f"ERROR: {exc}")
        return 2
    if window_minutes < minutes(GAP_WINDOW):
        log(f"ERROR: window must be at least {GAP_WINDOW}.")
        return 2

    w = args.window
    sel = f'receiver_name="{RECEIVER}"'
    min_sends = SENDS_PER_MINUTE * MIN_RATE_FRACTION * window_minutes
    checks = [
        ("A1 Alertmanager up", 'max(up{job="alertmanager"})', lambda v: v == 1, "== 1"),
        ("A2 last config reload succeeded", "min(alertmanager_config_last_reload_successful)",
         lambda v: v == 1, "== 1"),
        ("A3 no failed notifications", f"sum(increase(alertmanager_notifications_failed_total[{w}]))",
         lambda v: v == 0, "== 0"),
        (f"H1 {RECEIVER} sends at the D25 rate",
         f"sum(increase(alertmanager_notifications_total{{{sel}}}[{w}]))",
         lambda v: v >= min_sends, f">= {min_sends:g}"),
        (f"H2 no {GAP_WINDOW} gap in {RECEIVER}",
         f"min_over_time(sum(increase(alertmanager_notifications_total{{{sel}}}[{GAP_WINDOW}]))[{w}:1m])",
         lambda v: v >= MIN_SENDS_PER_GAP_WINDOW, f">= {MIN_SENDS_PER_GAP_WINDOW}"),
    ]

    grafana = Grafana(args.grafana_url, token)
    failed = 0
    for name, expr, ok, want in checks:
        try:
            value = scalar(grafana.query(expr))
        except QueryError as exc:
            log(f"ERROR: {name}: {exc}")
            return 2
        if value is None:
            verdict = "FAIL (no data)"
        elif ok(value):
            verdict = "PASS"
        else:
            verdict = "FAIL"
        if verdict != "PASS":
            failed += 1
        shown = "-" if value is None else f"{value:g}"
        log(f"{verdict:<15} {name}: {shown} (want {want})")

    if failed:
        log(f"{failed} check(s) failed over the last {w}.")
        return 1
    log(f"all checks pass over the last {w}.")
    return 0


if __name__ == "__main__":
    sys.exit(run(sys.argv[1:]))
