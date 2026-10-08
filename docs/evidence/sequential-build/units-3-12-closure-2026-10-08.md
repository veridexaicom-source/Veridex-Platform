# Units 3-12: closure summary

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.

Eight units are closed. Two are **not** closed and the reasons are below. Nothing was forced.

| Pos | Unit | Result | Record |
|---:|---|---|---|
| 3 | 11 Node identity and addressing | **NOT CLOSED** | below |
| 4 | 7 Cilium core | Closed (Reconciled exempt) | `docs/evidence/unit-7/closure.md` |
| 5 | 10 CoreDNS | Closed (Reconciled exempt) | `docs/evidence/unit-10/closure.md` |
| 6 | 3 Argo CD control plane | **NOT CLOSED** | below |
| 7 | 4 Root app-of-apps | Closed | `docs/evidence/unit-4/closure.md` |
| 8 | 5 Namespaces | Closed (residuals) | `docs/evidence/unit-5/closure.md` |
| 9 | 6 RBAC | Closed (residuals) | `docs/evidence/unit-6/closure.md` |
| 10 | 8 Envoy / Hubble Peer | Closed (Reconciled exempt) | `docs/evidence/unit-8-9/closure.md` |
| 11 | 9 Hubble Relay | Closed (Reconciled exempt) | `docs/evidence/unit-8-9/closure.md` |
| 12 | 12 Longhorn | Closed | `docs/evidence/unit-12/closure.md` |

## Unit 3 (Argo CD control plane): not closed

The unit asks to verify repository authentication, projects, health customizations, retry policy, sync windows and controller recovery.

- **Repository authentication:** gate 10 passed only through an operator override of its stop condition (the repo credential was writable and over-scoped). The old token revocation was recorded as pending in the repo-move notes; not re-checked here. Not met.
- **Projects:** met. `veridex` project has exact destinations and a `readonly` role; the `default` project is disabled.
- **Health customizations:** met. `resource.customizations.health.argoproj.io_Application` is present.
- **Retry policy:** partial. 16 of 28 applications declare a retry policy.
- **Sync windows:** none declared on either project. Whether that is intended is undecided.
- **Controller recovery:** not tested. It needs a controller restart drill on the live control plane, which is a high-risk operation (`.claude/CLAUDE.md` section 12) and needs your explicit authorization.
- **Stability:** `argocd-notifications-controller` shows 54 restarts and `argocd-server` 8; not root-caused.
- Argo CD images are tag-pinned.

## Unit 11 (Node identity and addressing): not closed

The unit 11 plan (PR #571, now revision 3 proposed) is a draft and owner approval is owed. Nothing was built under it. Gates 4 and 5 (control plane, kube-vip) are closed and the nodes are Ready with no cloud-controller taint, but closing the unit on those would bypass the open plan. Close it after the plan is approved and built.

## Method and limits

- Live data came from the read-only `veridex-netcup` identity. Nothing in the cluster was changed.
- Units 4, 5, 7, 10 and 12 rest on older gate closures plus a live read; they were not re-tested end to end.
- Reconciled is recorded as an exemption for Ansible-owned Cilium and CoreDNS. Under the plan's literal definition (an Argo `Application` exists) it is not met. That is a judgement for you to confirm.
- No gate-ledger rows were added, as with units 1, 2 and 51.

## Rollback

Revert the commit that added these files.
