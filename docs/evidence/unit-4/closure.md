# Unit 4 (Root app-of-apps alignment): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Owning gate:** 10 (Argo CD handover), PASS 2026-09-15: `docs/evidence/gates/gate-10/closure.md`.

| Requirement | Result | Evidence |
|---|---|---|
| Root app sourced from `main` | **Met** | Gate 10 EG53. Live 2026-10-08: all 28 applications sync from revision `f23c51c`, which is `origin/main`. |
| Synced and Healthy | **Met** | Gate 10 EG54. Live: 28 of 28 Synced/Healthy, `root` included. |
| One owner per resource | **Met** | Gate 10 EG55; unit 1 baseline (28 declared = 28 live, no difference). |
| Drift reverted by the owner | **Met** | Gate 10 EG56 (self-heal reverted a hand patch on the first poll). |
| Second sync without diff | **Met** | Live: every application is Synced at the same revision. |

Maturity: Specified, Coded, Declared, Reconciled, Running, Verified.

## Residual risks

1. Gate 10 passed on an operator override of its stop condition (writable repo key). That is the unit 3 blocker, not a unit 4 failure; see the summary file.
2. The plan wording names a different set of root application names from the source platform. Live names are the Veridex ones. The plan text was not edited.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: Met.
- Failure path: gate 10 EG56 (a hand patch was reverted by self-heal); gate 10 EG52 (denied sync and delete).
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file. Nothing in the cluster changes.
