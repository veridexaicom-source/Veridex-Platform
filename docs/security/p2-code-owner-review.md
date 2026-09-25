# P2: required code-owner review on protected paths

**State: DEFERRED — single builder** (ordering decision O14, 2026-09-25).
Previously BLOCKED, missing independent reviewer (owner decision, 2026-09-22).

The owner builds alone for now. Under O14, Gate 14 may close with G14-B12
recorded as DEFERRED, not passed, until a second trusted human accepts write
access or 2027-03-31, whichever comes first. When that person joins, enable P2
exactly as described below and run B12. Nothing in this document is relaxed:
the conditions for the second account and the rejected substitutes still apply.

P2 is a Gate 14 closure prerequisite, deferred under O14. It gives production GitOps and policy
changes a real separation of duties: the person who writes a change cannot be
the only person who approves it.

## Why it is blocked

- The repository has one collaborator, `caribrefresh-source` (admin), and that
  account authors and merges the pull requests (`VERIFIED` 2026-09-22 via the
  collaborators and branch-protection APIs).
- GitHub does not let a pull request's author approve it.
- `main` has `enforce_admins: true`, so an admin cannot bypass a failed
  requirement.

Turning on required code-owner review today would therefore deadlock every
change to the protected paths. The owner's decision is to keep genuine review
and wait for a second reviewer rather than install a weaker substitute.

**Rejected alternative:** a status check that passes when the owner applies a
label. It records who acted, but the same person can author, label and merge,
so it is not independent review. It must not be described as closing P2.

## Conditions for the second account (owner decision, 2026-09-22)

- It belongs to **another trusted human**, not an alternate account controlled
  by the author of the pull requests.
- It is granted **write**, never admin.
- `CODEOWNERS` covers only the protected paths below, and protects itself.
- **One** code-owner approval is required.
- Stale approvals are dismissed when reviewable changes are pushed.
- The latest reviewable push must be approved by someone other than its author.
- `enforce_admins` stays `true`.
- The requirement is enabled only after the collaborator has accepted the
  invitation and a harmless test pull request has proved the whole merge path.

## Protected paths

`.github/CODEOWNERS`, to be added when the reviewer exists. `@REVIEWER` is a
placeholder: until it is a real account with write access, GitHub treats the
rule as unsatisfiable, which is why this file is not committed yet.

```
# Production GitOps, admission policy and their checks.
/gitops/                                        @REVIEWER
/kubernetes/cluster/policies/                   @REVIEWER
/kubernetes/cluster/network-policy/             @REVIEWER
/kubernetes/cluster/wave6-safeguards/           @REVIEWER
/ansible/roles/argocd-bootstrap/                @REVIEWER
/docs/security/network-policy-api-inventory.yaml @REVIEWER

# The checks that enforce O10/O11, and their tests.
/scripts/lint-wave6-network-deferral.py         @REVIEWER
/scripts/lint-appproject-capability-ordering.py @REVIEWER
/scripts/lint-appproject-resource-permissions.py @REVIEWER
/scripts/check-o10-argocd-config.py             @REVIEWER
/scripts/test-o10-admission.py                  @REVIEWER
/scripts/test-rbac-guard-admission.py           @REVIEWER
/tests/                                         @REVIEWER

# The review requirement itself, and what runs it.
/.github/CODEOWNERS                             @REVIEWER
/.github/workflows/                             @REVIEWER
```

## Enabling it, once a reviewer accepts write access

1. Commit `.github/CODEOWNERS` with the real handle, through an ordinary pull
   request.
2. Update the `main` protection, preserving everything already set. The current
   state (`VERIFIED` 2026-09-25 from the GitHub API) is: strict status checks
   on the ten checks below, each pinned to GitHub Actions (app id 15368),
   `enforce_admins: true`, conversation resolution required, no force pushes,
   no deletions, and `dismiss_stale_reviews: true` with zero required
   approvals. `PUT` replaces the whole protection, so the payload must list
   every required check; one left out stops being required.

   ```
   gh api -X PUT repos/caribrefresh-source/Veridex-Platform/branches/main/protection \
     --input p2-protection.json
   ```

   with `p2-protection.json`:

   ```json
   {
     "required_status_checks": {
       "strict": true,
       "checks": [
         { "context": "Ansible syntax check", "app_id": 15368 },
         { "context": "Inventory schema (five netcup nodes)", "app_id": 15368 },
         { "context": "Namespace declarations", "app_id": 15368 },
         { "context": "Provider drift (no Hetzner assumptions)", "app_id": 15368 },
         { "context": "Secret register (names only)", "app_id": 15368 },
         { "context": "YAML lint", "app_id": 15368 },
         { "context": "Argo CD Application health rule", "app_id": 15368 },
         { "context": "O10 admission guard (isolated k3s)", "app_id": 15368 },
         { "context": "RBAC admission guard (isolated k3s)", "app_id": 15368 },
         { "context": "MinIO topology (Gate 23)", "app_id": 15368 }
       ]
     },
     "enforce_admins": true,
     "required_pull_request_reviews": {
       "dismiss_stale_reviews": true,
       "require_code_owner_reviews": true,
       "required_approving_review_count": 1,
       "require_last_push_approval": true
     },
     "restrictions": null,
     "required_conversation_resolution": true,
     "allow_force_pushes": false,
     "allow_deletions": false
   }
   ```

3. **Prove the path with a harmless test pull request** that touches one
   protected path, for example a comment in `scripts/test-o10-admission.py`:
   - merging is blocked before the code owner approves;
   - the code owner's approval unblocks it;
   - pushing another commit dismisses that approval and blocks it again;
   - the author cannot satisfy the requirement alone.

   Record the result, and only then treat P2 as met.

## Rollback

Re-apply the protection payload with `require_code_owner_reviews: false` and
`required_approving_review_count: 0`, and remove `.github/CODEOWNERS`.

## Required status checks (was: related gap, not part of P2)

Until 2026-09-25 only six CI jobs were required, so a pull request could merge
while "O10 admission guard (isolated k3s)", "RBAC admission guard (isolated
k3s)", "MinIO topology (Gate 23)" or "Argo CD Application health rule" was red.
The first two are the behavioural proof of the admission guards; the last is
the Argo CD ordering rule (Gate 14 Tier 2 review, residual 3).

**Closed 2026-09-25.** On the owner's authorization ("apply all four"), all
four were added as required checks, pinned to GitHub Actions, with strict
checks kept on. Read back from the API afterwards: exactly the ten checks
listed in step 2 above. Each job runs on every pull request and push to `main`
with no path filter or `if:` condition, so none can sit unreported and block a
merge. **Rollback:** `PATCH
repos/caribrefresh-source/Veridex-Platform/branches/main/protection/required_status_checks`
with `strict: true` and only the original six checks. **Residual risk:** a
required job that flakes blocks merging until it is re-run; "RBAC admission
guard (isolated k3s)" failed once on `main` on 2026-09-25 (run 36107925389)
and passed on the next run, cause not investigated. Renaming any of these jobs
blocks every pull request until the required check is renamed to match.
