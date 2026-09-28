#!/usr/bin/env bash
# Captures Gate 14's read-only closure evidence: E1, E2, B1, B2, B6, B7, B8,
# B9, S1, S4 (default read-only kubeconfig where possible) and E1/B6/B7/B9's
# elevated pieces (Secret listing, pod exec, a server-side dry-run that
# writes nothing) via the break-glass kubeconfig, since the default identity
# cannot do those. B10 uses scripts/check-o10-argocd-config.py separately
# (it reads captured JSON, no live cluster contact of its own).
#
# Run from the repository root, in Git Bash on the operator workstation, at
# the commit being closed, with the API tunnel up.
set -uo pipefail
KUBECONFIG=${KUBECONFIG:-}
OUT=docs/evidence/gates/gate-14/runtime
PLAN="docs/Engineering Documents/Initial Stages Plan.txt"
BG="$HOME/.kube/veridex-netcup-breakglass.yaml"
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
[ -z "$(git status --porcelain -- scripts kubernetes docs/security)" ] || { echo "tested paths are not clean"; exit 1; }

# emit <check> <title> <limitations> [KUBECONFIG=path]
emit() {
  local check=$1 title=$2 lim=$3 kc=${4:-} f body st res
  f="$OUT/$(echo "$check" | tr 'A-Z' 'a-z').txt"
  body=$(KUBECONFIG="${kc:-$KUBECONFIG}" PYTHONIOENCODING=utf-8 python scripts/gate14-closure-checks.py "${check#G14-}" 2>&1 | tr -d '\r'); st=$?
  if [ "$st" -eq 0 ] && grep -q ': ok$' <<<"$body" && ! grep -q ': FAIL$' <<<"$body" \
     && grep -q '^checks failed: 0$' <<<"$body"; then res=PASS; else res=FAIL; fi
  {
    echo "gate: 14"; echo "check: $check"
    echo "captured_utc: $(date -u +%FT%TZ)"
    echo "repo_commit: $REPO"; echo "plan_commit: $PC"; echo "plan_sha256: $PS"
    echo "target_identity: $KID"
    echo "captured_by: agent"
    echo "command: python scripts/gate14-closure-checks.py ${check#G14-}$([ -n "$kc" ] && echo " (via break-glass kubeconfig: Secret listing / pod exec / server-side dry-run need create/list permission the default read-only identity does not have)")"
    echo "exit_status: $st"; echo "proof_class: live"
    echo "result: $res"; echo "limitations: $lim"; echo; echo "$title"; echo
    echo "$body"
  } > "$f"
  echo "$check $res (exit $st)"
}

emit G14-E1 "Dependency order" \
  "Uses object creationTimestamp, which is durable and cannot be edited by a later sync; it does not use Argo CD operation history, which only remembers the most recent sync and could be overwritten by an unrelated later resync."

emit G14-E2 "Anti-affinity and placement" \
  "Confirms current placement and the required-affinity rules live; does not prove placement was required (not accidental) at every past reschedule, only that the rule is required now."

emit G14-B1 "No namespaced NetworkPolicy/CiliumNetworkPolicy in the four namespaces" \
  "Reads exactly the four O10 namespaces; longhorn-system's own chart policies are the plan's recorded, separate exception and are not read here."

emit G14-B2 "No live CiliumClusterwideNetworkPolicy could match a pod in the four namespaces" \
  "Applies the same endpointSelector/nodeSelector distinction as lint-wave6-network-deferral.py; does not independently re-derive Cilium's own selector-matching semantics beyond that rule."

emit G14-B6 "Every Git-sourced Secret carries veridex.io/credential-class=test-only-O10" \
  "Distinguishes controller-owned (CNPG ownerReferences, cert-manager labels/annotations) from Git-sourced by structure, not by asking Argo CD directly; a controller that owns a Secret without any of these markers would be misclassified as Git-sourced." \
  "$BG"

emit G14-B7 "Test data only: no database/stream outside the declared scope" \
  "The PostgreSQL check execs into main-1 as the postgres superuser via kubectl exec (needs the break-glass identity); it lists database names only, not their contents. The NATS check reads the monitoring API (jsz) over TLS verified against the real cluster CA and hostname, dialled through a local port-forward -- the same dial-override principle used elsewhere in this repository." \
  "$BG"

emit G14-B8 "Served-API inventory" \
  "Confirms the inventory file parses and the two live, cluster-scoped facts (no CiliumNodeConfig, enable-policy=default); it does not re-derive the full per-API classification table, which is scripts/lint-network-policy-api-inventory.py's job and is CI-checked, not re-proven live here."

emit G14-B9 "Admission guard is live and unchanged" \
  "The dry-run NetworkPolicy create needs create permission the default identity lacks, so it runs via break-glass; it writes nothing (--dry-run=server). The spec comparison excludes exactly the server-defaulted fields the plan names as not drift." \
  "$BG"

emit G14-S1 "Stop condition: two-instance database accepted as fully HA without risk record" \
  "Reads spec.instances live; does not exercise an actual two-instance scenario."

emit G14-S4 "Stop condition: quorum members co-located" \
  "Reads current placement and affinity type live; does not exercise a rescheduling event."
