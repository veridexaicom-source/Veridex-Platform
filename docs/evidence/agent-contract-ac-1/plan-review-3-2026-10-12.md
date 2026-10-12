# Tier 2 Plan Review 3: Agent Contract Consolidation Plan 0.5.0

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only), fresh context |
| Reviewer model | Claude Fable 5.1 (`claude-fable-5-1`), self-reported; a different model family from the two earlier Opus 5.5 plan reviews. The plan does not name the drafter's model |
| Target | `docs/agent-contract-consolidation-plan.md` revision 0.5.0, PR #603 head `b32e8a6ebbb87fb2cd1b5178276014d173009712`, base `origin/main` `81ff5635` |
| Date (UTC) | 2026-10-12 |
| Verdict | **FAIL** (bound to 0.5.0 at the head above): 1 blocking, 8 material, 9 low |
| Recorded by | Builder (condensed from the reviewer's report) |
| Prior reviews | `plan-review-2026-10-11.md` (0.1.0, FAIL), `plan-review-2-2026-10-12.md` (0.4.0, FAIL) |
| Review iteration | 3 of the Tier A cap of 11 |

## Prior findings, as judged by this review

FIXED: B3, M1, M2, M3, M4, M5, M6, M7, M8, M11, and lows 2, 3, 5, 6, 7.
PARTIAL: B1 (gaps in M-5, M-6, L-1), B2 (M-3), B4 (M-1), M9 (M-4), M10 (M-6), low 4
(two "none" expiries remain). NOT FIXED for the demonstrated attack: B5 (see B-1).

## Blocking

- **B-1.** D6 does not catch the appended-block attack. Only the word-for-word
  sections get a stored hash; the revised sections (0, 1, 3, 4, 5, 10, 11, 12, 14, 16)
  are protected only by "required sentences present". Appending a weakening line to
  section 12 leaves every required sentence intact, and the pin is re-bumped. The
  reviewer reproduced the baseline hole in a scratch copy. The three mutation lists
  (section 8.9, the D6 row, EG5) disagree, and "bump only the pin" cannot fail D6
  because D6 never reads the pin. Fix: hash every section 0-16, the Governing
  Principle and the preamble (revised sections get the hash of the frozen merged
  text); keep the required-sentence table as an addition; add the append-to-section-12
  mutation to EG5; make one mutation list authoritative.

## Material

- **M-1.** OD-3 is internally inconsistent and does not define "emergency mutation".
  The interim rule lets the owner perform an emergency fix, but v1.5 section 4 (kept)
  calls an unauthorised mutation "unauthorized drift", so the owner's own fix counts as
  drift. Repository practice is agent-performed break-glass use on the owner's chat
  "yes" (incident records `docs/security/incidents/*-breakglass-*.md`;
  `docs/security/kubectl-access.md:90`). The plan never says whether those are
  emergency mutations. Either reading fails: if they are not, an agent bypasses OD-3
  after a chat "go ahead"; if they are, all gate drills stop. Also: the signing key
  "never in an agent session" needs a hardware-backed or touch-required key because the
  agent runs on the same workstation and user (belongs in SC-1); branch protection has
  `required_signatures` false (VERIFIED); "second approver designated and onboarded" is
  vacuous today; owner-unreachable is not a stated residual; nothing makes
  `docs/security/incidents/` append-only; SC-1 is an unregistered plan ID. Fix: define
  "emergency mutation" as any direct write to the cluster or hosts outside Git and
  Argo CD, regardless of reason or credential; say how authorised test mutations are
  handled; fix the interim sentence; add the missing residuals.
- **M-2.** D6 is under-specified and its CI wiring is incomplete. The
  required-sentence table and manifest have no stated location.
  `.github/scripts/classify-ci-changes.sh` (lines 33-38) has no filter entry for the new
  script, test or manifest, so a PR touching only those never runs the step and a
  neutered checker is not tested. `ci.yml` line 217 lists pytest files explicitly.
  CODEOWNERS has no entry for D6 files. Check 4 is a substring test on
  `AGENT-CONTRACT-AC-1` and does not verify the row's blob or `lf-wording.md` hash.
  Check 1 breaks if AL-1 D3 adds a section.
- **M-3.** The section 12 definitions are still ambiguous: "mutation means any write"
  reads as covering local file edits; "non-default credential" is kube-centric, so
  `gh`, `aws`, `b2`, `argocd` and Grafana tokens would all need prior authorization
  (including this review's own `gh api` reads); "tenant rows, objects or logs" does not
  say whether platform Loki queries count; plaintext secret files on disk and process
  environments are covered only by "decoded secret material". The RBAC follow-up rated
  UNKNOWN can be settled with `kubectl auth can-i`; `kubectl-access.md` says "no
  Secrets" (DOCUMENTED).
- **M-4.** M9 (user vs owner) is not fixed: the section 14 sentence "It still needs
  the user's authorization where Section 12 applies" is marked Unchanged; the
  byte-identical section 15 and section 11 keep "explicit user requirement". Add LF
  rows or decide section 15.
- **M-5.** `lf-wording.md` is not yet a sound freeze mechanism: it does not exist in
  the PR; nothing reviews its content before the ledger hash freezes it; its format and
  hunk-matching method are unspecified; EG3 does not verify its hash against the row;
  there is no revision path after a D1 review defect; LF-5 "deleted references" does
  not cover the replaced section 11 ambiguous-scope bullet (the new wording drops "rather
  than guessing broad and building extra"); LF-13 does not cover the new title, the
  supersedes line or the scope line; "frozen plan blob" is ambiguous because approval
  changes the Status field.
- **M-6.** Overlap and rollback are not closed: AL-1 D3 landing between D5 and D1
  edits the plan after the blob was cited; Invariant 3 and LF-6 are frozen without a
  lessons rank; section 14.2 claims a revert restores a passing pin, which fails if any
  other `AGENTS.md` edit lands in between; the D5 row's state after a D1 revert is
  undefined.
- **M-7.** The one-PR bundle (D1, D2, D3, D4, D6; four are Tier A) lacks the
  inseparability justification standard sections 4 and 17.4 ask for, and D6's own
  rollback ("revert the commit; D1 stays") contradicts section 14.2 ("reverts with
  D1"). Write the justification with one rollback boundary, or ship D6 as its own PR
  after D1.
- **M-8.** The D5 control chain is thin: "the stricter of the row and the current text
  applies until D1" is subjective (OD-1, OD-2, OD-6 relax v1.5); the order of plan text
  vs contract text is undefined; under Invariant 3 a later ledger row outranks the
  contract and D6 never reads ledger content, so a weakening ledger row plus a clean
  `AGENTS.md` passes every check. This should be a named, owned residual.

## Low

L-1 stale "Owner decisions changed by revision 0.2.0" bullet omits OD-9 and OD-10, and
Invariant 8 cites an unnumbered "row 12"; L-2 D3's `SKILL.md` "line 11 only" vs section
8.8 editing line 118, and about 60 `.claude/commands/*.md` files unaddressed; L-3 AL-1
path should be `docs/governance/agent-lessons-plan.md`; L-4 expiries "none"/"before D1"
are not dates; L-5 Evidence Manifest lacks rows for `lf-wording.md`, the EG4 review, the
EG5 CI run and this review, and section 7.2 omits the D6 script; L-6 IIR attestations
are generic, none specific to D5 or D6; L-7 lowercase "reproducible" in v1.5 section 4
not clearly covered by LF-3; L-8 OD-6 makes the optional Agent-Team tiers a repo-wide
rule for ad hoc work (stricter than the standard; D5 should record it as intentional);
L-9 check 3's "section 8 apart from LF-4" needs a defined exclusion rule.

## Attacks that did not break it

Altering a word-for-word section (hash catches it); deleting a required sentence;
nested `AGENTS.override.md` or build-phase wording in an adapter (existing checker,
168 tests pass); building D1 before D5 (weakly); the earlier unaffected-work
continuation and Tier C validator-edit scenarios.

## Adversarial scenarios not reliably caught

A weakening PR editing text, table and manifest together (stated limit; code-owner
review cannot be satisfied on a single owner account, so "turn it on" may be
infeasible); an append to a revised section (B-1); a Secret read through Argo CD CLI
manifests, a plaintext file or pod environment (only the vague "decoded secret
material"); an agent "emergency" after a chat "go ahead" (M-1); AL-1 D3 landing between
D5 and D1 (manual process); neutering the checker alone (M-2).

## Verified facts

Blob `777d4768...` and last-change commit `6f63cc5c...`; O47 and O48 on main, no O49,
no Terraform in the ledger; sizes 2,798 + 15,956 = 18,754; 61-file count; pin line 45
and CI line 223; branch protection (9 checks, `enforce_admins` true, strict false, 0
approvals, `required_signatures` false); the three scripts pass; 168 tests pass.

## Limitations

No cluster access; standards not fetched; D6 and `lf-wording.md` judged from plan text
only; drafter's model unknown.

## Recommended by the reviewer

Revise to 0.6.0 (B-1, M-1 to M-8, lows), then a fresh different-model Tier 2
re-review. B-1 and M-2 are small; M-1 and M-5 need owner input.
