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
import json
import re
import sys
from pathlib import Path

import yaml

GROUP = "admissionregistration.k8s.io"
KINDS = ("ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding")
GUARD_PREFIX = "veridex-o10-"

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
        fails.append("controller.sync.timeout.seconds: 0 (the default) means no operation timeout; a stalled "
                     "sync is never terminated and blocks self-heal of the guard indefinitely (review W1)")
    w = worst_case_wait(t, b, f, c)
    if w is None:
        fails.append("self-heal worst-case wait is unbounded or overflows; cannot meet the objective")
    elif s_to != 0:
        # A stalled operation must time out before the next self-heal attempt
        # can start, so the recovery bound is the two together.
        combined = w + s_to
        if combined > MAX_SELF_HEAL_WAIT_SECONDS:
            fails.append(f"combined worst-case recovery {combined}s (self-heal wait {w}s + sync timeout {s_to}s) "
                         f"exceeds the {MAX_SELF_HEAL_WAIT_SECONDS}s objective")
        elif not fails:
            mode = "fixed timeout" if b == 0 else f"backoff {b}s x{f} cap {c}s"
            allowed.append(f"combined worst-case recovery {combined}s (self-heal wait {w}s, {mode}; sync timeout "
                           f"{s_to}s) within the {MAX_SELF_HEAL_WAIT_SECONDS}s objective")
    return fails, allowed, notes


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
            if a.startswith("argocd.argoproj.io/"):
                fails.append(f"{obj.get('kind')} {name}: annotation {a} (e.g. ignore-resource-updates) is not allowed on the guard")
    if seen == 0:
        fails.append("no veridex-o10-* guard objects in the input; nothing to check (is the guard deployed?)")
    else:
        notes.append(f"{seen} guard objects checked for argocd.argoproj.io/* annotations")
    return fails, notes


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--argocd-cm", required=True, help="kubectl get configmap argocd-cm -o json output")
    ap.add_argument("--guard-objects", help="kubectl get validatingadmissionpolicies,validatingadmissionpolicybindings -o json output")
    ap.add_argument("--argocd-cmd-params-cm", metavar="FILE|absent",
                    help="kubectl get configmap argocd-cmd-params-cm -o json output, or the word "
                         "'absent' if the ConfigMap does not exist (defaults then apply)")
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
