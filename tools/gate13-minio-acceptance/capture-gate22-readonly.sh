#!/usr/bin/env bash
# Read-only: default (read-only) kubeconfig and local git only. Writes
# evidence for G22-C1, C3, C4, C5, C8, C9, C10, C11. C3 reads g22-c2.txt, so
# run-gate22.ps1 runs first.
# Captures Gate 22's read-only checks as evidence files. Run from the worktree root.
set -uo pipefail
OUT=docs/evidence/gates/gate-22/runtime
PLAN="docs/Engineering Documents/Initial Stages Plan.txt"
REPO=$(git rev-parse HEAD)
PC=$(git log -1 --format=%H -- "$PLAN")
PS=$(git show "$PC:$PLAN" | sha256sum | cut -d' ' -f1)
UID_=$(kubectl get namespace kube-system -o jsonpath='{.metadata.uid}')
API=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
KID="kube-system namespace UID $UID_; API $API"
RID="repository $(git remote get-url origin) @ $REPO"
[ "$UID_" = d7d8a462-c503-49ed-a1e0-899f372f9465 ] || { echo "wrong cluster"; exit 1; }
# Every header value is checked before any evidence is written. A failed git
# call leaves an empty commit, and hashing a failed `git show` gives the
# empty-input sha256 e3b0c442..., which looks valid and would be stamped on
# every file.
[[ $REPO =~ ^[0-9a-f]{40}$ ]] || { echo "no repo commit"; exit 1; }
[[ $PC =~ ^[0-9a-f]{40}$ ]] || { echo "plan has no commit"; exit 1; }
[[ $PS =~ ^[0-9a-f]{64}$ && $PS != e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 ]] || { echo "plan hash invalid"; exit 1; }
[ -z "$(git status --porcelain -- "$PLAN")" ] || { echo "plan is modified"; exit 1; }
[ -n "$API" ] || { echo "no API server URL"; exit 1; }
# G22-C3 reads G22-C2's evidence, which run-gate22.ps1 writes.
grep -q '^result: PASS$' "$OUT/g22-c2.txt" 2>/dev/null || { echo "run run-gate22.ps1 first: $OUT/g22-c2.txt missing or not PASS"; exit 1; }

# emit <check> <identity> <limitations> <title> <verdict-cmd> <command...>
emit() {
  local check=$1 ident=$2 lim=$3 title=$4 verdict=$5; shift 5
  local f="$OUT/$(echo "$check" | tr 'A-Z' 'a-z').txt" body st res
  # errexit + pipefail: a failing command anywhere in the captured line, not
  # only the last, sets st. Without them "kubectl ... | python" recorded exit
  # 0 when kubectl was Forbidden.
  # CRs from Windows-native tools are stripped once, here, so the verdict and
  # the saved evidence file read identical text and "$" anchors do not depend
  # on the grep build. pipefail (set above) keeps the command's status.
  body=$(bash -eo pipefail -c "$*" 2>&1 | tr -d '\r'); st=$?
  # Each grep in a verdict reads the saved output file. Feeding the body on
  # stdin let the first grep of an "a && b" verdict consume it, so b saw
  # nothing and a met condition was recorded as FAIL.
  local tmp; tmp=$(mktemp); printf '%s\n' "$body" > "$tmp"
  # none: "pattern absent". Passes only on grep's no-match exit (1); a grep
  # error (2, e.g. a malformed pattern) fails, where "! grep" would pass.
  if [ $st -eq 0 ] && B="$tmp" bash -c "grep() { command grep \"\$@\" \"\$B\"; }; none() { command grep \"\$@\" \"\$B\"; [ \$? -eq 1 ]; }; $verdict"; then res=PASS; else res=FAIL; fi
  rm -f "$tmp"
  {
    echo "gate: 22"; echo "check: $check"
    echo "captured_utc: $(date -u +%FT%TZ)"
    echo "repo_commit: $REPO"; echo "plan_commit: $PC"; echo "plan_sha256: $PS"
    echo "target_identity: $ident"; echo "captured_by: agent"
    echo "command: $*"; echo "exit_status: $st"; echo "proof_class: live"
    echo "result: $res"; echo "limitations: $lim"; echo; echo "$title"; echo
    echo "$body"
  } > "$f"
  echo "$check $res (exit $st)"
}

RE='MINIO_KMS_SECRET_KEY"?[[:space:]]*[:=][[:space:]]*"?[A-Za-z0-9_.-]+:[A-Za-z0-9+/]{40,}'
RE_ROOT='MINIO_ROOT_(USER|PASSWORD)"?[[:space:]]*[:=][[:space:]]*"[^"<$]{8,}"'

emit G22-C1 "$KID" "Scans workload specs, not processes or node filesystems; the disclosed value itself was not searched for (see G22-C8)." \
 "No live workload carries a literal MinIO KMS key; the only KMS consumer reads it from a Secret" \
 'grep -qE "^scanned [1-9][0-9]* workload objects$" && grep -q "^StatefulSet/veridex-object/minio minio MINIO_KMS_SECRET_KEY secretKeyRef=minio-kms-key$" && none -q LITERAL && none -qiE "error from server|forbidden"' \
 "kubectl get deploy,sts,ds,cronjob,job,pod -A -o json | python -c 'import json,sys
d=json.load(sys.stdin)
def w(s,r):
  for c in s.get(\"containers\",[])+s.get(\"initContainers\",[]):
    for e in c.get(\"env\") or []:
      if e[\"name\"]==\"MINIO_KMS_SECRET_KEY\": print(r,c[\"name\"],e[\"name\"],\"LITERAL\" if \"value\" in e else \"secretKeyRef=\"+e[\"valueFrom\"][\"secretKeyRef\"][\"name\"])
for i in d[\"items\"]:
  k=i[\"kind\"];s=i[\"spec\"];r=k+\"/\"+i[\"metadata\"][\"namespace\"]+\"/\"+i[\"metadata\"][\"name\"]
  w(s if k==\"Pod\" else s[\"jobTemplate\"][\"spec\"][\"template\"][\"spec\"] if k==\"CronJob\" else s[\"template\"][\"spec\"],r)
print(\"scanned\",len(d[\"items\"]),\"workload objects\")'"

emit G22-C3 "$KID" "Protection of the old key is not exercised: G22-C2 found no object depending on it, so there is nothing for it to recover. For the reference cluster where the key was disclosed, the step is open and out of this repository's reach." \
 "Protect the old key for read recovery: not applicable here, because no object depends on it" \
 'grep -q "^result: PASS$" && grep -q "^object versions inventoried: [0-9]" && none -qE ", [1-9][0-9]* other$"' \
 "grep -E 'object versions inventoried|plaintext,|result:|captured_utc' $OUT/g22-c2.txt"

emit G22-C4 "$KID; $RID" "Shows the key is SOPS-encrypted in Git and delivered by Argo CD; does not decrypt it, so the ciphertext is not proven to decrypt to the deployed value (G22-C7 shows the deployed key is the one named veridex-object-key-1)." \
 "The replacement key is held by the approved encrypted-secret mechanism (SOPS + age, O5) and reconciled by Argo CD" \
 'grep -q "^Synced Healthy " && grep -q "^Secret/minio-kms-key Synced$" && grep -q "^StatefulSet/minio Synced$" && grep -q "kmsSecretKey: ENC\[" ' \
 "kubectl -n argocd get application minio -o jsonpath='{.status.sync.status} {.status.health.status} {.status.sync.revision}{\"\\n\"}{range .status.resources[*]}{.kind}/{.name} {.status}{\"\\n\"}{end}' | grep -E 'Synced|Secret/minio-kms-key|StatefulSet/minio'; grep -nE 'kmsSecretKey|recipient|encrypted_regex|version:' kubernetes/platform/object-storage/minio-kms-key.enc.yaml | sed -E 's/(ENC\\[AES256_GCM,data:)[^,]*/\\1<ciphertext>/'"

emit G22-C5 "$KID" "Proves configuration is live on every pod; that it is applied to writes is G22-C7's behavioural proof." \
 "The replacement key is generated, deployed and active on all four MinIO pods" \
 'grep -q "MINIO_KMS_SECRET_KEY secretKeyRef=minio-kms-key/kmsSecretKey" && grep -q "MINIO_KMS_AUTO_ENCRYPTION=on" && grep -q "^replicas=4 ready=4 updated=4"' \
 "kubectl -n veridex-object get sts minio -o jsonpath='{range .spec.template.spec.containers[0].env[?(@.name==\"MINIO_KMS_SECRET_KEY\")]}{.name} secretKeyRef={.valueFrom.secretKeyRef.name}/{.valueFrom.secretKeyRef.key}{\"\\n\"}{end}{range .spec.template.spec.containers[0].env[?(@.name==\"MINIO_KMS_AUTO_ENCRYPTION\")]}{.name}={.value}{\"\\n\"}{end}replicas={.status.replicas} ready={.status.readyReplicas} updated={.status.updatedReplicas} current={.status.currentRevision} update={.status.updateRevision}{\"\\n\"}'; kubectl -n veridex-object get pods -l app.kubernetes.io/name=minio -o custom-columns=POD:.metadata.name,READY:.status.containerStatuses[0].ready,NODE:.spec.nodeName,REV:.metadata.labels.controller-revision-hash --no-headers"

emit G22-C8 "$RID" "Pattern search for any literal <name>:<base64> KMS key assignment and for the old key's name; the exact disclosed value was not searched for, because reading it was blocked in this session." \
 "No plaintext KMS key in the current tree" \
 'grep -q "^literal key assignments in tree: 0$"' \
 "echo \"literal key assignments in tree: \$(git grep -nE '$RE' | wc -l)\"; echo \"files naming minio-default-key:\"; git grep -l 'minio-default-key' || [ \$? -eq 1 ]"

emit G22-C9 "$RID" "Same pattern-search limit as G22-C8. The decision covers this repository only; purging the history of the repository where the key was disclosed is that repository owner's decision." \
 "Decide whether and how to purge Git history: decided no purge, because no key was ever committed here" \
 'grep -q "^commits touching a literal key assignment, all refs: 0$" && grep -q "Decided: no purge"' \
 "echo \"refs: \$(git for-each-ref | wc -l), commits: \$(git rev-list --all | wc -l)\"; echo \"commits touching a literal key assignment, all refs: \$(git log --all --format=%h -G'$RE' | wc -l)\"; grep -n '^| 9 |' docs/security/incident-2026-09-21-minio-kms-key.md"

emit G22-C10 "$KID; $RID" "Shows the MinIO root credentials are held only as a SOPS-encrypted Secret and never as a literal in Git; it cannot show they were never disclosed elsewhere." \
 "Adjacent credentials: MinIO's root credentials are separate, SOPS-held and never committed in plaintext" \
 'grep -q "^literal root credential assignments, all refs: 0$" && grep -q "rootPassword: ENC\["' \
 "echo \"literal root credential assignments, all refs: \$(git log --all --format=%h -G'$RE_ROOT' | wc -l)\"; grep -nE 'rootUser|rootPassword' kubernetes/platform/object-storage/minio-root-credentials.enc.yaml | sed -E 's/(ENC\\[AES256_GCM,data:)[^,]*/\\1<ciphertext>/'; kubectl -n veridex-object get sts minio -o jsonpath='{range .spec.template.spec.containers[0].env[?(@.valueFrom.secretKeyRef.name==\"minio-root-credentials\")]}{.name} from Secret minio-root-credentials{\"\\n\"}{end}'"

emit G22-C11 "$RID" "Shows the record exists and is committed; does not assess the exposure it hands off to the repository where the key was disclosed." \
 "A security incident is recorded" \
 'grep -q "^docs/security/incident-2026-09-21-minio-kms-key.md$"' \
 "git ls-files docs/security/incident-2026-09-21-minio-kms-key.md; git log --format='%h %ad' --date=short -- docs/security/incident-2026-09-21-minio-kms-key.md; sed -n '1,4p' docs/security/incident-2026-09-21-minio-kms-key.md"
