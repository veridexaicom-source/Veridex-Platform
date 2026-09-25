# G14-TR: Temporal database restore test (method)

**State (2026-09-25): PASS live** (17/17 clauses, run 06:44:25–06:49:21Z,
owner-run; evidence `g14-tr-20260925t064425z-94da26de.txt`, break-glass record
`docs/security/incidents/2026-09-25-breakglass-g14-tr.md`). Verifier Tier 0
(the same agent wrote the harness and prepared the run).

## Why

The acceptance spec (G14-E4) says the dedicated `temporal` CloudNativePG
Cluster (gate ledger O12) has its own Barman Cloud backup, and that "its
restore is not yet tested". CLAUDE.md §9 requires every stateful
component to have a recovery test that has actually been run. G14-TR is
that test. **It is not a numbered Gate 14 criterion.** Making it one would
be a spec change, and that is the owner's decision.

## Method

This is the G14-C2 method, applied to `temporal`. The marker is Temporal's
own data: no test table is added to Temporal's databases.

1. **Preconditions.**
   - Cluster `temporal` is Ready with 3 instances and
     `ContinuousArchiving` True.
   - Archived WAL is listed under `temporal/temporal/wals/` with the
     read-only restore key.
   - A completed base backup exists.
   - The `schema_version` of both databases (`temporal`,
     `temporal_visibility`) is recorded.
2. **Marker A.**
   - A one-shot `gate14-temporal-worker marker` Job runs in
     `veridex-messaging`, the same identity and CA as G14-C5.
   - Over verified TLS to the frontend, it starts workflow
     `g14-tr-<nonce>-A`.
   - No worker polls that task queue, so the workflow just stays stored,
     and it times out after 10 minutes.
   - Its rows must exist in `current_executions` and `executions` on the
     primary.
3. **Archive A.**
   - The primary's current WAL segment and its clock are read.
   - The segment is switched and must reach B2 within 300 s, as in C1.
4. **T, then marker B.**
   - T is the first whole second at least 3 s after that clock reading.
   - The harness waits until the primary's clock is past T.
   - It then starts marker B, checks B's rows, and archives B's segment
     the same way. B being archived is what makes a restore that ignores T
     detectable.
5. **Restore.**
   - A one-instance Cluster `temporal-restore-<nonce>` recovers to
     `targetTime` T. It reads B2 only through the restore key, and it
     archives nowhere.
   - It must be Ready within 30 min.
   - Then, on the restored instance:
     - it has been promoted;
     - A is present in both tables;
     - B is absent from both;
     - both databases are at the source's schema version;
     - it used only the restore key.
6. **Cleanup.** The restore Cluster, its PVs and Longhorn volumes, the
   ObjectStore and the key Secret are deleted, each matched to this run
   first. This is C2's cleanup code.

## Running it

It needs the owner's authorization for the `test-write` and `create`
classes, plus the break-glass kubeconfig. The restore key is taken from
the environment only, as in C1/C2.

```
gate14-data-harness -kubeconfig <break-glass> -checks tr \
  -temporal-image ghcr.io/caribrefresh-source/gate14-temporal-worker@sha256:<digest built from this change> \
  -out docs/evidence/gates/gate-14 -repo-commit <commit> -allow-test-write -allow-create
```

## What it does not prove

- **The Temporal Server was not run on the restored Cluster.** The test
  shows the data came back; it does not show the server resumes on it.
- **The markers are read over the restored pod's local socket as
  `postgres`**, not over TLS as the `temporal` user. The markers were
  written over verified TLS.
- **`main` and `temporal` were not restored to the same time.** O12
  requires that in a disaster. It needs the DR runbook, which is not
  written yet.
- **There was no restore to a rebuilt cluster** (Gates 16 and 29).
