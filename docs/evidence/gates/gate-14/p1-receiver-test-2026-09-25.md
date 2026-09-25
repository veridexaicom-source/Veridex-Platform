# P1 human receiver: live test page, 2026-09-25

**Result: PASS for the receiver half of P1** (owner-attested receipt). A P0
alert raised in the cluster reached the owner's phone through Alertmanager and
Grafana IRM within about 60 s, well inside P1's 600 s. This does **not** pass
G14-B11: the scheduled drift check, its read-only identity and its missed-run
alert are not built yet.

- **Verifier tier:** 0. The agent sent the pages and read the cluster side; the
  owner reported what the phone showed. The phone receipt is owner-attested.
- **Target:** kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`,
  checked before every page.
- **Path under test:** Alertmanager route `severity="P0"` → receiver `page` →
  webhook `url_file: /etc/alertmanager-irm/url` (PR #188, merged `ca1ffb3`,
  reconciled 10:28:37Z) → Grafana IRM integration `veridex-alertmanager` →
  route `default` → escalation chain `veridex-platform` → step "Notify
  multiple Users (Important)" → user `veridexaicom`.

## Pages sent

Each page was one `amtool alert add` inside the Alertmanager pod, using the
break-glass identity (record:
`docs/security/incidents/2026-09-25-breakglass-p1-receiver-test.md`). Times are
UTC. The owner's browser and phone show UTC−4.

| Page | Alert name | Sent | Code word | What happened |
|---|---|---|---|---|
| 1 | `P1ReceiverTest` | 10:31:45 | none | Accepted by IRM (0 failed webhook requests). The owner received "a message" but could not identify it as the test. **Not counted.** |
| 2 | `VeridexTestPageForOwner` | 10:43:52 | `IHXO` (see note) | IRM alert group #260. Timeline, read by the owner in IRM: registered 10:43:55, routed to `veridex-platform`, step "Notify multiple Users (Important)" 10:43:56, **email** to `veridexaicom` sent successfully 10:43:56. No push: the owner's Important notification rules were empty, so IRM sent email. **Not counted** as a phone page. |
| — | Owner changed IRM settings | between pages 2 and 3 | — | In their IRM profile the owner added Important rules "Mobile push important", then "Email", and Default rules "Mobile push", then "Email". The mobile app was already connected. These are personal IRM settings, not in Git. |
| 3 | `VeridexTestPage3` | 11:43:53 | `QZXW` | Owner: "phone buzzed, code is correct". Receipt time not recorded. |
| 4 | `VeridexTestPage4` | 11:47:03 | `AUYL` | Owner: buzzed at **07:47 UTC−4 = 11:47Z**, code AUYL correct, then resolved in IRM. **Delay under about 60 s** (minute resolution). |

**Note on page 2's code word.** IRM showed `GMOB`, not `IHXO`. A second
`amtool` run with the same labels was also made from the owner's own
PowerShell, and it replaced the annotation on the same alert. This does not
affect the result, and page 2 is not counted.

## Cluster-side checks

- The in-cluster sink logged each page within 3 s of sending (it is on the same
  `page` receiver).
- Alertmanager logged no warning or error for any send. At about 10:52Z,
  VictoriaMetrics (read-only route) showed
  `alertmanager_notification_requests_total{integration="webhook"}` = 11 and
  `alertmanager_notification_requests_failed_total{integration="webhook"}` = 0
  since the pod started at 10:28Z.
- IRM configuration, read-only dry run of `irm-bootstrap.yml` at 10:54Z (run
  36126474920): the chain, its one important `notify_persons` step, the
  integration and its default route all exist; no drift; nothing written.

## Cleanup and drift

- 11:49:01Z: pages 3 and 4 were ended in Alertmanager (`--end` set to now).
  Pages 1 and 2 had already expired (10:46:43Z and 11:03:52Z). Afterwards no
  test alert was active.
- Zero drift: the Alertmanager pod was the same before and after
  (`ea35886d-a473-4402-8f3d-196fffc0e089`, 0 restarts), and ConfigMap
  `alertmanager-config` stayed at resourceVersion `7261076`.

## What this does not prove

- **Acknowledgement stopping escalation.** The owner resolved page 4 rather
  than acknowledging it first. The escalation chain has one step, so there was
  no later step to stop.
- **The drift check.** G14-B11 still needs the scheduled check, its read-only
  identity with a recorded denied write, a missed-run alert with a test that
  it fires, and the interval (`docs/security/p1-scheduled-drift-check.md`).
- **Reproducibility of the phone rules.** The owner's notification rules live
  in IRM, not Git. If they are removed, pages fall back to email only.

## Found during the test, outside P1

- IRM shows about 35 firing alert groups with names that exist only in the
  owner's previous reference cluster, a separate repository (for example
  `VaultBackupCronJobFailed`, `QdrantBackupCronJobFailed`,
  `OutboxDLQDepthHigh`); none exists in this repository. Something from that
  cluster still pages into the same IRM account. Not investigated; that
  repository is read-only reference and out of scope here.
- `CNPGWALArchivingStale` (P1) has fired for cluster `main` since
  2026-09-23 12:45Z, while CNPG reports `ContinuousArchiving=True`. Cause
  unknown.
