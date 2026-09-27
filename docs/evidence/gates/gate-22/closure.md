GATE 22 — KMS key incident and rotation

Verdict: PASS
Closed (UTC): 2026-09-27T14:06:18Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: cb7003d7f43cbd179192f583d9e892bf96fc507c for the S3 checks (EG132, EG136, EG137); 062e205 for the other eight. Between the two, only run-gate22.ps1, the capture script and its test changed (hardening and a wording fix, Sec.7.2); the Go harness that produced the S3 evidence is unchanged since a02f0df. Branch feat/gate-22-close, from main @ caf5ab1.
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443, scripts/start-netcup-kube-tunnel.ps1); repository github.com/veridexaicom-source/Veridex-Platform
High-risk: yes — CLAUDE.md Sec.12: auth/secrets (an encryption key and MinIO root credentials) and MinIO persistence (every new object depends on the key).
Verifier independence: Tier 2 — adversarial reviewers on different models from the implementer (Claude Opus 5.5): Claude Sonnet 5 (two separate contexts: iterations 1-3, then 4-6) and Claude Haiku 4.5 (iteration 3, in parallel), each starting clean with the diff and the gate text, read-only, no cluster access. Not Tier 3: same machine and harness.

1. OBJECTIVE

   Plan states no End state; objective quoted from gate introduction:

   "The earlier discovery of a plaintext MINIO_KMS_SECRET_KEY is carried
   forward as an open incident, not a closed one. This gate must complete
   before MinIO is approved for production, and before Gate 13 or Gate 24
   can pass."

2. SCOPE

   In scope:
     - All eleven steps, for this platform (Veridex-Platform, netcup).
     - The replacement key veridex-object-key-1, SOPS-encrypted, delivered by
       Argo CD, with MINIO_KMS_AUTO_ENCRYPTION=on.
     - A live, per-version inventory of every object on the server, which
       replaces the incident record's earlier inference from configuration.

   Out of scope:
     - The k3s-ha reference cluster, where the key was disclosed and is still  <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
       live. This repository cannot change it; handed to its owner
       (incident record Sec.5).
     - MinIO scheduling and capacity → Gates 23 and 24.
     - MinIO production approval and Gate 13's own acceptance → Gate 13.
     - Re-encrypting the 181 pre-activation test objects: throwaway Gate 13
       data, not re-encrypted.
     - A restore that exercises the offline recovery recipient of the key →
       Gate 29 (recovery drills).

3. PROCESSES ACTIVATED

     - Server-side encryption of every new object under veridex-object-key-1
       — owner: Argo CD — detection if it silently stops: rerun G22-C7
       (tools/gate13-minio-acceptance/run-gate22.ps1), which fails on a
       missing or non-replacement key id.
     - Reconciliation of the SOPS-encrypted key into Secret minio-kms-key —
       owner: Argo CD — detection: Application minio leaves Synced/Healthy
       (Gate 11 Argo reconciliation alerting).

4. DELIVERABLES

     D122. kubernetes/platform/object-storage/minio-kms-key.enc.yaml — the replacement key, SOPS-encrypted to both age recipients @ 6615cb3
     D123. kubernetes/platform/object-storage/ksops-generator.yaml — decrypts it at manifest generation @ 6615cb3
     D124. kubernetes/platform/object-storage/04-statefulset.yaml — MINIO_KMS_SECRET_KEY from the Secret, MINIO_KMS_AUTO_ENCRYPTION=on @ e3ad1d7
     D125. docs/security/incident-2026-09-21-minio-kms-key.md — the incident record @ 7a13715
     D126. docs/security/secret-register.yml — the key's register entry and loss consequence @ 3d2485b
     D127. tools/gate13-minio-acceptance/ (Go) — checks G22-C2, G22-C6, G22-C7 and their unit tests @ a02f0df
     D128. tools/gate13-minio-acceptance/run-gate22.ps1 — operator run of the S3 checks @ e3ab518
     D129. tools/gate13-minio-acceptance/capture-gate22-readonly.sh — read-only capture of the other eight checks @ 062e205
     D130. tools/gate13-minio-acceptance/test_capture_verdicts.py — 34 cases run through the capture script's real emit() @ d036f0d

5. TECHNICAL DETAIL

   Decision rationale:
     - SOPS + age as the mechanism: ledger ordering decision O5.
     - Auto-encryption on: without it the key is unused and step 7 cannot be
       shown; cost is that every object depends on one key (build-status.md
       Sec.7).
     - No history purge: the value was never committed here (EG139).
     - The inventory (EG132) treats SSE-S3 (AES256), aws:kms without a key
       id, and unreadable versions as NOT proven safe: with a KMS configured,
       MinIO seals SSE-S3 under its default key without naming it.

6. EXIT GATE

     EG131. Treat the disclosed key as compromised.
            Method: scan every Deployment, StatefulSet, DaemonSet, CronJob, Job and Pod for MINIO_KMS_SECRET_KEY; none may be a literal.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c1.txt
            Result: PASS — 214 workload objects; the only consumer (minio, 4 pods) reads Secret minio-kms-key.
     EG132. Identify encrypted data dependent on it.
            Method: G22-C2 — list and stat every object version in every bucket.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c2.txt
            Result: PASS — 1 bucket, 183 versions: 181 plaintext, 2 under veridex-object-key-1, 0 other.
     EG133. Protect the old key for read recovery.
            Method: depends on EG132; nothing to recover when no object depends on it.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c3.txt
            Result: PASS — not applicable here: 0 dependent objects.
     EG134. Introduce the approved encrypted-secret mechanism.
            Method: Argo CD resource status for Secret minio-kms-key; SOPS metadata of the committed file.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c4.txt
            Result: PASS — Synced/Healthy; kmsSecretKey is ENC[AES256_GCM] to two age recipients.
     EG135. Generate and activate a replacement key.
            Method: StatefulSet env and pod revisions.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c5.txt
            Result: PASS — secretKeyRef minio-kms-key/kmsSecretKey, auto-encryption on, 4/4 ready on revision minio-7d56f86b9c, four nodes.
     EG136. Verify old objects remain readable.
            Method: G22-C6 — read every pre-activation version in full; MD5 against ETag for single-part.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c6.txt
            Result: PASS — 181 versions, 99,090,432 bytes; 180 MD5-matched, 1 multipart length-checked. No old-key object exists (EG132).
     EG137. Verify new objects use the replacement key.
            Method: G22-C7 — write with no encryption requested; read SSE headers; read back.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c7.txt
            Result: PASS — aws:kms, key id arn:aws:kms:veridex-object-key-1 (exact match), sha256 identical.
     EG138. Remove plaintext from the current tree.
            Method: git grep for any literal <name>:<base64> KMS key assignment.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c8.txt
            Result: PASS — 0.
     EG139. Decide whether and how to purge Git history.
            Method: git log -G over all refs for a literal key assignment; decision in the incident record.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c9.txt
            Result: PASS — 0 commits across 340 refs, 923 commits; decided: no purge.
     EG140. Rotate adjacent credentials.
            Method: git log -G over all refs for literal root credentials; SOPS state of the credentials file; Secret source of the env.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c10.txt
            Result: PASS — 0 literal assignments; both values ENC[...]; env from Secret minio-root-credentials.
     EG141. Record a security incident.
            Method: git ls-files and history of the record.
            Evidence: docs/evidence/gates/gate-22/runtime/g22-c11.txt
            Result: PASS — committed.

   Stop condition (verbatim): "MinIO approved for production, or Gate 13/24 marked PASS, while any step above is incomplete."
   Triggered: no — the ledger on origin/main holds no Gate 13 or Gate 24 row, no record approves MinIO for production, and all eleven steps are complete.

7. ROLLBACK

   7.1 Reversal procedure
       - Closing this gate changes no cluster state; reverting the closure is
         a reopen-log row plus reverting this record's commit.
       - D127-D130 (harness, scripts, test): revert their commits. Nothing
         depends on them at runtime.
       - D122-D124 (the key): do NOT simply remove. Every object written since
         2026-09-21 is sealed under it, so deleting the key or turning off
         KMS makes those objects unreadable. Reversal means running a second
         key alongside it, rewriting every object, then retiring it.
         Preserved state: the key in Git (D122), recoverable with either age
         recipient; the objects on the four MinIO drives.
       - The one test object EG137 wrote (gate13/20260927T120513Z-9f9acf7f/)
         sits in the gate13-acceptance bucket and can be deleted freely.

   7.2 Adversarial hardening loop — 6 iterations of the 11 allowed, Tier 2.
       Ended because iteration 6 found nothing new. Every fix has an attack
       that the old code fails and the fixed code passes.

       Before review (implementer, each proved by a mutation the tests catch):
         - Key-id match was a substring test: veridex-object-key-10 passed
           as the replacement. Fixed 0487a5b.
         - Evidence header said gate: 13 for Gate 22 checks, and
           exit_status was 0 even on FAIL. Fixed 5333d94; the first writer
           test missed the header mutation, fixed in 068f88f.

       Iteration 1 (Sonnet 5, 0487a5b..7a13715) — 6 findings:
         1. High: a listed "null" version id was sent as "", so the stat
            read the current version. A null version under the disclosed key
            beneath a newer good version PASSed. Fixed 2cbe06c. Attack: a
            fake-S3 test of exactly that shape; old code PASSes, fix FAILs.
            Confirmed live: EG132 read all 183 "null" versions without error.
         2. Medium: check-order comments false. Fixed 2cbe06c and a02f0df.
         3. Low: unreadable versions reported as key problems. Fixed 2cbe06c.
         4. Low: ETag-as-MD5 assumes no compression. Stated 2cbe06c; fails
            closed; no MINIO_COMPRESS* set live.
         5. Low: docs did not mention the inventory. This record does.
         6. Low: the null-version test encoded the bug. Replaced 2cbe06c.
       Iteration 2 (Sonnet 5, 2cbe06c): 1, 3, 4, 6 verified fixed; 2 half
         fixed (finished a02f0df).
       Found during capture: the first read-only capture recorded four met
         conditions as FAIL ("a && b" verdicts shared one stdin). Fixed
         5f42d14.
       Iteration 3 (Haiku 4.5 and Sonnet 5 in parallel; a02f0df, 2702cff,
       cb7003d, 5f42d14):
         Haiku, 8 findings, fixed c0b52b0: neither script validated the
           commit, plan hash or API URL written into evidence headers; a
           failed git call would stamp an empty commit or the empty-input
           hash. Both now refuse invalid values; all six bad inputs refused.
         Sonnet, 4 findings, fixed c0a5a1d:
         1. High: C3 passed on any "0 other" line even with C2 itself FAIL.
         2. High: no pipefail, so a Forbidden kubectl piped into python
            recorded exit 0, and C1 accepted "scanned 0".
         3. Medium: C4 did not check the StatefulSet or app health.
         4. Low: the CA read was not checked.
         Found while attacking: "! grep" passes when grep errors. Replaced
           by none(), which passes only on grep's no-match exit.
       Iteration 4 (Sonnet 5, new context; c0b52b0, c0a5a1d) — no false
       PASS; 5 findings, fixed e3ab518:
         1. High: C8 would FAIL spuriously once the old key's name left the
            tree (git grep -l exits 1 under errexit).
         2-3. Medium: the test sliced evidence at a fixed line, and covered
            only 3 of 8 checks.
         4. Low: the UID read's exit code was not checked.
         5. Low: verdict anchors relied on this grep build ignoring CRLF.
       Iteration 5 (Sonnet 5; e3ab518) — 2 findings, fixed d036f0d:
         1. High: the CR-strip guard was a text match, and the test cleaned
            input in Python, so an inert comment copy of the strip passed
            29/29 with the real strip undone. The test now runs every case
            through the script's real emit(), with raw bytes, and reads the
            verdict from the evidence file emit() writes.
         2. Medium: saved evidence kept raw CRLF; now stripped at capture.
         Mutation check, all caught: the reviewer's inert strip, strip
           deleted, errexit/pipefail removed, "! grep" restored, C3's result
           check dropped, exit status ignored.
       Iteration 6 (Sonnet 5; d036f0d): nothing new. Attacked: the emit()
         extraction, st through the tr stage (exit 0/5, failing pipe head,
         failing tr), a vacuous pass when emit() writes no file, and the
         iteration-5 counterexample again (caught).

       After iteration 6: 062e205 rewords three limitation strings and drops
         commit subjects from G22-C11's output, to pass the required
         lint-provider-drift check. No verdict or logic change; 34/34 and all
         eight checks re-captured PASS. Not re-reviewed at Tier 2, as a
         wording-only change.

       Open: test_capture_verdicts.py has no subprocess timeout, so a
       fixture that blocked on stdin would hang the test. It cannot produce
       a false PASS; none of the 34 cases blocks.

   7.3 IIR attestation
       - Immutable: every change committed on feat/gate-22-close
         (0487a5b..062e205, 15 commits); minio-go pinned v7.0.90 in go.sum;
         the key committed SOPS-encrypted.
       - Idempotent: all checks except EG137 are read-only and can be rerun
         freely. EG137 writes one new object under a fresh prefix per run and
         never overwrites. Both scripts refuse the wrong cluster, a dirty
         tree, a modified plan and invalid header values.
       - Repeatable: run-gate22.ps1 then capture-gate22-readonly.sh reproduce
         all eleven evidence files; the only manual step is starting the API
         tunnel. The read-only capture was re-run five times during
         hardening with the same verdicts. test_capture_verdicts.py and the
         Go unit tests (go test) re-check the logic without the cluster.

8. KNOWN LIMITATIONS

   - EG138/EG139 search by pattern, not for the exact disclosed value:
     reading that value from the k3s-ha repository was blocked in this  <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
     session. The 2026-09-21 exact-value search (DOCUMENTED, incident record
     Sec.3) found none.
   - MinIO reports a key NAME, not a fingerprint: EG137 cannot show the key
     bytes equal D122's plaintext.
   - The S3 checks ran through a port-forward: cluster DNS, NetworkPolicy
     and Service load-balancing were not exercised.
   - The offline recovery recipient has never been used in a restore. Losing
     the key loses every object written since 2026-09-21.
   - EG140 shows the root credentials were never committed in plaintext
     here; it cannot show they were never exposed elsewhere.
   - The k3s-ha exposure remains open and is outside this gate.  <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
