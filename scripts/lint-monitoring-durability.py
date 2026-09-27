#!/usr/bin/env python3
"""The monitoring stack's durability and self-observation invariants.

BEST EFFORT, NOT PROOF. This reads the committed manifests under
kubernetes/infrastructure/monitoring/. It says nothing about what is live --
that is what the alerts it requires are for.

Four failures on 2026-09-22 are what this exists to keep fixed. Each was
invisible to every check the repository already had, because each was a
perfectly valid manifest:

  1. Loki kept 14 days of logs -- container logs, Kubernetes events, every
     delivered alert, and MinIO's S3 audit trail -- in a hostPath on one
     node, pinned there by a nodeSelector. Losing that node lost the history
     and the ability to reschedule. vmsingle had the same shape and had
     already been migrated; nothing stopped the next component doing it
     again, or Loki quietly going back.
  2. Container limits were set once and never revisited: Loki spent the day
     within ~57Mi of an OOMKill and node-exporter was CPU-throttled on all
     five nodes. A missing limit is a different failure of the same kind.
  3. A PersistentVolumeClaim on a Delete-reclaim StorageClass is one removed
     file away from deleting its volume; vmsingle carried
     Prune=false,Delete=false for that reason and nothing required the next
     one to.
  4. The stack watched everything except its own log pipeline. Fluent Bit was
     not scraped at all, so "logs stopped arriving from a node" and "the
     MinIO audit webhook stopped being received" were both unobservable, and
     the evidence of health was that nobody had complained.

The checks:

  C1  hostPath is allowlisted per workload and path. Node-local reads (/proc,
      /sys, container logs) and genuinely per-node state (Fluent Bit's tail
      positions) are legitimate; a component's DATA is not. A new hostPath
      needs a reviewed change here, which is the point.
  C2  every PersistentVolumeClaim carries Prune=false,Delete=false.
  C3  every container and initContainer sets cpu+memory requests AND limits.
  C4  the log pipeline is monitored: Fluent Bit is scraped at the endpoint
      that actually serves Prometheus text, and alerts exist on the log store
      being down, on shippers not being scraped, on failed-retry drops and on
      total ingestion stall.
  C5  every alert rule carries severity and class labels and a summary.
  C6  no container declares a hostPort. `monitoring` is in scope for
      kubernetes/cluster/policies/host-exposure.yaml, which denies hostPort
      outside kube-system -- so a manifest with one is admitted only for as
      long as nobody recreates the pod.
  C7  every `*_file:` path in a ConfigMap that points into a mounted Secret
      names a key that the committed Secret manifest carries. A missing key
      is not a load error -- Alertmanager reads url_file when it SENDS -- so
      the config validates, the pod starts, and every notification to that
      receiver fails. SOPS leaves key names readable (.sops.yaml encrypts
      values only), so this is checkable without decrypting anything.

Fails closed: an unreadable or unparsable manifest is an error, not a skip.
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

import yaml

MONITORING_DIR = "kubernetes/infrastructure/monitoring"

# C1. Keyed by (kind, name) -> the hostPath paths that workload may mount.
# Each entry is a claim that this path is node-local BY NATURE: reading it
# from one node tells you about that node, and losing the node loses nothing
# that was not already lost with it. Component data does not qualify -- that
# is what a PersistentVolumeClaim is for.
ALLOWED_HOSTPATHS = {
    ("DaemonSet", "node-exporter"): {
        "/proc",  # the host's own process table, by definition per-node
        "/sys",
        "/",
        "/var/lib/node-exporter/textfile_collector",  # written per node
    },
    ("DaemonSet", "fluent-bit"): {
        "/var/log",  # the node's container logs: the thing being shipped
        "/var/lib/docker/containers",
        "/var/lib/monitoring/fluent-bit-positions",  # per-node tail offsets
    },
}

# C4. What "the log pipeline is monitored" means, concretely.
REQUIRED_SCRAPE_JOB = "fluent-bit"
# Fluent Bit serves Prometheus text here, not at /metrics (DOCUMENTED:
# Fluent Bit "Monitoring" docs). Scraping the default path yields a target
# that is up and produces nothing, which is worse than a target that is down.
REQUIRED_METRICS_PATH = "/api/v2/metrics/prometheus"
REQUIRED_ALERT_EXPRS = {
    'up{job="loki"}': "the log store being down",
    'up{job="fluent-bit"}': "log shippers not being scraped",
    "fluentbit_output_retries_failed_total": "records dropped after failed retries",
    "fluentbit_output_proc_records_total": "delivery to the log store stalling",
}


def load_docs(path: Path):
    """Every YAML document in one file. Unreadable or unparsable is an error."""
    try:
        return [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d]
    except (OSError, yaml.YAMLError) as exc:
        raise ValueError(f"{path}: cannot parse: {exc}") from exc


def manifests(root: Path):
    """(path, doc) for every document in the monitoring directory."""
    directory = root / MONITORING_DIR
    if not directory.is_dir():
        raise ValueError(f"{MONITORING_DIR} does not exist")
    for path in sorted(directory.glob("*.yaml")):
        for doc in load_docs(path):
            yield path, doc


def pod_spec(doc):
    """The PodSpec of a workload document, or None for anything else."""
    if doc.get("kind") in ("Deployment", "DaemonSet", "StatefulSet", "Job"):
        return doc.get("spec", {}).get("template", {}).get("spec", {})
    return None


def rel(root: Path, path: Path) -> str:
    return path.relative_to(root).as_posix()


def check_hostpaths(root: Path) -> list[str]:
    errors = []
    for path, doc in manifests(root):
        spec = pod_spec(doc)
        if spec is None:
            continue
        key = (doc["kind"], doc.get("metadata", {}).get("name", "?"))
        allowed = ALLOWED_HOSTPATHS.get(key, set())
        for volume in spec.get("volumes", []) or []:
            host_path = (volume.get("hostPath") or {}).get("path")
            if host_path is None:
                continue
            if host_path not in allowed:
                errors.append(
                    f"{rel(root, path)}: {key[0]} {key[1]} mounts hostPath {host_path}, "
                    "which is not allowlisted in scripts/lint-monitoring-durability.py. "
                    "Component data belongs on a PersistentVolumeClaim: a hostPath is "
                    "the only copy, and it pins the pod to one node."
                )
    return errors


def check_pvc_protection(root: Path) -> list[str]:
    errors = []
    for path, doc in manifests(root):
        if doc.get("kind") != "PersistentVolumeClaim":
            continue
        name = doc.get("metadata", {}).get("name", "?")
        options = (doc.get("metadata", {}).get("annotations") or {}).get(
            "argocd.argoproj.io/sync-options", ""
        )
        present = {opt.strip() for opt in options.split(",")}
        missing = {"Prune=false", "Delete=false"} - present
        if missing:
            errors.append(
                f"{rel(root, path)}: PersistentVolumeClaim {name} is missing "
                f"{', '.join(sorted(missing))} in argocd.argoproj.io/sync-options. "
                "The StorageClass reclaims with Delete, so removing this file from Git "
                "would delete the volume and everything in it."
            )
    return errors


def check_resources(root: Path) -> list[str]:
    errors = []
    for path, doc in manifests(root):
        spec = pod_spec(doc)
        if spec is None:
            continue
        owner = f"{doc['kind']} {doc.get('metadata', {}).get('name', '?')}"
        containers = (spec.get("containers") or []) + (spec.get("initContainers") or [])
        for container in containers:
            resources = container.get("resources") or {}
            for section in ("requests", "limits"):
                for resource in ("cpu", "memory"):
                    if (resources.get(section) or {}).get(resource) is None:
                        errors.append(
                            f"{rel(root, path)}: {owner} container "
                            f"{container.get('name', '?')} sets no {section}.{resource}. "
                            "Unbounded containers evict their neighbours; unrequested "
                            "ones are scheduled as if they were free."
                        )
    return errors


def scrape_jobs(root: Path) -> list[dict]:
    """The scrape_configs vmagent is given, from its ConfigMap."""
    for path, doc in manifests(root):
        if doc.get("kind") != "ConfigMap":
            continue
        raw = (doc.get("data") or {}).get("scrape.yml")
        if raw is None:
            continue
        try:
            parsed = yaml.safe_load(raw) or {}
        except yaml.YAMLError as exc:
            raise ValueError(f"{rel(root, path)}: scrape.yml does not parse: {exc}") from exc
        return parsed.get("scrape_configs") or []
    raise ValueError("no ConfigMap in the monitoring directory holds a scrape.yml")


def alert_rules(root: Path) -> list[dict]:
    """Every alerting rule vmalert is given, from its ConfigMap."""
    for path, doc in manifests(root):
        if doc.get("kind") != "ConfigMap":
            continue
        raw = (doc.get("data") or {}).get("rules.yml")
        if raw is None:
            continue
        try:
            parsed = yaml.safe_load(raw) or {}
        except yaml.YAMLError as exc:
            raise ValueError(f"{rel(root, path)}: rules.yml does not parse: {exc}") from exc
        return [
            rule
            for group in parsed.get("groups") or []
            for rule in group.get("rules") or []
            if "alert" in rule
        ]
    raise ValueError("no ConfigMap in the monitoring directory holds a rules.yml")


def check_log_pipeline_monitored(root: Path) -> list[str]:
    errors = []
    jobs = {job.get("job_name"): job for job in scrape_jobs(root)}
    job = jobs.get(REQUIRED_SCRAPE_JOB)
    if job is None:
        errors.append(
            f"vmagent has no {REQUIRED_SCRAPE_JOB} scrape job. Without it no "
            "fluentbit_* series exist, and every alert below evaluates over metrics "
            "that are simply absent -- which is silence, not health."
        )
    elif job.get("metrics_path") != REQUIRED_METRICS_PATH:
        errors.append(
            f"vmagent's {REQUIRED_SCRAPE_JOB} job scrapes "
            f"{job.get('metrics_path', '/metrics (default)')}, not {REQUIRED_METRICS_PATH}. "
            "Fluent Bit serves Prometheus text only at that path."
        )

    exprs = " ".join(str(rule.get("expr", "")) for rule in alert_rules(root))
    for needle, what in REQUIRED_ALERT_EXPRS.items():
        if needle not in exprs:
            errors.append(
                f"no alert rule references {needle}, so nothing alerts on {what}."
            )
    return errors


def check_alert_metadata(root: Path) -> list[str]:
    errors = []
    for rule in alert_rules(root):
        name = rule.get("alert")
        labels = rule.get("labels") or {}
        annotations = rule.get("annotations") or {}
        for label in ("severity", "class"):
            if not labels.get(label):
                errors.append(
                    f"alert {name} has no {label} label: Alertmanager routes on severity "
                    "and inhibits on class, so an unlabelled alert routes to the default "
                    "receiver and inhibits nothing."
                )
        if not annotations.get("summary"):
            errors.append(f"alert {name} has no summary annotation: it would page with no text.")
    return errors


def check_hostports(root: Path) -> list[str]:
    """C6. A hostPort here is a pod that cannot be recreated.

    Found the hard way on 2026-09-22. node-exporter declared hostPort 9100 and
    ran happily for a week -- its pods predated
    kubernetes/cluster/policies/host-exposure.yaml, and admission only runs
    when a pod is CREATED. The first routine change to the DaemonSet rolled a
    pod, the replacement was denied, the old one was already gone, and
    veridex-server-3 lost node-exporter with maxUnavailable=1 holding the
    rollout. A reboot or an image bump would have done the same thing, with no
    change to blame.

    hostNetwork is legitimate here -- it is how node-exporter reaches the
    host -- but a hostNetwork pod may not declare `ports` either: the API
    server DEFAULTS hostPort to containerPort for every declared port when
    hostNetwork is set, so the created pod carries a hostPort nobody wrote
    and admission denies it. Removing only the explicit hostPort (PR #153)
    left the DaemonSet still undeployable for exactly that reason, and the
    rollout stalled at 1 of 5 nodes on 2026-09-22 (VERIFIED live).
    """
    errors = []
    for path, doc in manifests(root):
        spec = pod_spec(doc)
        if spec is None:
            continue
        owner = f"{doc['kind']} {doc.get('metadata', {}).get('name', '?')}"
        containers = (spec.get("containers") or []) + (spec.get("initContainers") or [])
        for container in containers:
            if spec.get("hostNetwork") and container.get("ports"):
                errors.append(
                    f"{rel(root, path)}: {owner} container {container.get('name', '?')} "
                    "runs with hostNetwork and declares ports. The API server defaults "
                    "hostPort to containerPort for a hostNetwork pod, so the created pod "
                    "carries a hostPort and host-exposure.yaml denies it. Under hostNetwork "
                    "the container already listens on the node; drop the ports stanza and "
                    "address the port by number in probes."
                )
            for port in container.get("ports") or []:
                if port.get("hostPort"):
                    errors.append(
                        f"{rel(root, path)}: {owner} container {container.get('name', '?')} "
                        f"declares hostPort {port['hostPort']}. host-exposure.yaml denies "
                        "hostPort in this namespace, so this pod is admitted only until "
                        "something recreates it -- a rollout, a reboot, an eviction. With "
                        "hostNetwork the port is already on the host; without it, route "
                        "through the ingress controller."
                    )
    return errors


# C7. `url_file: /path`, `bot_token_file: /path`, ... inside config text.
FILE_REFERENCE = re.compile(r"\b\w+_file:\s*[\"']?(/[^\s\"']+)")


def check_secret_file_references(root: Path) -> list[str]:
    secrets, mounts, configs = {}, {}, []
    for path, doc in manifests(root):
        kind, name = doc.get("kind"), doc.get("metadata", {}).get("name", "?")
        if kind == "Secret":
            secrets[name] = set(doc.get("stringData") or {}) | set(doc.get("data") or {})
        elif kind == "ConfigMap":
            for key, text in (doc.get("data") or {}).items():
                configs.append((path, name, key, str(text)))
        spec = pod_spec(doc)
        if spec is None:
            continue
        by_volume = {v["name"]: v["secret"]["secretName"]
                     for v in spec.get("volumes") or [] if (v.get("secret") or {}).get("secretName")}
        for container in (spec.get("containers") or []) + (spec.get("initContainers") or []):
            for mount in container.get("volumeMounts") or []:
                if mount.get("name") in by_volume:
                    mounts[mount["mountPath"].rstrip("/")] = by_volume[mount["name"]]
    errors = []
    for path, cm, key, text in configs:
        for ref in FILE_REFERENCE.findall(text):
            directory, _, filename = ref.rpartition("/")
            secret = mounts.get(directory)
            if secret is None:
                continue
            if secret not in secrets:
                errors.append(f"{rel(root, path)}: ConfigMap {cm} key {key} reads {ref} from Secret "
                              f"{secret}, which has no manifest in {MONITORING_DIR}.")
            elif filename not in secrets[secret]:
                errors.append(f"{rel(root, path)}: ConfigMap {cm} key {key} reads {ref}, but Secret "
                              f"{secret} has no key {filename!r} (has: {', '.join(sorted(secrets[secret]))}). "
                              "The config would load and every send through it would fail. Commit the "
                              "re-encrypted Secret carrying that key in the same change.")
    return errors


CHECKS = (
    ("C1 hostPath allowlist", check_hostpaths),
    ("C2 PVC prune/delete protection", check_pvc_protection),
    ("C3 container requests and limits", check_resources),
    ("C4 log pipeline monitored", check_log_pipeline_monitored),
    ("C5 alert metadata", check_alert_metadata),
    ("C6 no hostPort", check_hostports),
    ("C7 Secret file references resolve", check_secret_file_references),
)


def validate(root: Path) -> list[str]:
    errors = []
    for _, check in CHECKS:
        errors.extend(check(root))
    return errors


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    args = ap.parse_args()
    root = Path(args.root).resolve()
    try:
        errors = validate(root)
    except ValueError as exc:
        print(f"ERROR: {exc}")
        return 1
    if errors:
        for error in errors:
            print(f"ERROR: {error}")
        print(f"{len(errors)} monitoring durability violation(s).")
        return 1
    print(f"monitoring durability: {len(CHECKS)} checks pass.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
