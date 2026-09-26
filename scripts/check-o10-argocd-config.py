#!/usr/bin/env python3
"""Acceptance check G14-B10: Argo CD cannot suppress O10 guard drift or its reconciliation.

    kubectl --context veridex-netcup -n argocd get configmap argocd-cm -o json > cm.json
    kubectl --context veridex-netcup -n argocd get configmap argocd-cmd-params-cm -o json > params.json
    python scripts/check-o10-argocd-config.py --argocd-cm cm.json --argocd-cmd-params-cm params.json
    #   (pass `--argocd-cmd-params-cm absent` if that ConfigMap does not exist)
    # after deployment, also the live guard objects:
    kubectl --context veridex-netcup get validatingadmissionpolicies,validatingadmissionpolicybindings -o json > guard.json
    python scripts/check-o10-argocd-config.py --argocd-cm cm.json --guard-objects guard.json

Read-only: it evaluates captured JSON and never contacts a cluster. The rules
are the "B10 rules for argocd-cm" in docs/security/o10-network-policy-deferral.md;
this script is their executable form. Anything it cannot evaluate with
certainty -- unparsable YAML, an unknown option, a computed JQ expression, a
non-clean JSON pointer, or ANY argocd-cm key no rule here models (for example
timeout.reconciliation) -- is a FAIL, not a pass.

Two families of Argo CD setting can hide a change to the guard:

  diff suppression       resource.customizations.ignoreDifferences.*,
                         resource.exclusions, resource.inclusions,
                         resource.compareoptions, and the legacy combined
                         resource.customizations key
  reconciliation-trigger resource.customizations.ignoreResourceUpdates.*
  suppression            (kind-specific and .all), and the per-object
                         argocd.argoproj.io/ignore-resource-updates annotation
  self-heal timing       argocd-cmd-params-cm controller.self.heal.* and the
                         status/operation processor counts, bounded by the
                         O10 drift-response objective

Exit 0 only if every rule passes.
"""

from __future__ import annotations

import argparse
import fnmatch
import json
import math
import re
import sys
from pathlib import Path

import yaml

GROUP = "admissionregistration.k8s.io"
KINDS = ("ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding")
GUARD_PREFIX = "veridex-o10-"
TRACKING_ID = "argocd.argoproj.io/tracking-id"

# ignoreResourceUpdates may cover the guard kinds only for these fields.
ALLOWED_POINTERS = ("/status", "/metadata/resourceVersion", "/metadata/generation", "/metadata/managedFields")
ALLOWED_JQ = re.compile(
    r"^\.(status|metadata\.resourceVersion|metadata\.generation|metadata\.managedFields)"
    r"(\.[A-Za-z_][A-Za-z0-9_]*)*$"
)
IRU_FIELDS = {"jsonPointers", "jqPathExpressions"}
# compareoptions keys whose effect is limited to status or to ClusterRoles.
ALLOWED_COMPAREOPTIONS = {"ignoreResourceStatusField", "ignoreAggregatedRoles"}

IRU = "resource.customizations.ignoreResourceUpdates."
IDF = "resource.customizations.ignoreDifferences."
KNOWN_TYPE_FIELDS = "resource.customizations.knownTypeFields."
NON_DRIFT_CUSTOMIZATIONS = ("resource.customizations.health.", "resource.customizations.actions.",
                            "resource.customizations.useOpenLibs.")


def key_covers_guard(suffix: str) -> bool:
    """A resource.customizations.<x>.<suffix> key covers the guard kinds when it
    is `all` or names group_kind for one of them. Argo CD keys are
    `<group>_<kind>`; a wildcard in either part is treated as covering."""
    if suffix == "all":
        return True
    group, _, kind = suffix.rpartition("_")
    group_ok = group in (GROUP, "*") or "*" in group
    kind_ok = kind in KINDS or kind == "*" or "*" in kind
    return group_ok and kind_ok


def selector_covers(entry: dict) -> bool:
    # `clusters` is deliberately ignored: this check cannot know which API
    # server URL Argo CD uses for this cluster, so an entry scoped to "some
    # other cluster" is still treated as covering. Over-cautious by design
    # (review V4): a false FAIL, never a false PASS.
    groups = entry.get("apiGroups") or []
    kinds = entry.get("kinds") or []
    return (GROUP in groups or "*" in groups) and (any(k in KINDS for k in kinds) or "*" in kinds)


def pointer_tokens(p):
    """RFC 6901 tokens of a JSON pointer, or None if it is not a clean pointer.
    Empty tokens (a trailing or doubled slash) and `.`/`..` tokens are refused:
    JSON Pointer has no parent traversal, so such a pointer is either inert or
    a mistake, and neither may be trusted as "limited to status" (review V2)."""
    if not isinstance(p, str) or not p.startswith("/"):
        return None
    toks = [t.replace("~1", "/").replace("~0", "~") for t in p[1:].split("/")]
    if any(t in ("", ".", "..") for t in toks):
        return None
    return toks


ALLOWED_POINTER_TOKENS = [pointer_tokens(a) for a in ALLOWED_POINTERS]


def pointer_allowed(p) -> bool:
    toks = pointer_tokens(p)
    return toks is not None and any(toks[: len(a)] == a for a in ALLOWED_POINTER_TOKENS)


def evaluate_iru(key: str, raw, fails: list, allowed: list):
    if not isinstance(raw, str):
        fails.append(f"{key}: value is not a string; cannot evaluate")
        return
    try:
        rule = yaml.safe_load(raw)
    except yaml.YAMLError as exc:
        fails.append(f"{key}: unparsable YAML ({exc.__class__.__name__}); cannot rule out suppression")
        return
    if not isinstance(rule, dict):
        fails.append(f"{key}: not a mapping; cannot evaluate")
        return
    unknown = set(rule) - IRU_FIELDS
    if unknown:
        fails.append(f"{key}: fields {sorted(unknown)} are not modelled; cannot rule out suppression")
    for field in IRU_FIELDS & set(rule):
        if not isinstance(rule[field], list):
            fails.append(f"{key}: {field} is not a list; cannot evaluate")
            return
    for p in rule.get("jsonPointers") or []:
        if not pointer_allowed(p):
            fails.append(f"{key}: jsonPointer {p!r} covers the guard kinds and is not limited to a runtime field")
    for e in rule.get("jqPathExpressions") or []:
        if not (isinstance(e, str) and ALLOWED_JQ.match(e.strip())):
            fails.append(f"{key}: jqPathExpression {e!r} covers the guard kinds and is not a plain path to a runtime field")
    if not unknown and all(pointer_allowed(p) for p in rule.get("jsonPointers") or []) and \
            all(isinstance(e, str) and ALLOWED_JQ.match(e.strip()) for e in rule.get("jqPathExpressions") or []):
        allowed.append(f"{key}: covers the guard kinds but only {rule.get('jsonPointers') or []} "
                       f"{rule.get('jqPathExpressions') or []} -- runtime fields; ALLOWED")


def check_argocd_cm(cm: dict):
    fails, allowed, notes = [], [], []
    data = cm.get("data") or {}
    if (cm.get("metadata") or {}).get("name") != "argocd-cm":
        fails.append("input is not the argocd-cm ConfigMap")
    for key, raw in sorted(data.items()):
        if not isinstance(raw, str):
            fails.append(f"{key}: value is not a string; cannot evaluate")
            continue
        if key.startswith(IRU):
            if key_covers_guard(key[len(IRU):]):
                evaluate_iru(key, raw, fails, allowed)
            else:
                notes.append(f"{key}: does not cover the guard kinds")
        elif key.startswith(IDF):
            if key_covers_guard(key[len(IDF):]):
                fails.append(f"{key}: ignoreDifferences covers the guard kinds")
            else:
                notes.append(f"{key}: does not cover the guard kinds")
        elif key == "resource.customizations":
            # Legacy combined form: a YAML map of "<group>/<kind>" -> settings.
            try:
                legacy = yaml.safe_load(raw) or {}
            except yaml.YAMLError:
                fails.append("resource.customizations: unparsable YAML; cannot rule out suppression")
                continue
            if not isinstance(legacy, dict):
                fails.append("resource.customizations: not a mapping; cannot evaluate")
                continue
            for gk, settings in legacy.items():
                g, _, k = str(gk).rpartition("/")
                covers = str(gk) == "all" or ((g in (GROUP, "*") or "*" in g) and (k in KINDS or "*" in k))
                if covers and isinstance(settings, dict) and ({"ignoreDifferences", "ignoreResourceUpdates"} & set(settings)):
                    fails.append(f"resource.customizations[{gk}]: legacy ignore settings cover the guard kinds")
        elif key == "resource.exclusions":
            try:
                entries = yaml.safe_load(raw) or []
            except yaml.YAMLError:
                fails.append("resource.exclusions: unparsable YAML; cannot rule out exclusion of the guard")
                continue
            if not isinstance(entries, list):
                fails.append("resource.exclusions: not a list; cannot evaluate")
                continue
            hit = [e for e in entries if isinstance(e, dict) and selector_covers(e)]
            bad = [e for e in entries if not isinstance(e, dict)]
            if hit:
                fails.append(f"resource.exclusions: excludes the guard kinds: {hit}")
            if bad:
                fails.append("resource.exclusions: non-mapping entry; cannot evaluate")
            if not hit and not bad:
                notes.append(f"resource.exclusions: {len(entries)} entries, none covering {GROUP} guard kinds")
        elif key == "resource.inclusions":
            try:
                entries = yaml.safe_load(raw) or []
            except yaml.YAMLError:
                fails.append("resource.inclusions: unparsable YAML; cannot rule out the guard being left out")
                continue
            if not (isinstance(entries, list) and any(isinstance(e, dict) and selector_covers(e) for e in entries)):
                fails.append("resource.inclusions: present and does not include the guard kinds")
        elif key in RECONCILIATION_KEYS:
            if parse_go_duration(raw) is None:
                fails.append(f"{key}: {raw!r} is not a Go duration Argo CD accepts (it would silently use the "
                             "default); treated as a FAIL")
            else:
                notes.append(f"{key}: {raw} (modelled by B10-A periodic-reconciliation fallback)")
        elif key.startswith(KNOWN_TYPE_FIELDS):
            # knownTypeFields changes how Argo CD normalises a kind for diffing.
            if key_covers_guard(key[len(KNOWN_TYPE_FIELDS):]):
                fails.append(f"{key}: knownTypeFields covers the guard kinds and changes how their diff is computed")
            else:
                notes.append(f"{key}: does not cover the guard kinds")
        elif key.startswith(NON_DRIFT_CUSTOMIZATIONS):
            # health, actions and Lua library settings change status or offer
            # UI actions; they do not change diffing or reconciliation.
            notes.append(f"{key}: health/action customization; not a drift or reconciliation setting")
        elif key == "resource.compareoptions":
            try:
                opts = yaml.safe_load(raw) or {}
            except yaml.YAMLError:
                fails.append("resource.compareoptions: unparsable YAML; cannot evaluate")
                continue
            unknown = set(opts) - ALLOWED_COMPAREOPTIONS if isinstance(opts, dict) else {"<not a mapping>"}
            if unknown:
                fails.append(f"resource.compareoptions: options {sorted(unknown)} are not known to be limited "
                             "to status or ClusterRoles; cannot rule out suppression")
        else:
            # Fail closed (review V1): argocd-cm holds settings that change when
            # and how Argo CD reconciles -- timeout.reconciliation,
            # timeout.hard.reconciliation, application.instanceLabelKey (resource
            # tracking), and more in later releases. A key no rule here models
            # is a FAIL until a reviewed rule is added for it.
            fails.append(f"{key}: argocd-cm key not modelled by B10; it may change reconciliation or "
                         "resource tracking, so it fails until a reviewed rule covers it")
    return fails, allowed, notes


# ------------------------------------------------ argocd-cmd-params-cm (B10.5)
#
# Semantics VERIFIED from Argo CD v3.5.3 source (the version roles/argocd-
# bootstrap pins; tests fail if that pin moves without re-deriving this):
#   cmd/argocd-application-controller/commands/argocd_application_controller.go
#   controller/appcontroller.go selfHealRemainingBackoff
#   util/env/env.go ParseNumFromEnv
#   manifests/install.yaml (each key wired with configMapKeyRef optional: true)
#
#   key                                             default  meaning of 0
#   controller.self.heal.timeout.seconds            0        no wait (used only when backoff is off)
#   controller.self.heal.backoff.timeout.seconds    2        backoff OFF; fixed timeout above applies
#   controller.self.heal.backoff.factor             3        delay stays constant (no growth)
#   controller.self.heal.backoff.cap.seconds        300      NO cap: delay grows without limit
#   controller.self.heal.backoff.cooldown.seconds   330      deprecated; "has no effect" in v3.5.3
#   controller.status.processors                    20       no status processing: apps never reconciled
#   controller.operation.processors                 10       no operations: self-heal never runs
#   controller.sync.timeout.seconds                 0        NO operation timeout: a stalled sync is
#                                                            never terminated (appcontroller.go only
#                                                            terminates when syncTimeout != 0), and it
#                                                            blocks every later operation, self-heal
#                                                            included, on that Application
#
# With backoff on, attempt n waits timeout * factor^(n-1); the cap is applied
# only after a step, so the FIRST delay is never capped (k8s wait.Backoff).
# A missing ConfigMap or key leaves the env var unset and the default applies.
# A malformed or out-of-range value is replaced by the default at runtime with
# only a log warning -- it is still a FAIL here: it is a mistake or tampering,
# and nothing guarantees the next release keeps that fallback.

ARGOCD_VERSION = "3.5.3"
# O10 drift-response objective, APPROVED by the owner 2026-09-22: the combined
# worst-case recovery of the guard (self-heal wait plus sync timeout) is at most
# 600 s. Only the objective is approved; how to meet it is not decided
# (docs/security/o10-network-policy-deferral.md, B10 rule 5).
MAX_SELF_HEAL_WAIT_SECONDS = 600
MAX_BACKOFF_FACTOR = 10

CMD_PARAM_DEFAULTS = {
    "controller.self.heal.timeout.seconds": 0,
    "controller.self.heal.backoff.timeout.seconds": 2,
    "controller.self.heal.backoff.factor": 3,
    "controller.self.heal.backoff.cap.seconds": 300,
    "controller.status.processors": 20,
    "controller.operation.processors": 10,
    "controller.sync.timeout.seconds": 0,
}
CMD_PARAM_NO_EFFECT = {"controller.self.heal.backoff.cooldown.seconds"}
_INT = re.compile(r"^[0-9]{1,10}$")
_INT64_MAX = 2**63 - 1


def _parse_param(key, raw, fails):
    if not isinstance(raw, str):
        fails.append(f"{key}: value is not a string; cannot evaluate")
        return None
    if not _INT.match(raw):
        fails.append(f"{key}: {raw!r} is not a plain non-negative integer (Argo CD would silently use the "
                     "default; treated as a FAIL)")
        return None
    return int(raw)


def worst_case_wait(timeout, backoff, factor, cap, attempts=64):
    """Largest wait before any single self-heal attempt, in seconds, emulating
    k8s wait.Backoff.Step as Argo CD v3.5.3 uses it, including Go's int64
    nanosecond Duration. Returns None when the wait is unbounded or the
    arithmetic would leave int64 (where Go's behaviour is not a delay one can
    rely on)."""
    if backoff == 0:
        return timeout
    ns = 1_000_000_000
    duration, cap_ns = backoff * ns, cap * ns
    worst = 0
    for _ in range(attempts):
        worst = max(worst, duration)
        if factor != 0:
            nxt = duration * factor
            if nxt > _INT64_MAX:
                return None
            duration = nxt
            if cap_ns > 0 and duration > cap_ns:
                duration = cap_ns
    if factor > 1 and cap == 0:
        return None
    return worst // ns


def check_cmd_params(cm):
    """B10 rule 5. `cm` is the argocd-cmd-params-cm ConfigMap, or None when it
    does not exist (every setting then takes its default)."""
    fails, allowed, notes = [], [], []
    if cm is None:
        notes.append("argocd-cmd-params-cm absent: every controller setting takes its v3.5.3 default "
                     "(configMapKeyRef optional: true)")
        data = {}
    else:
        if (cm.get("metadata") or {}).get("name") != "argocd-cmd-params-cm":
            fails.append("input is not the argocd-cmd-params-cm ConfigMap")
        data = cm.get("data") or {}
    val = {}
    for key, default in CMD_PARAM_DEFAULTS.items():
        if key in data:
            v = _parse_param(key, data[key], fails)
            val[key] = v
        else:
            val[key] = default
            notes.append(f"{key}: absent, default {default}")
    for key in sorted(set(data) & CMD_PARAM_NO_EFFECT):
        notes.append(f"{key}: deprecated and has no effect in Argo CD v{ARGOCD_VERSION}")
    for key in sorted(set(data) - set(CMD_PARAM_DEFAULTS) - CMD_PARAM_NO_EFFECT):
        notes.append(f"{key}: not a self-heal or processing setting; not evaluated")
    if any(v is None for v in val.values()):
        return fails, allowed, notes

    t = val["controller.self.heal.timeout.seconds"]
    b = val["controller.self.heal.backoff.timeout.seconds"]
    f = val["controller.self.heal.backoff.factor"]
    c = val["controller.self.heal.backoff.cap.seconds"]
    # The fixed timeout is used only when backoff is off (backoff timeout 0);
    # with backoff on it is inert and is not bounded (review W2).
    if b == 0 and t > MAX_SELF_HEAL_WAIT_SECONDS:
        fails.append(f"controller.self.heal.timeout.seconds: {t}s exceeds the {MAX_SELF_HEAL_WAIT_SECONDS}s objective")
    elif b != 0 and "controller.self.heal.timeout.seconds" in data:
        notes.append("controller.self.heal.timeout.seconds: inert while backoff is on "
                     "(controller.self.heal.backoff.timeout.seconds != 0)")
    if b > MAX_SELF_HEAL_WAIT_SECONDS:
        fails.append(f"controller.self.heal.backoff.timeout.seconds: {b}s exceeds the {MAX_SELF_HEAL_WAIT_SECONDS}s objective")
    if f > MAX_BACKOFF_FACTOR:
        fails.append(f"controller.self.heal.backoff.factor: {f} exceeds {MAX_BACKOFF_FACTOR}")
    if b != 0 and f > 1 and c == 0:
        fails.append("controller.self.heal.backoff.cap.seconds: 0 means no cap, and with factor "
                     f"{f} > 1 the self-heal delay grows without limit")
    if c > MAX_SELF_HEAL_WAIT_SECONDS:
        fails.append(f"controller.self.heal.backoff.cap.seconds: {c}s exceeds the {MAX_SELF_HEAL_WAIT_SECONDS}s objective")
    for key in ("controller.status.processors", "controller.operation.processors"):
        if val[key] == 0:
            fails.append(f"{key}: 0 means no {'status reconciliation' if 'status' in key else 'sync or self-heal'} runs at all")
    s_to = val["controller.sync.timeout.seconds"]
    if s_to == 0:
        # Not a FAIL by itself (owner decision O11): with no operation timeout
        # a stalled operation is never terminated, so the stalled-operation
        # scenario in B10-A has no automatic bound and needs the alert branch.
        notes.append("controller.sync.timeout.seconds: 0 (the default): no operation timeout; see B10-A "
                     "stalled-operation scenario")
    w = worst_case_wait(t, b, f, c)
    if w is None:
        fails.append("self-heal worst-case wait is unbounded or overflows; cannot meet the objective")
    elif w > MAX_SELF_HEAL_WAIT_SECONDS:
        fails.append(f"self-heal worst-case wait {w}s exceeds the {MAX_SELF_HEAL_WAIT_SECONDS}s objective")
    elif not fails:
        mode = "fixed timeout" if b == 0 else f"backoff {b}s x{f} cap {c}s"
        allowed.append(f"self-heal worst-case wait {w}s ({mode})")
    return fails, allowed, notes


def cmd_params_values(cm):
    """Parsed controller timing values (defaults applied), or None if any is
    malformed. Used by the B10-A scenario model."""
    data = {} if cm is None else (cm.get("data") or {})
    out = {}
    for key, default in CMD_PARAM_DEFAULTS.items():
        if key in data:
            raw = data[key]
            if not isinstance(raw, str) or not _INT.match(raw):
                return None
            out[key] = int(raw)
        else:
            out[key] = default
    return out


# ------------------------------------------------------------ B10-A / B10-B
#
# Owner decision O11 (docs/evidence/gate-ledger.md, 2026-09-22): within 600 s
# of unauthorized O10 guard drift, EITHER the guard is automatically restored
# and verified, OR a high-severity actionable incident alert is successfully
# delivered. An alert does not make the missing guard acceptable.
#
# Argo CD v3.5.3 behaviour this model rests on, VERIFIED from source:
#   periodic reconciliation  argocd-cm timeout.reconciliation, default 120s;
#                            0 disables it (the controller sets 100 years);
#                            plus up to timeout.reconciliation.jitter, default
#                            60s. This is the fallback when a watch event is
#                            missed.
#   self-heal                only after a SUCCESSFUL sync to the same revision;
#                            waits the self-heal backoff (cmd-params).
#   failed sync              auto-sync logs "failed previous sync attempt ...
#                            will not retry" and does NOT retry the same
#                            revision; self-heal does not override that.
#   retry policy             an AUTOMATED sync operation starts with
#                            RetryStrategy{Limit: 5} (appcontroller.go autoSync,
#                            `Retry: appv1.RetryStrategy{Limit: 5}`), replaced
#                            only when spec.syncPolicy.retry is set. So an
#                            absent policy means 5 retries with the built-in
#                            backoff (5s, x2, cap 3m), NOT zero retries.
#                            The controller decides each retry with
#                            NextRetryAt(finishedAt, retryCount) after
#                            incrementing retryCount, so retry k (k = 1..limit)
#                            waits min(duration * factor^k, maxDuration): the
#                            built-in default gives 10, 20, 40, 80, 160 s
#                            (310 s) -- exactly the 2026-09-17 cluster-policies
#                            incident. Limit 0 = no retries; Limit < 0 =
#                            unlimited. refresh: retry against the latest
#                            revision.
#   sync timeout             controller.sync.timeout.seconds; 0 = never
#                            terminate a running operation.

RECONCILIATION_KEYS = {"timeout.reconciliation", "timeout.reconciliation.jitter", "timeout.hard.reconciliation"}
RECONCILIATION_DEFAULTS = {"timeout.reconciliation": 120, "timeout.reconciliation.jitter": 60,
                           "timeout.hard.reconciliation": 0}
OBJECTIVE_SECONDS = 600
FAILURE_REASON = "The 600-second guard recovery-or-alert objective is not yet demonstrated end to end."
P1_REQUIRED_ALERT_FIELDS = {
    "guard_object", "detected_difference", "cluster_identity", "detection_timestamp",
    "elapsed_time", "argocd_ownership_sync_state", "runbook_reference",
}
B10B_INPUTS = ("cert_manager_root_cause", "cnpg_m1_m4", "hook_and_wave_durations", "retry_policy_inventory")

# Go time.ParseDuration grammar: [0-9]*(\.[0-9]*)? with at least one digit,
# units ns us µs (U+00B5) μs (U+03BC) ms s m h (review X8).
_GO_NUM = r"(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)"
_GO_UNITS = r"(?:ns|us|\u00b5s|\u03bcs|ms|s|m|h)"
_GO_DUR = re.compile(rf"^(?:{_GO_NUM}{_GO_UNITS})+$")
_GO_UNIT = {"ns": 1e-9, "us": 1e-6, "\u00b5s": 1e-6, "\u03bcs": 1e-6, "ms": 1e-3, "s": 1, "m": 60, "h": 3600}


def parse_go_duration(raw):
    """Seconds for a Go time.ParseDuration string ("120s", "3m", "1h30m", "0"),
    or None when Go would reject it. A bare "0" is valid Go; other bare
    numbers are not."""
    if not isinstance(raw, str):
        return None
    if raw == "0":
        return 0.0
    if not _GO_DUR.match(raw):
        return None
    total = 0.0
    for num, unit in re.findall(rf"({_GO_NUM})({_GO_UNITS})", raw):
        total += float(num) * _GO_UNIT[unit]
    return total


AUTOSYNC_DEFAULT_RETRY = {"limit": 5}


def retry_schedule(retry):
    """(limit, list of waits in seconds, refresh, source) for the retry
    strategy an AUTOMATED sync of this Application uses, or None if it cannot
    be evaluated. An absent spec.syncPolicy.retry is the controller's own
    auto-sync default, Limit 5 with the built-in backoff -- stated as such,
    never as zero retries (review X3)."""
    source = "spec.syncPolicy.retry"
    if retry is None:
        retry, source = AUTOSYNC_DEFAULT_RETRY, "auto-sync built-in default (no spec.syncPolicy.retry)"
    if not isinstance(retry, dict):
        return None
    limit = retry.get("limit", 0)
    if not isinstance(limit, int) or isinstance(limit, bool):
        return None
    backoff = retry.get("backoff") or {}
    dur = parse_go_duration(backoff["duration"]) if "duration" in backoff else 5.0
    mx = parse_go_duration(backoff["maxDuration"]) if "maxDuration" in backoff else 180.0
    factor = backoff.get("factor", 2)
    if dur is None or mx is None or not isinstance(factor, int) or isinstance(factor, bool) or factor < 0:
        return None
    n = 50 if limit < 0 else min(limit, 50)
    waits = []
    for k in range(1, n + 1):
        wait = dur * (factor ** k)
        if mx > 0:
            wait = min(wait, mx)
        waits.append(wait)
    return limit, waits, bool(retry.get("refresh", False)), source


def window_matches(w, app):
    """Argo CD v3.5.3 SyncWindows.Matches for one window (types.go): OR over
    applications / clusters / namespaces globs, or AND with andOperator. A
    window that sets none of them matches nothing (review X7)."""
    name = (app.get("metadata") or {}).get("name", "")
    dst = (app.get("spec") or {}).get("destination") or {}
    g = lambda pats, v: bool(v) and any(fnmatch.fnmatchcase(v, p) for p in pats)
    tests = []
    if w.get("applications"):
        tests.append(g(w["applications"], name))
    if w.get("clusters"):
        tests.append(g(w["clusters"], dst.get("name", "")) or g(w["clusters"], dst.get("server", "")))
    if w.get("namespaces"):
        tests.append(g(w["namespaces"], dst.get("namespace", "")))
    if not tests:
        return False
    return all(tests) if w.get("andOperator") else any(tests)


def windows_block(project, app):
    """Sync windows on the AppProject that apply to the guard Application and
    can stop its automated sync or self-heal. An applicable allow window
    confines automated sync to its schedule, so it blocks too."""
    out = []
    name = (app.get("metadata") or {}).get("name", "?")
    for w in ((project.get("spec") or {}).get("syncWindows")) or []:
        if not window_matches(w, app):
            continue
        if w.get("kind") == "deny":
            out.append(f"deny window {w.get('schedule')} for {w.get('duration')} applies to {name}")
        elif w.get("kind") == "allow":
            out.append(f"allow window {w.get('schedule')} applies to {name} and confines automated sync to its schedule")
        else:
            out.append(f"sync window of unknown kind {w.get('kind')!r} applies to {name}; cannot evaluate")
    return out


def _record_ok(root, rec):
    """A record must be a relative path to a regular file inside the
    repository (review X2): no absolute paths, no escape via '..'."""
    if not isinstance(rec, str) or not rec or Path(rec).is_absolute() or rec.startswith(("/", "\\")):
        return False
    base = Path(root).resolve()
    p = (base / rec).resolve()
    try:
        p.relative_to(base)
    except ValueError:
        return False
    return p.is_file()


def check_p1_evidence(ev, root):
    fails = []
    if ev is None:
        return ["P1 alert-delivery evidence not supplied; the alert branch cannot satisfy B10"]
    d = ev.get("alert_delivery_test") or {}
    within = d.get("delivered_within_seconds")
    if (not isinstance(within, (int, float)) or isinstance(within, bool) or not math.isfinite(within)
            or within <= 0 or within > OBJECTIVE_SECONDS):
        fails.append(f"P1: alert delivery not shown within {OBJECTIVE_SECONDS}s (delivered_within_seconds={within!r}); "
                     "delivery, not generation, must complete in time")
    if d.get("severity") not in ("high", "critical"):
        fails.append(f"P1: alert severity {d.get('severity')!r} is not high or critical")
    if d.get("destination_monitored") is not True or not d.get("destination"):
        fails.append("P1: alert destination missing or not shown to be monitored")
    fields = set(ev.get("alert_fields_verified") or [])
    missing = sorted(P1_REQUIRED_ALERT_FIELDS - fields)
    if missing:
        fails.append(f"P1: actionable alert fields not verified: {missing}")
    m = ev.get("missed_run_test") or {}
    if m.get("passed") is not True:
        fails.append("P1: missed-run detection not shown to have passed its test")
    for label, rec in (("alert delivery", d.get("record")), ("missed-run", m.get("record"))):
        if not _record_ok(root, rec):
            fails.append(f"P1: {label} test record {rec!r} not found in the repository")
    # The manifest only restates its records (Tier 2 review 2026-09-26,
    # finding 2), so each claim must also appear in the record it cites: a
    # hand-edited or copied manifest must not satisfy P1 on its own.
    if not fails:
        fails += _p1_claims_in_records(root, d, m, fields)
    return fails


def _record_header(text):
    """key: value lines of the record's leading fenced YAML header, if any."""
    m = re.search(r"```yaml\n(.*?)\n```", text, re.S)
    body = m.group(1) if m else text.split("\n\n", 1)[0]
    out = {}
    for line in body.splitlines():
        k, sep, v = line.partition(":")
        if sep and k and not k.startswith(" "):
            out[k.strip()] = v.strip()
    return out


def _p1_claims_in_records(root, d, m, fields):
    fails = []
    base = Path(root).resolve()
    texts = {}
    for label, rec in (("alert delivery", d.get("record")), ("missed-run", m.get("record"))):
        text = (base / rec).read_text(encoding="utf-8", errors="replace")
        h = _record_header(text)
        if not h.get("check", "").startswith("G14-B11") or h.get("result") != "PASS":
            fails.append(f"P1: {label} record {rec} is not a G14-B11 PASS record (check={h.get('check')!r}, "
                         f"result={h.get('result')!r})")
        texts[label] = text
    within = d.get("delivered_within_seconds")
    if not re.search(rf"(?<![0-9.]){re.escape(str(within))}\s?s\b", texts["alert delivery"]):
        fails.append(f"P1: delivered_within_seconds={within} is not stated in record {d.get('record')}")
    for f in sorted(fields):
        if f not in texts["alert delivery"]:
            fails.append(f"P1: alert field {f} is claimed verified but not named in record {d.get('record')}")
    if "O10DriftCheckMissed" not in texts["missed-run"]:
        fails.append(f"P1: missed-run record {m.get('record')} does not show O10DriftCheckMissed firing")
    return fails


def check_b10b(ev, root):
    if ev is None:
        return [f"B10-B evidence not supplied: {list(B10B_INPUTS)}"]
    out = []
    for k in B10B_INPUTS:
        rec = ev.get(k)
        if not _record_ok(root, rec):
            out.append(f"B10-B input {k} missing (record {rec!r} not found)")
    return out


def check_b10a(argocd_cm, cmd_params_cm, guard_app, project, p1_evidence=None, b10b_evidence=None, root=".",
               live=False):
    """Return (verdict_lines, fails). Scenario model for the guard-owning
    Application only; never applied to other Applications.

    live=True is the scheduled drift check's form (P1, G14-B11): it evaluates
    only the live configuration. The repository-evidence inputs (P1 delivery
    evidence, B10-B records) are not available in the cluster and are skipped
    -- so a live-only PASS is never a G14-B10 PASS. A nonzero sync timeout,
    which B10-B would need evidence for, fails closed in this form."""
    lines, fails, blocking = [], [], []
    spec = (guard_app or {}).get("spec") or {}
    name = ((guard_app or {}).get("metadata") or {}).get("name", "?")
    sp = spec.get("syncPolicy") or {}
    auto = sp.get("automated")

    # Preconditions: anything that stops automated repair outright.
    if auto is None:
        blocking.append("automated sync is not enabled")
    elif auto.get("enabled") is False:
        blocking.append("automated sync is disabled (automated.enabled: false)")
    elif auto.get("selfHeal") is not True:
        blocking.append("self-heal is not enabled")
    if spec.get("ignoreDifferences"):
        blocking.append("Application spec.ignoreDifferences is set")
    for w in windows_block(project or {}, guard_app or {}):
        blocking.append(w)
    for b in blocking:
        fails.append(f"B10-A {name}: {b}")

    vals = cmd_params_values(cmd_params_cm)
    data = (argocd_cm or {}).get("data") or {}
    rec = {}
    for k, default in RECONCILIATION_DEFAULTS.items():
        rec[k] = parse_go_duration(data[k]) if k in data else float(default)
    if vals is None or any(v is None for v in rec.values()):
        fails.append("B10-A: controller timing values could not be parsed; see rule 5 / argocd-cm findings")
        return lines, fails
    W = worst_case_wait(vals["controller.self.heal.timeout.seconds"], vals["controller.self.heal.backoff.timeout.seconds"],
                        vals["controller.self.heal.backoff.factor"], vals["controller.self.heal.backoff.cap.seconds"])
    period, jitter = rec["timeout.reconciliation"], rec["timeout.reconciliation.jitter"]
    fallback = None if period == 0 else period + jitter
    sched = retry_schedule(sp.get("retry"))
    if sched is None:
        fails.append("B10-A: spec.syncPolicy.retry could not be evaluated")
        return lines, fails
    limit, waits, refresh, rsource = sched
    sync_to = vals["controller.sync.timeout.seconds"]

    need_alert = []
    # Scenario D: guard deleted or changed, apply would succeed.
    if blocking or W is None:
        need_alert.append("D (drift, apply succeeds): automated repair blocked or unbounded")
        lines.append("scenario D  drift, apply succeeds       : NOT bounded (preconditions fail)")
    else:
        lines.append(f"scenario D1 drift, watch event seen      : restore sync starts <= {W}s (self-heal wait); "
                     "NOT verified -- restoration is verified only by a live G14-B9 run (P1)")
        if fallback is None:
            need_alert.append("D2 (drift, watch event missed): periodic reconciliation disabled (timeout.reconciliation 0)")
            lines.append("scenario D2 drift, watch event missed    : NOT bounded (periodic reconciliation disabled)")
        else:
            d2 = fallback + W
            lines.append(f"scenario D2 drift, watch event missed    : restore sync starts <= {d2:.0f}s "
                         f"(reconciliation {period:.0f}s + jitter {jitter:.0f}s + self-heal {W}s); NOT verified")
            if d2 > OBJECTIVE_SECONDS:
                need_alert.append(f"D2 exceeds {OBJECTIVE_SECONDS}s ({d2:.0f}s)")
    # Scenario F: the restoring apply fails (API, admission, dependency).
    if limit == 0:
        lines.append(f"scenario F  restoring apply fails        : NOT restored automatically -- {rsource} sets "
                     "Limit 0, and auto-sync will not retry a failed sync to the same revision")
    else:
        total = sum(waits)
        lim = "unlimited" if limit < 0 else str(limit)
        lines.append(f"scenario F  restoring apply fails        : {rsource}: retries {lim}, waits "
                     f"{[round(x) for x in waits[:8]]}{'...' if len(waits) > 8 else ''} (sum {total:.0f}s), "
                     f"refresh={refresh}; restoration only if the failure clears within the retries, never after "
                     "the last one (auto-sync will not start a new sync to the same revision)")
    need_alert.append("F (failed apply): automatic restoration cannot be guaranteed")
    need_alert.append("D (drift): restoration is not verified without P1's live G14-B9 check")
    # Scenario S: an operation is already running on the guard Application.
    if sync_to == 0:
        lines.append("scenario S  stalled operation           : NOT bounded (sync timeout 0 never terminates it)")
        need_alert.append("S (stalled operation): no sync timeout")
    else:
        lines.append(f"scenario S  stalled operation           : terminated after {sync_to}s, then scenario D")
        if live:
            fails.append(f"B10-B: controller.sync.timeout.seconds is {sync_to}, not 0; its B10-B evidence is "
                         "repository evidence the live check cannot evaluate")
        b10b = [] if live else check_b10b(b10b_evidence, root)
        if b10b:
            fails.append("B10-B: a nonzero global sync timeout is set without the evidence B10-B requires: " + "; ".join(b10b))

    lines.append("alert branch required for: " + "; ".join(need_alert))
    if live:
        lines.append("alert branch: P1 evidence is repository evidence; not evaluated in the live form")
        return lines, fails
    p1 = check_p1_evidence(p1_evidence, root)
    if p1:
        fails += p1
        fails.append(FAILURE_REASON)
    else:
        lines.append(f"alert branch: P1 evidence shows delivery within {OBJECTIVE_SECONDS}s")
    return lines, fails


def check_guard_objects(listing: dict):
    fails, notes = [], []
    items = listing.get("items") if listing.get("kind", "").endswith("List") else [listing]
    seen = 0
    for obj in items or []:
        name = (obj.get("metadata") or {}).get("name", "")
        if not name.startswith(GUARD_PREFIX):
            continue
        seen += 1
        for a in sorted(((obj.get("metadata") or {}).get("annotations")) or {}):
            # tracking-id is controller metadata Argo CD always writes
            # (acceptance-spec G14-B9/B10, corrected 2026-09-22). Every other
            # argocd.argoproj.io/* annotation fails: the spec names the
            # suppression ones (compare-options, sync-options, ignore-*,
            # refresh, hook*), and one this check does not model is refused
            # rather than trusted -- stricter than the spec, never weaker.
            if a.startswith("argocd.argoproj.io/") and a != TRACKING_ID:
                fails.append(f"{obj.get('kind')} {name}: annotation {a} is not allowed on the guard "
                             f"(only {TRACKING_ID} is expected)")
    if seen == 0:
        fails.append("no veridex-o10-* guard objects in the input; nothing to check (is the guard deployed?)")
    else:
        notes.append(f"{seen} guard objects checked for argocd.argoproj.io/* annotations "
                     f"({TRACKING_ID} is expected controller metadata)")
    return fails, notes


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--argocd-cm", required=True, help="kubectl get configmap argocd-cm -o json output")
    ap.add_argument("--guard-objects", help="kubectl get validatingadmissionpolicies,validatingadmissionpolicybindings -o json output")
    ap.add_argument("--argocd-cmd-params-cm", metavar="FILE|absent",
                    help="kubectl get configmap argocd-cmd-params-cm -o json output, or the word "
                         "'absent' if the ConfigMap does not exist (defaults then apply)")
    ap.add_argument("--guard-application", help="kubectl get application <guard owner> -n argocd -o json output")
    ap.add_argument("--appproject", help="the guard Application's AppProject (JSON or YAML)")
    ap.add_argument("--p1-evidence", help="P1 alert-delivery evidence manifest (YAML)")
    ap.add_argument("--b10b-evidence", help="B10-B global-timeout evidence manifest (YAML)")
    ap.add_argument("--root", default=".", help="repository root for evidence record paths")
    args = ap.parse_args()
    fails, allowed, notes = check_argocd_cm(json.loads(Path(args.argocd_cm).read_text(encoding="utf-8")))
    if args.argocd_cmd_params_cm:
        cp = None if args.argocd_cmd_params_cm == "absent" else \
            json.loads(Path(args.argocd_cmd_params_cm).read_text(encoding="utf-8"))
        f3, a3, n3 = check_cmd_params(cp)
        fails += f3
        allowed += a3
        notes += n3
    else:
        notes.append("argocd-cmd-params-cm NOT evaluated (no --argocd-cmd-params-cm given); B10 is incomplete")
        fails.append("argocd-cmd-params-cm not supplied; B10 rule 5 cannot be evaluated")
    if not (args.guard_application and args.appproject):
        fails.append("B10-A: --guard-application and --appproject are required")
        fails.append(FAILURE_REASON)
    else:
        load = lambda f: None if f is None else json.loads(Path(f).read_text(encoding="utf-8"))
        loady = lambda f: None if f is None else yaml.safe_load(Path(f).read_text(encoding="utf-8"))
        cp = None
        if args.argocd_cmd_params_cm and args.argocd_cmd_params_cm != "absent":
            cp = load(args.argocd_cmd_params_cm)
        lines, f4 = check_b10a(json.loads(Path(args.argocd_cm).read_text(encoding="utf-8")), cp,
                               load(args.guard_application), loady(args.appproject),
                               loady(args.p1_evidence), loady(args.b10b_evidence), args.root)
        for ln in lines:
            print(f"B10-A:   {ln}")
        fails += f4
    if args.guard_objects:
        f2, n2 = check_guard_objects(json.loads(Path(args.guard_objects).read_text(encoding="utf-8")))
        fails += f2
        notes += n2
    for n in notes:
        print(f"note:    {n}")
    for a in allowed:
        print(f"ALLOWED: {a}")
    for f in fails:
        print(f"FAIL:    {f}")
    print("G14-B10: " + ("FAIL" if fails else "PASS"))
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
