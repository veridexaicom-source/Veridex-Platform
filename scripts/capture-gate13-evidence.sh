#!/usr/bin/env bash
# Captures Gate 13's read-only closure evidence, one file per check
# (G13-C7..C11). Read-only: the default (read-only) kubeconfig, the
# vm-readonly metrics route, and local git. The checks themselves are
# scripts/gate13-closure-checks.py; this wrapper adds the evidence header the
# gate skill requires (sec. 5) and reads each verdict from the saved output.
#
# G13-C1..C6 and C12 are tools/gate13-minio-acceptance/run-gate13.ps1
# (operator-run, destructive). Run that first: C8 checks the heal after it.
#
# Run from the repository root, in Git Bash on the operator workstation, at
# the commit being closed, with the API tunnel up.
set -uo pipefail
OUT=docs/evidence/gates/gate-13/runtime/closure
PLAN="docs/Engineering Documents/Initial Stages Plan.txt"
mkdir -p "$OUT"

REPO=$(git rev-parse HEAD)
PC=$(git log -1 --format=%H -- "$PLAN")
PS=$(git show "$PC:$PLAN" | sha256sum | cut -d' ' -f1)
UID_=$(kubectl get namespace kube-system -o jsonpath='{.metadata.uid}')
API=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
KID="kube-system namespace UID $UID_; API $API"
[ "$UID_" = d7d8a462-c503-49ed-a1e0-899f372f9465 ] || { echo "wrong cluster"; exit 1; }
[[ $REPO =~ ^[0-9a-f]{40}$ ]] || { echo "no repo commit"; exit 1; }
[[ $PC =~ ^[0-9a-f]{40}$ ]] || { echo "plan has no commit"; exit 1; }
[[ $PS =~ ^[0-9a-f]{64}$ && $PS != e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 ]] || { echo "plan hash invalid"; exit 1; }
[ -z "$(git status --porcelain -- "$PLAN")" ] || { echo "plan is modified"; exit 1; }
[ -n "$API" ] || { echo "no API server URL"; exit 1; }
# The checks read the ledger, the rules file, the policy and the manifests
# from the working tree, so all must be the committed state being closed.
[ -z "$(git status --porcelain -- scripts kubernetes docs/data-plane docs/evidence/gate-ledger.md)" ] || { echo "tested paths are not clean"; exit 1; }

# emit <check> <title> <limitations>
emit() {
  local check=$1 title=$2 lim=$3 f body st res
  f="$OUT/$(echo "$check" | tr 'A-Z' 'a-z').txt"
  body=$(PYTHONIOENCODING=utf-8 python scripts/gate13-closure-checks.py "${check#G13-}" 2>&1 | tr -d '\r'); st=$?  # pipefail: python's status, not tr's
  # PASS needs a clean exit, at least one assertion, none failed, and the
  # script's own zero-failure summary line -- not just the absence of FAIL.
  if [ "$st" -eq 0 ] && grep -q ': ok$' <<<"$body" && ! grep -q ': FAIL$' <<<"$body" \
     && grep -q '^checks failed: 0$' <<<"$body"; then res=PASS; else res=FAIL; fi
  {
    echo "gate: 13"; echo "check: $check"
    echo "captured_utc: $(date -u +%FT%TZ)"
    echo "repo_commit: $REPO"; echo "plan_commit: $PC"; echo "plan_sha256: $PS"
    echo "target_identity: $KID"; echo "captured_by: agent"
    echo "command: python scripts/gate13-closure-checks.py ${check#G13-}"
    echo "exit_status: $st"; echo "proof_class: live"
    echo "result: $res"; echo "limitations: $lim"; echo; echo "$title"; echo
    echo "$body"
  } > "$f"
  echo "$check $res (exit $st)"
}

emit G13-C7 "End state configuration: pinned image, TLS, erasure coding, quota, lifecycle, audit target" \
  "Reads live configuration and server read-backs. Quota and lifecycle exist only on gate13-acceptance, the one bucket before Gate 18; the quota's refusal at 5 GiB is not exercised. That audit events arrive is G13-C12. Healing behaviour is G13-C5/C8."
emit G13-C8 "Heal completes: no drive offline or healing after the hard-stop" \
  "Reads MinIO's own healing and drive metrics after G13-C4/C5. The heal covers only the objects written during one short outage; a heal at volume is not exercised (Gate 24 owns the heal-time objective)."
emit G13-C9 "Capacity not below the safety threshold (Gate 24, rerun unchanged)" \
  "Reruns Gate 24's C1-C4 and C9 checks as they are committed. Write-stop is procedural until Gate 18's bucket quotas exist; the alerts have been boundary-tested, never fired for real."
emit G13-C10 "MINIO_KMS_SECRET_KEY incident closed (Gate 22) and not regressed" \
  "Checks Gate 22's ledger row and the live key wiring. Encryption of new writes was proven behaviourally by G22-C7 and is not re-proven here. The reference repository's exposure is out of this repository's reach."
emit G13-C11 "Scheduling rules enforced per Gate 23, not regressed" \
  "Static guard plus live spec and placement. Does not re-run Gate 23's maintenance-guard check (G23-C6) or its alert absent() test (G23-C8)."
