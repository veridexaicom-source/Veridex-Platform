#!/usr/bin/env bash
# Captures Gate 24's live closure evidence, one file per check (G24-C1..C9).
# Read-only: the default (read-only) kubeconfig, the vm-readonly metrics
# route, and local git. The checks themselves are
# scripts/gate24-capacity-checks.py; this wrapper adds the evidence header
# the gate skill requires (§5) and reads each verdict from the saved output.
#
# Run from the repository root, in Git Bash on the operator workstation,
# at the commit being closed, with the API tunnel up.
set -uo pipefail
OUT=docs/evidence/gates/gate-24/runtime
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
# The checks read the policy and the rules file from the working tree, so
# both must be the committed state being closed.
[ -z "$(git status --porcelain -- scripts kubernetes docs/data-plane)" ] || { echo "tested paths are not clean"; exit 1; }

# emit <check> <title> <limitations>
emit() {
  local check=$1 title=$2 lim=$3 f body st res
  f="$OUT/$(echo "$check" | tr 'A-Z' 'a-z').txt"
  body=$(python scripts/gate24-capacity-checks.py "${check#G24-}" 2>&1 | tr -d '\r'); st=$?  # pipefail: python's status, not tr's
  # PASS needs a clean exit, at least one assertion, none failed, and the
  # script's own zero-failure summary line -- not just the absence of FAIL.
  if [ "$st" -eq 0 ] && grep -q ': ok$' <<<"$body" && ! grep -q ': FAIL$' <<<"$body" \
     && grep -q '^checks failed: 0$' <<<"$body"; then res=PASS; else res=FAIL; fi
  {
    echo "gate: 24"; echo "check: $check"
    echo "captured_utc: $(date -u +%FT%TZ)"
    echo "repo_commit: $REPO"; echo "plan_commit: $PC"; echo "plan_sha256: $PS"
    echo "target_identity: $KID"; echo "captured_by: agent"
    echo "command: python scripts/gate24-capacity-checks.py ${check#G24-}"
    echo "exit_status: $st"; echo "proof_class: live"
    echo "result: $res"; echo "limitations: $lim"; echo; echo "$title"; echo
    echo "$body"
  } > "$f"
  echo "$check $res (exit $st)"
}

NOFIRE="No alert has ever gone firing in production. The boundary test evaluates the deployed expression, unchanged, over the live series with the metric's value pinned to either side of the threshold; it proves the rule's operator, threshold and joins, not that the real metric moves in a real fault."

emit G24-C1 "Warning threshold" "$NOFIRE"
emit G24-C2 "Critical threshold" "$NOFIRE"
emit G24-C3 "Write-stop / escalation threshold" "$NOFIRE Write-stop is procedural: nothing rejects writes automatically until bucket hard quotas exist (Gate 18)."
emit G24-C4 "Minimum free capacity during one-node loss" "The per-drive figure is arithmetic from EC:2 layout (write quorum observed live); no per-drive usage metric is exported, and a one-node-loss heal at volume is not exercised here (G13-C4 proved writes survive one instance loss)."
emit G24-C5 "Maximum supported object count" "$NOFIRE The inode ceiling uses the policy's ASSUMED ~3 inodes/object, not measured at scale."
emit G24-C6 "Healing-time objective" "The 30-minute objective is a target, not a measurement; the only measured heal was 12 s over ~90 objects (G13-C5). The flipped test proves the metric path, not that a real heal triggers it."
emit G24-C7 "Expansion procedure" "The procedure is defined, not exercised: a second pool needs new hardware this fleet does not have."
emit G24-C8 "What happens when differently sized disks are used" "Reads live sizes and PV capacities; the smallest-drive sizing rule is MinIO behaviour cited in the policy, not tested by building an unequal set."
emit G24-C9 "Monitoring for offline drives, healing backlog and write quorum" "$NOFIRE No drive was taken offline for this capture; Gate 13 (G13-C4/C5) exercised a real instance loss and heal."
