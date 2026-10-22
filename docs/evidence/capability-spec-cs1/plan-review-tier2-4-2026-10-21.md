<!-- Saved verbatim by the planner session from the reviewer's final hand-back message, extracted from the subagent transcript (independent subagent session), 2026-10-21. Only this comment was added. The transcript shows 49 turns on `claude-haiku-5-5` (plus the one hand-off line from the Opus planner), matching the model the report states. -->

# Tier 2 adversarial plan review, pass 4: CAPABILITY-SPEC-METHOD-PLAN rev 2.3.0

| Field | Value |
| --- | --- |
| Role | Reviewer (independent Tier 2 adversarial plan review, pass 4; standard 5.0.0 Section 7; AGENTS.md "Agent Roles"). Not the security pass. |
| Model | `claude-haiku-5-5` (Haiku 5.5). Stated in my session as the model I run as. |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact head reviewed | `96a5cd21656844bc497342423ba1d49a553d9118` (fetched; detached worktree at this commit) |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` (rev 2.3.0, 695 lines) and `docs/capability-specification-method-plan-id-registry.yaml` (16 entries), read from Git at the head. Governing files from `origin/main`: `AGENTS.md` (Sections 0, 1, 11, 12, 14 and Agent Roles, Governing Decisions, Agent Merges, Maturity Register), `docs/plan-and-phase-standard.md` (Sections 2, 3, 4, 7, 8, 9, 10, 12), `docs/evidence/gate-ledger.md` (O90, O91), `.github/workflows/ci.yml`, `.github/CODEOWNERS`, `scripts/lint-plan-integrity.py`, `scripts/requirements-plan-tests.txt`, `docs/verification/units.yaml`, IS-1 `docs/Engineering Documents/sequential-service-build-plan-v2.md` Section 8.7 and its document control. Pass-3 record read from the branch and its Section 15 dispositions. I did not read the pass 1 or pass 2 records or any security record. |
| Independence | Separate session from the planner (Opus 5.5). Same model id as the pass 2 and pass 3 Tier 2 reviewers (`claude-haiku-5-5`), so model separation is not met in this round; disclosed. The GitHub account is shared. |
| Actions | Read-only. Default git and `gh` identity; one `gh api` GET of `main` branch protection. A detached worktree at the head was created in my scratch directory, both linters run, and the worktree was removed (`git worktree remove`, exit 0). No edits, commits, pushes, PR comments, approvals or merges. No secrets, kubeconfig or cluster. |

## Linter results at `96a5cd21`

| Check | Result |
| --- | --- |
| `python3 -I scripts/lint-plan-template.py --require-canonical docs/capability-specification-method-plan.md` | Pass (exit 0) |
| `python3 -I scripts/lint-plan-integrity.py docs/capability-specification-method-plan.md` | Pass (exit 0), but vacuous. VERIFIED from `origin/main` `scripts/lint-plan-integrity.py` lines 64 to 72: a deliverable row of any width other than 6 or 15 appends an error, and then `if not deliverables: return []` discards every error. The 13-column D table is therefore never checked. The 11-column EG table is never reached. |
| Same script on the ID registry YAML | Pass; the script is not a registry validator, so the pass means nothing. |

## Pass-3 findings: status against rev 2.3.0

| Finding | Status | Evidence |
| --- | --- | --- |
| R3-1 hold does not reach mixed packet and pilot pull requests | **Closed** | Section 2 preamble, Section 3.3, Section 6.2 row "any later pull request that changes `docs/capabilities/`, including a unit packet or the pilot packet", Section 11. Hold stated as text, and the plan says so. |
| R3-2 OD-4 combines ack and acceptance; no dated expiry | **Closed for form, gating open (R4-8)** | OD-4a and OD-4b split; OD-4b names finding, scope, owner, expiry 2027-01-31, compensating control, closure condition (matches standard 5.0.0 Section 7). |
| R3-3 `change_ref` weaknesses (unrelated ID, record does not name the entry, substring) | **Partly closed (R4-1)** | Whole-token matching (P2, P5), base-row must name the entry, "differs from base" wording, and the tests named in P5 are all in place. The docs-file route in P5 reopens the weakness and departs from the owner's "base-ledger decisions only". |
| R3-4 O90 claim names one scope | **Closed** | Section 2 VERIFIED bullet now names both O90 item 3 scopes (4.0.0 Section 13.1 bullet 1 and 5.0.0 Section 12 item 3). Checked against the ledger row. Expiry 2026-12-11 matches. |
| R3-5 banned keys and values not listed; `active` status unclear | **Closed by design** | List moved to D3 code and `docs/capabilities/README.md`; function `active`, `deferred`, `withdrawn` allowed (P3). Acceptable under option B only if D3's review checks the list. |
| R3-6 EG1 fixture cannot produce `OWNER_REQUIRED` | **Closed** | EG1 is a reviewer checklist; the ownerless case is a P3 catalog test under EG3. |
| R3-7 expected codes for catalog deleted and renamed undefined | **Partly closed (R4-10)** | P4 says "its own error code" but names none; EG5 says "its expected code". |
| R3-8 deliverable maturity below Section 7 required states | **Closed** | D3, D4, D5, D7 "Coded to Verified"; D1, D2, D8 as stated; consistent with Section 7 Required column. |
| R3-9 `units.yaml` state steering not a governed input | **Closed as residual** | Section 11 names `units.yaml` as a readiness input; residual row with owner VR-1 added. Expiry is undated (R4-9). |
| R3-10 transitive pytest dependencies unpinned | **Closed** | D5 adds transitive pins; P11 requires the complete installed package list to equal a pinned list. |
| R3-11 `-c /dev/null` fails locally | **Closed** | Pinned empty configuration file (P11; D5). |
| R3-12 committed evidence moves the tested head | **Closed** | P14; evidence in a follow-up pull request naming tested and mutation SHAs. |
| R3-13 hostile fixtures committed under validated folders | **Closed** | Section 8.2: hostile inputs generated in temporary directories; committed fixtures clean; test that the default run passes. |
| R3-14 IS-1 Section 8.7 approval status undisclosed | **Closed** | Section 2 and D2: record the IS-1 status; mark dispositions `proposed` if unapproved. IS-1 document control confirms PROPOSED wording (verified). |
| R3-15 hash exemption allows token after the hash | **Partly closed (R4-2)** | Whole-line rule and the adversarial test are named. The exemption depends on a "header line form that P10 defines", which P10 does not define for catalog or fixture lines. |
| R3-16 JSON output unrequested | **Closed** | Section 3.2 out of scope; no format option in Section 8.3. |
| R3-17 EG3 and EG4 cite the same command | **Closed** | Each EG cites its own test file. |
| R3-18 baseline extraction undefined | **Closed** | Section 2: heading boundaries, LF, record name `standard-baseline.md`. |
| R3-19 ungoverned additions not residuals | **Closed** | Residual row in Section 15. |
| R3-20 `--registry` ambiguity; EG.CS.2 title | **Closed** | `--units` flag; registry title reworded. |
| R3-21 residual names only one table width | **Closed** | Row names both widths (checked in the script). |
| R3-22 evidence not from CI Python 3.12 | **Closed** | Section 8.6; `ci.yml` sets Python 3.12 (line 63, verified). |
| R3-23 `.gitattributes` and blob-versus-working-tree | **Closed** | P12: `.gitattributes` hashed; checked-out bytes equal hashed blobs. |
| R3-24 EG8 does not check role preservation | **Closed** | EG8 method includes the role-preservation check of the ledger row. |
| R3-25 validator exit codes undefined | **Closed** | Section 8.3: validator 0, 2, 1. |
| SEC3-1 isolation | **Closed** | P11 with the `ansible/requirements-python.txt` route as an attack. |
| SEC3-2 governed-change residual | **Partly closed** | Same as R3-3 and R4-1; acceptance row (OD-4b) exists. |
| SEC3-3 block scalars and whole-value matching | **Closed** | P1 refuses block and folded scalars; P2 whole-value matching. |
| SEC3-4 hex runs in catalog | **Partly closed (R4-2)** | Same as R3-15. |
| SEC3-5 manual-run base | **Closed** | P4: merge base with `main` for manual runs. |
| SEC3-6 holds are text only | **Closed** | Stated in Section 6.2 and Section 15. |
| SEC3-7 `.gitattributes` | **Closed** | P12. |
| SEC3-8 `units.yaml` | **Closed as residual** | Same as R3-9. |
| SEC3-9 (a) to (d) | **Partly closed (R4-6)** | Child-process output captured (P7) and ANSI and newline attacks named; Markdown metacharacters not covered. |

## New findings

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| R4-1 | High | Yes | P5 (Section 8.2), Section 2 owner direction item 4, Section 11, Section 15 OD-4b residual | P5 accepts a governed change's record through a second route: "a file outside `docs/capabilities/` and `tests/` to which the same change adds a line naming the entry's ID". That route is satisfied within the same pull request, so an agent can write the function ID into its own packet or a docs file and pass P5 with no independent record. It also departs from the owner's direction 4, which says "base-ledger decisions only". The OD-4b residual describes only a record "in an earlier record-only pull request", so this route is not disclosed. Separately, P5 treats any base-ledger row as a "decision", but AGENTS.md makes an agent-merged ledger row a record only; this is disclosed in OD-4b but not in P5. | Delete the docs-file route. If a second route is wanted, it must be an owner decision, and the cited line must exist in the base commit in a file the owner merges. State in P5 that base-ledger rows merged by an agent do not count as owner decisions, and that the residual covers them. Re-word OD-4b scope to match. |
| R4-2 | Medium | Yes | P8 (Section 8.2), P10 | P8 says "the only exemption is the complete header line form that P10 defines". P10 defines the selector's output header (SHA-256 lines and one commit line). It does not define any line of the catalog or fixtures, which is what P8 scans. The exemption therefore either exempts nothing or refers to an undefined form. The attack test "a token appended after an exempt hash" cannot be written from the plan. P8 also bans any run of 32 or more hex characters, so a 64-character hash line needs its own exemption definition. | Either remove the exemption (and the hash-in-catalog case, which the schema does not contain) or define the exact allowed line for catalog and fixtures in P8, with its own whole-line pattern and attack tests. |
| R4-3 | High | Yes | Section 5 Invariant 6, Section 8.6, Section 8.2 (no property), Standard 5.0.0 Section 8 | Standard 5.0.0 Section 8 says validators "are deterministic, offline unless the check is explicitly live, safe to rerun, and independent of ... absolute paths, mutable wall-clock order, and undeclared workstation state". The plan states offline, read-only and clock-free behaviour as invariants and in Section 8.6 ("nothing reads the network, the clock or the workstation") but no P-property and no attack test covers them. P10 covers determinism only. | Add a property (P15) for: no network access, no writes outside a temporary directory, no clock dependence, no dependence on the absolute path or the working directory of the checkout, and no reads outside the named inputs. Attack tests: a network call attempted in the tool and in the tests, a write attempt, an injected clock, a run from a different checkout path, and an undeclared extra input file. |
| R4-4 | High | Yes | P1 (Section 8.2), Section 8.3 step 1 | P1 applies its full input-safety rules (no anchors, aliases, tags, merge keys, block scalars, bounded size, depth and time, printable ASCII) only to "the catalog and fixtures". For `units.yaml` it requires only duplicate-key refusal and strict UTF-8. The validator (owner-unit existence, P3) and the selector both read `units.yaml`, so an alias bomb, a deep nesting or a tag in `units.yaml` reaches the parser without a named refusal, and no attack test covers it. | Apply P1 to `units.yaml` in full, with the same attack tests on that file, or name the subset that applies and add the matching attack tests. |
| R4-5 | Medium | Yes | Section 8.3 step 5, P9, EG4 | The ranking key "internal depth ascending" is used but never defined in the plan (grep finds one occurrence, Section 8.3 step 5). P9 requires "a total order" and EG4 requires the ranking "as specified". The primary output of the selector (the reproducible order the owner asked for) therefore cannot be checked against the plan. | Define "internal depth" (for example, longest path to an unmet dependency among the unit's own functions, counted from zero), state how a cycle or an external dependency counts, and add a P9 attack test for each case. |
| R4-6 | Medium | Yes | P7 (Section 8.2), Section 8.3 (Markdown output), SEC3-9 | P7 says catalog values are "escaped to ASCII and truncated". ASCII escaping does not neutralise Markdown metacharacters: backtick (ends a code span), pipe (adds a table column in the map), brackets and parentheses (links), angle brackets (HTML), and a leading `#`, `>`, `-` or `*` after a line break. The map is pasted into packets and PR text, so a title can change the layout and the status shown. The P7 attack tests cover CI-log injection only. | Add a P7 clause that defines the escape for each Markdown metacharacter in a value (or refuses it at P1), plus attack tests: a title containing each metacharacter, checked in both tools' Markdown output and in `--verify-map`. |
| R4-7 | High | Yes | Section 15 residual row 1 ("Expiry 2026-12-11 (exception D)"), Section 11, Section 2 OD-4 and Document Control (Standard Section 8) | Standard 5.0.0 Section 8 says branch protection "MUST require ... independent ownership review for this standard, validators, and adapters". The plan's new validators (D3, D4) and CI (D5) fall under that. The plan cites exception D for the code-owner and approval gap. O90 item (3) is exception D, which covers validator rules; O90 item (4) puts the branch-protection ownership requirement under exception C (expiry 2026-12-11, with a lapse condition). The plan mis-cites the exception and does not say what happens to D3 to D5 if exception C lapses before they merge. | Cite exception C in Section 15 and Section 2. State whether D3 to D5 can merge while exception C is in force, and what the owner decides at a lapse. Add the lapse date as a dependency of D3 and D5. |
| R4-8 | Medium | Yes | Section 2 OD-4a and OD-4b, Section 2 first bullet, Standard 5.0.0 Section 7 | Standard 7 says that "before PR opening, the human owner acknowledges every Tier A such finding and every finding involving security", and that a finding "cannot close until resolved or explicitly accepted". R2-1 (High) and SEC2-5 (security) are open, and R2-2 is a conflict under AGENTS.md Section 0. The plan makes OD-4a and OD-4b block only agent merges of catalog pull requests. It does not make them preconditions of the approval row or of any deliverable. OD-4b also lists R3-3 and SEC3-2 as findings accepted, although the plan says both are closed or partly closed. | Make OD-4a and OD-4b, and the owner's acknowledgement of R2-1, R2-2 and SEC2-5, preconditions of the plan's approval row (Section 2 first bullet). Limit OD-4b's finding list to the residual finding that remains open after this revision. |
| R4-9 | Medium | Yes | Section 15 (rows with expiry "6.0.0 plan", "Ongoing", "Before D8", "Until D5 merges", "Outside this plan"), Standard 5.0.0 Section 9 | Standard 9 says residual risks must be "explicit, owned, dated, and authorized" and that "agents cannot authorize ... residual-risk acceptance". Eleven of the sixteen residual rows have no date (they name a plan, a deliverable or "ongoing"). None is marked as needing the owner's acceptance at closure. | Give every residual a calendar expiry (for example 2027-01-31, aligned with OD-2 and OD-4b), or a named event with a date. Mark each residual "owner acceptance required at closure". |
| R4-10 | Medium | Yes | P4 (Section 8.2), EG5 (Section 13), Section 8.8 | P4 says a missing catalog "has its own error code" and EG5 requires "every mutation branch fails with its expected code". The expected code for the deleted-catalog and renamed-catalog branches is named nowhere. This is the R3-7 finding, still open. | Name the code in P4 (for example `CATALOG_MISSING`), and state it for branches 10 and 11 of EG5. |
| R4-11 | Medium | Yes | Section 6 D2, Section 13 EG2, AGENTS.md Section 11 (Validation) | D2 is Tier B. AGENTS.md Section 11 requires adversarial tests for every Tier B change. EG2's proof is "schema run; comparison with IS-1 Section 8.7; IS-1 status check", with no adversarial test (for example a seed missing one F-row, an invented function, an extra key, or a changed owner). Section 11 of the plan also does not list D2 for a security pass, although the seed sets function ownership that P5 and the selector rely on. | Add adversarial EG2 checks (each named mutation of the seed must fail) and state the security-pass decision for D2 (required, or not required with the reason). |

## Attacks tried and results

| # | Attack or check | Method | Result |
| --- | --- | --- | --- |
| 1 | Plan linters at head | Detached worktree at `96a5cd21`, `python3 -I` | Template pass; integrity pass but vacuous (script lines 64 to 72). |
| 2 | Branch protection on `main` | `gh api` GET (read-only) | Nine required checks including `Fast validations`; 0 approvals; code-owner review off; strict off. Matches Section 2 VERIFIED bullet. |
| 3 | `units.yaml` state counts | grep on `origin/main` | CLOSED 10, NOT_STARTED 80, IN_PROGRESS 2, DEFERRED 2, BLOCKED 1, WITHDRAWN 7; total 102. Matches. Unit id types were verified by pass 3, not re-run here. |
| 4 | `ci.yml` facts | grep on `origin/main` | Draft skip (line 28), `ubuntu-slim`, `fetch-depth: 0` (line 49), Python 3.12 (line 63), path-filtered plan steps, yamllint unpinned (line 162). Matches Section 8.6 and Section 2. |
| 5 | Pins file | `origin/main` `scripts/requirements-plan-tests.txt` | Pins only `pytest==8.3.4`. Matches R3-10. |
| 6 | IS-1 Section 8.7 claims | grep on `origin/main` | F5 to units 59, 55, 57; F22 and F26 deferred; F32 and F33 out of scope; F4, F14, F10, F11, F23, F25 and F29 Proposed; PROPOSED status in document control. Matches Section 2. |
| 7 | O90 item 3 scope | ledger row O90 on `origin/main` | Two scopes, expiry 2026-12-11. Plan's corrected claim is accurate. |
| 8 | Exception C | O90 item (4) | Standard 5.0.0 Section 8 branch-protection requirement; the plan cites D (R4-7). |
| 9 | Standard 5.0.0 Section 7 ack and acceptance | standard text | OD-4b has all six fields; gating gap (R4-8). |
| 10 | Standard 5.0.0 Section 8 validator rules | standard text | Offline, clock and path independence required; no P-property (R4-3). Branch-protection ownership requirement (R4-7). |
| 11 | Standard 5.0.0 Section 9 residuals | standard text | Residual rows undated (R4-9). |
| 12 | Minor-version argument | standard Section 12 and Section 2 step 2 | "Capability list" present in Section 2 step 2; D8 additions are optional; argument holds, provided EG8 checks stay as written. |
| 13 | Owner direction 4 versus P5 | Section 2 item 4 against P5 text | Docs-file route contradicts "base-ledger decisions only" (R4-1). |
| 14 | Same-PR self-citation | Reading P5 | An agent can write the function ID into a docs file in the same pull request and pass P5 (R4-1). |
| 15 | P8 exemption source | Reading P8 against P10 | Exempt form not defined for catalog or fixtures (R4-2). |
| 16 | "internal depth" | grep | One occurrence, undefined (R4-5). |
| 17 | `units.yaml` input safety | Reading P1 | Only duplicate-key and UTF-8 for `units.yaml` (R4-4). |
| 18 | Markdown breakout | Reading P7 and Section 8.3 | Backtick, pipe and link characters not covered (R4-6). |
| 19 | Offline and read-only property | Reading P1 to P14 and Section 8.6 | No property (R4-3). |
| 20 | Tier B adversarial tests | AGENTS.md Section 11 against D2 and EG2 | None (R4-11). |
| 21 | Required-check mechanics | Reading Section 11 against branch protection (required checks, `enforce_admins` per pass 3) | Section 11 says "GitHub does not stop any merge here". Overstated: a failing required check does block a merge. The real bypass is a `.github/` edit to the pins, which AGENTS.md reserves to the owner. Non-material wording point. |
| 22 | Concurrency with `strict` off | Reading Section 8.4 and Section 15 | Two valid catalog pull requests can combine into a duplicate ID on `main`; the push run is detective and can be cancelled. Disclosed as Low; not a new finding. |
| 23 | Scope creep (AGENTS.md Section 11) | Plan against owner directions 1 to 5 | Items traced to owner directions or to the pass-3 findings. No unrequested feature found. P8 and P1 detail is security-derived. |
| 24 | Pilot unit and dates | Section 2, OD-1, OD-2 | Dates consistent (2027-01-31 for OD-2 and OD-4b). |

Not re-run: the PyYAML 6.0.2 typing claims in Section 2. PyYAML is not installed in this environment and I did not install it. I rely on the planner's and pass 3's VERIFIED labels for these; for me they are ASSUMED.

## Non-material notes

- P13: "no condition" should also name `continue-on-error` and `if: always()`. The check is static review only; say so.
- Section 3.2 excludes "any `AGENTS.md` change", while the D8 path list names `AGENTS.md` where it restates the version. `AGENTS.md` on `origin/main` does not restate 4.0.0 or 5.0.0 today, so the D8 entry is conditional. Say so.
- Invariant 11 ("reverting any one deliverable in the order of Section 14 leaves CI green") is ambiguous. State it as a sequence.
- The selector's exit 2 when the catalog is invalid (Section 8.3 step 1) has no named attack test. EG4's "exit codes 0 to 4 each seen" does not prove the validator is reused.
- The `--unit` argument is not covered by P2 explicitly.
- "Verified (static)" in Section 7 is a plan label. Standard 5.0.0 Section 4 uses the Exit-Gate proof class, so the label is fine if the proof class is stated in the EG.
- P5 counts agent-merged base-ledger rows as "decisions". This is disclosed in the OD-4b residual; see R4-1.
- Review counts: 6 of 11 Tier A passes are used (three Tier 2, three security). This pass is the seventh if it is counted as a review pass; the plan's count should be updated by the planner.

## Left open

- The security pass on `96a5cd21` and the pass 4 security review are not covered here.
- OD-1 to OD-5 are owner decisions. I did not decide them.
- The runtime behaviour of D3 to D5 cannot be tested until those pull requests exist.
- Model independence: this review and the pass 3 review share the model id `claude-haiku-5-5`.

## Verdict

REQUEST CHANGES

Material findings: R4-1, R4-2, R4-3, R4-4, R4-5, R4-6, R4-7, R4-8, R4-9, R4-10, R4-11. No Critical findings. Pass-3 items still Partly closed: R3-3, R3-7, R3-15, SEC3-2, SEC3-4, SEC3-9.
