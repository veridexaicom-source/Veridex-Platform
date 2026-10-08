# Units 8 and 9 (Cilium Envoy and Hubble Peer; Hubble Relay repair): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Evidence:** the units' own capture, `docs/evidence/unit-8-9/20261008T184058Z/`, run with `scripts/capture-units-8-9-hubble.py --context veridex-netcup` (read-only; identity checked first; `verdict.json` PASS). Gate 11 covers these units only partly, so this capture is the unit evidence.

| Check | Result |
|---|---|
| U8-1 cilium agent on every node | **PASS** |
| U8-2 cilium-envoy on every node | **PASS** |
| U8-3 hubble-peer ready endpoint on every node | **PASS** |
| U8-4 flow visibility through hubble-relay (newest `policy-test-hubble` Job passed, recent, FORWARDED and DROPPED flows) | **PASS** |
| U9-1 hubble-relay replicas ready | **PASS** |
| U9-2 hubble-relay Service has a ready endpoint | **PASS** |
| U9-3 hubble-relay not crash-looping (1 h) | **PASS** |

The plan rule "a unit with no ready endpoint, such as the current hubble-relay, is not verified" is met: relay has a ready endpoint (also seen by hand, EndpointSlice `hubble-relay-7j5ln`, port 4245).

Maturity: Specified, Coded, Declared, Running, Verified. Reconciled: exempt (Ansible-owned, as unit 7).

## Residual risks

1. One point-in-time capture, not repeated and not failure-injected (no relay kill test).
2. Flow contents are not stored, only counts.
3. U8-4 depends on the `policy-test-hubble` CronJob staying healthy.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: PASS 7 of 7.
- Failure path: the capture fails closed on an identity mismatch (exit 2) and on any failed check; no relay kill test was run.
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file and the capture directory. Nothing in the cluster changes.
