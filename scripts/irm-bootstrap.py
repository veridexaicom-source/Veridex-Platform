#!/usr/bin/env python3
"""Converge the Veridex objects in Grafana Cloud IRM, re-runnably.

Grafana IRM is where a P0/P1 becomes a push, an SMS or a phone call. Its
objects live in Grafana Cloud, outside Git, so this script is their single
writer: it creates what is missing, leaves what already matches alone, and
refuses to overwrite anything that differs -- a drifted escalation chain is
reported and the run fails, because silently "fixing" it could undo a change
an on-call administrator made on purpose.

Converged objects (docs/operations/alert-notification-matrix.md):

  escalation chain  veridex-platform
    step 1          notify_persons (important) -> the named responder.
                    Push/SMS/voice timing is each responder's own Important
                    notification rules in IRM, not a chain step.
  integration       veridex-alertmanager (type alertmanager), default route
                    -> veridex-platform
  heartbeat         the same integration's heartbeat (D25 dead-man's switch).
                    IRM creates it with the integration; this script only
                    reads its link. Its timeout is set in the IRM UI -- the
                    public API exposes the heartbeat read-only.

The integration's webhook URL and heartbeat URL are credentials (anyone
holding one can page on-call, or keep a dead fabric looking alive). Neither is
ever printed. --secret-out writes both into a Kubernetes Secret manifest for
the caller to SOPS-encrypt; nothing else sees them.

Heartbeat shape, VERIFIED against the Grafana OnCall source that IRM is built
on (github.com/grafana/oncall af0fbd4, 2026-03-24) and ASSUMED to hold for
Grafana Cloud IRM until the first --apply run proves it: the integration
object carries `heartbeat: {"link": ...}` (or null), the link is the
integration link + "heartbeat/", an alertmanager integration gets one on
creation with a 600s timeout, and expiry raises an alert on that integration.
The script fails closed if the link is missing or not of that form.

API reference: grafana.com/docs/grafana-cloud/alerting-and-irm/irm/reference/oncall-api/
Auth is a Grafana Cloud service account token (Authorization: Bearer) plus
X-Grafana-URL naming the stack.

  --dry-run   read only: report what would be created, write nothing.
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
from pathlib import Path

CHAIN_NAME = "veridex-platform"
INTEGRATION_NAME = "veridex-alertmanager"
INTEGRATION_TYPE = "alertmanager"
SECRET_NAME = "alertmanager-irm-webhook"
SECRET_NAMESPACE = "monitoring"
SECRET_KEY = "url"
HEARTBEAT_SECRET_KEY = "heartbeat-url"

# Integration links look like <api>/integrations/v1/<type>/<token>/. Redact
# them from anything echoed back from the API, error bodies included.
LINK = re.compile(r"\S*/integrations/v1/\S+")


class Drift(Exception):
    """IRM holds a Veridex object that differs from what this script creates."""


class Api:
    def __init__(self, api_url: str, stack_url: str, token: str) -> None:
        self.base = api_url.rstrip("/") + "/api/v1/"
        self.headers = {
            "Authorization": f"Bearer {token}",
            "X-Grafana-URL": stack_url.rstrip("/"),
            "Content-Type": "application/json",
            "Accept": "application/json",
        }

    def call(self, method: str, url: str, body: dict | None = None) -> dict:
        if not url.startswith("http"):
            url = self.base + url
        data = json.dumps(body).encode() if body is not None else None
        request = urllib.request.Request(url, data=data, method=method, headers=self.headers)
        try:
            with urllib.request.urlopen(request, timeout=30) as response:
                raw = response.read()
        except urllib.error.HTTPError as exc:
            detail = LINK.sub("<redacted>", exc.read().decode(errors="replace"))[:300]
            raise SystemExit(f"ERROR: {method} {url.removeprefix(self.base)} -> HTTP {exc.code}: {detail}")
        return json.loads(raw) if raw else {}

    def list(self, path: str) -> list[dict]:
        items, url = [], path
        while url:
            page = self.call("GET", url)
            items.extend(page.get("results", []))
            url = page.get("next")
        return items


def ensure_chain(api: Api, dry: bool, log) -> dict | None:
    found = [c for c in api.list("escalation_chains/") if c.get("name") == CHAIN_NAME]
    if len(found) > 1:
        raise Drift(f"{len(found)} escalation chains are named {CHAIN_NAME}")
    if found:
        log(f"escalation chain {CHAIN_NAME}: exists")
        return found[0]
    log(f"escalation chain {CHAIN_NAME}: {'would create' if dry else 'creating'}")
    return None if dry else api.call("POST", "escalation_chains/", {"name": CHAIN_NAME})


def ensure_policy(api: Api, chain: dict | None, user_id: str, dry: bool, log) -> None:
    policies = api.list(f"escalation_policies/?escalation_chain_id={chain['id']}") if chain else []
    if not policies:
        log(f"escalation policy notify_persons(important): {'would create' if dry else 'creating'}")
        if not dry:
            api.call("POST", "escalation_policies/", {
                "escalation_chain_id": chain["id"],
                "position": 0,
                "type": "notify_persons",
                "important": True,
                "persons_to_notify": [user_id],
            })
        return
    ok = (
        len(policies) == 1
        and policies[0].get("type") == "notify_persons"
        and policies[0].get("important") is True
        and user_id in (policies[0].get("persons_to_notify") or [])
    )
    if not ok:
        steps = ", ".join(str(p.get("type")) for p in policies)
        raise Drift(f"escalation chain {CHAIN_NAME} has steps [{steps}], not one important notify_persons "
                    "including the responder -- reconcile it in IRM or update this script, then re-run")
    log("escalation policy notify_persons(important): exists")


def ensure_integration(api: Api, chain: dict | None, dry: bool, log) -> dict | None:
    found = [i for i in api.list("integrations/") if i.get("name") == INTEGRATION_NAME]
    if len(found) > 1:
        raise Drift(f"{len(found)} integrations are named {INTEGRATION_NAME}")
    if found and found[0].get("type") != INTEGRATION_TYPE:
        raise Drift(f"integration {INTEGRATION_NAME} has type {found[0].get('type')}, not {INTEGRATION_TYPE}")
    if found:
        log(f"integration {INTEGRATION_NAME}: exists")
        integration = found[0]
    else:
        log(f"integration {INTEGRATION_NAME}: {'would create' if dry else 'creating'}")
        if dry:
            return None
        integration = api.call("POST", "integrations/", {"type": INTEGRATION_TYPE, "name": INTEGRATION_NAME})

    route = integration.get("default_route") or {}
    current = route.get("escalation_chain_id")
    target = chain["id"] if chain else None
    if current and current != target:
        raise Drift(f"integration {INTEGRATION_NAME} default route points at another escalation chain")
    if current == target and target:
        log(f"default route -> {CHAIN_NAME}: exists")
    else:
        log(f"default route -> {CHAIN_NAME}: {'would set' if dry else 'setting'}")
        if not dry:
            api.call("PUT", f"routes/{route['id']}/", {"escalation_chain_id": target})
    return integration


def heartbeat_link(integration: dict) -> str | None:
    """The integration's heartbeat URL, or None if IRM did not give one in the expected form."""
    link = (integration.get("heartbeat") or {}).get("link") or ""
    expected = (integration.get("link") or "") + "heartbeat/"
    return link if LINK.fullmatch(link) and link == expected else None


def secret_manifest(link: str, heartbeat: str) -> str:
    # JSON is valid YAML; sops encrypts stringData per .sops.yaml.
    return json.dumps({
        "apiVersion": "v1",
        "kind": "Secret",
        "metadata": {"name": SECRET_NAME, "namespace": SECRET_NAMESPACE},
        "type": "Opaque",
        "stringData": {SECRET_KEY: link, HEARTBEAT_SECRET_KEY: heartbeat},
    }, indent=2) + "\n"


def run(argv: list[str], environ=os.environ, log=print) -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--api-url", required=True, help="IRM > Settings > Admin & API > API URL")
    ap.add_argument("--stack-url", required=True, help="e.g. https://whitecanoe2605.grafana.net")
    ap.add_argument("--responder", required=True, help="IRM username notified by the escalation chain")
    ap.add_argument("--secret-out", type=Path, help="write the webhook Secret manifest here (plaintext -- encrypt it)")
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args(argv)

    token = environ.get("GRAFANA_IRM_TOKEN", "")
    if not token:
        log("ERROR: GRAFANA_IRM_TOKEN is not set.")
        return 1
    if args.dry_run and args.secret_out:
        log("ERROR: --secret-out needs a real run; --dry-run writes nothing.")
        return 1

    api = Api(args.api_url, args.stack_url, token)
    users = api.list(f"users/?username={urllib.parse.quote(args.responder)}")
    if len(users) != 1:
        log(f"ERROR: expected exactly one IRM user named {args.responder}, found {len(users)}.")
        return 1

    try:
        chain = ensure_chain(api, args.dry_run, log)
        ensure_policy(api, chain, users[0]["id"], args.dry_run, log)
        integration = ensure_integration(api, chain, args.dry_run, log)
    except Drift as exc:
        log(f"DRIFT: {exc}")
        return 2

    if args.dry_run:
        if integration:
            log(f"heartbeat link: {'present' if heartbeat_link(integration) else 'MISSING -- an apply run would fail'}")
        log("dry run: nothing was written.")
        return 0
    link = integration.get("link") or ""
    if not LINK.fullmatch(link):
        log("ERROR: the integration has no webhook link in the expected form.")
        return 1
    heartbeat = heartbeat_link(integration)
    if heartbeat is None:
        log(f"ERROR: integration {INTEGRATION_NAME} has no heartbeat link of the form <link>heartbeat/; "
            "check its Heartbeat tab in IRM. No Secret was written.")
        return 1
    log("heartbeat link: present")
    if args.secret_out:
        args.secret_out.write_text(secret_manifest(link, heartbeat), encoding="utf-8")
        log(f"wrote Secret {SECRET_NAMESPACE}/{SECRET_NAME} manifest (value not shown).")
    log("converged.")
    return 0


if __name__ == "__main__":
    sys.exit(run(sys.argv[1:]))
