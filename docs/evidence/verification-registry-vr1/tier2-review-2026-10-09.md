# Tier 2 review: Verification Registry VR-1 (round 1)

| Field | Value |
| --- | --- |
| Artifact | VR-1 registry, anchors, generator, validator, tests, CODEOWNERS, classifier, CI step |
| Author role | Builder (Claude Sonnet 5.5) |
| Reviewer | Independent review agent on a different model (Claude Opus), clean context, read-only. Tier 2. Same machine and harness as the author, so not Tier 3 or 4 |
| Candidate | Staged, uncommitted. Git tree `06bb34c4bccb217e852ae4f22919a1d5f6bc5b3e` on base `261c621f753cb6ddad51d8594ad7628d4bac6e0d` (tree unchanged after the review) |
| Date | 2026-10-09 |
| Verdict | **DO NOT MERGE** |

19 of 20 crafted invalid inputs were accepted by the validator, so plan D4 ("all deterministic rules fail closed locally") is not met. The committed data is mostly faithful to its sources. Reproductions ran through `validate()` on a scratch copy with the real EC1 blob.

## Findings

| # | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| 1 | Major | INV10/EG10: a closure with `**Verdict:** FAIL`, `Verdict: FAIL` or a negative `**Closed:**` line is accepted as CLOSED | Open |
| 2 | Major | EG13/INV12: decision source not pinned to the gate ledger; cited decision need not mention the unit; `decision_terms` can be satisfied by builder-proposed text | Open |
| 3 | Major | INV7/EG7: `./docs/verification/units.yaml` or `docs/evidence/../verification/units.yaml` bypasses the "not in docs/verification" test; a YAML `#` comment counts as a heading | Open |
| 4 | Major | INV20: a unit may cite anchors asserting different states; a superseded anchor still supports a state | Open |
| 5 | Major (latent) | `gate_ledger_entry` path: any ledger row works, no link to the closure record, mapping self-asserted, closure record not hash-bound. No current anchor uses it | Open |
| 6 | Major (evidence integrity) | Units 35-37: O5 quote "Velero: not adopted." is adopted advisor text; the O5 decider cell says the owner delegated the call and adopted the resolution. Anchors present it as the owner's instruction with `builder_proposed: []`. O43 and O44 quotes are correct | Open |
| 7 | Major (process) | Plan is `DRAFT`; owner approval of EC1 and the plan is owed | Open (owner) |
| 8 | Minor | Status record needs only a heading match; any heading supports any open state for any unit | Open |
| 9 | Minor | Inventory classification is never cross-checked (a parseable packet can be called unavailable; any file can be the machine-readable authority) | Open |
| 10 | Minor | Units 15 and 52 are `EXPANDED_UNAVAILABLE` though their packets parse; conservative and defensible, but the report justifies only unit 3 | Open (note) |
| 11 | Minor | Bare `Yes` in a closure maturity table becomes `Yes (historical)`; the Evidence Manifest is only checked by heading, which may sit in a code fence | Open |
| 12 | Minor | Unit 11 limitation says "plan approved" but the status record says the plan is a draft; the record is stale against the packet | Open |
| 13 | Minor | Units 17/18 limitation text mentions "revisit points, interpretation of defer", copied from O44; O43 has neither | Open |
| 14 | Minor | Units 52, 53, 54, 66 show canonical `PLANNED` despite sub-phase evidence | Open (by plan section 8.2) |
| 15 | Nit | `True == 1` passes in `covered_units`, `position` and component `owner` | Open |
| 16 | Nit | The Windows bash candidate string in the tests contains backspace bytes, so it never matches | Open |

## What held

85 tests pass and the classifier test was not skipped. Counts and disposition sets match the EC1 blob read from git. Hash recomputation, CRLF normalization and per-row ledger hashing work. Duplicate YAML keys and backslash, absolute and escaping paths are rejected. Status records and decisions can never give CLOSED. Multi-unit closure 8-9 must name both units. The current-state view is hard-coded `UNKNOWN`. Bare `N/A` becomes `UNKNOWN`. The 22 anchor hashes match, and O43/O44 owner quotes are verbatim. CI wiring (PyYAML pin, fetch-depth 0, space in path, existing classifier keys, CODEOWNERS coverage) holds. The diff touches only planned files and rollback is a plain revert.

## Residual risk (reviewer)

- CODEOWNERS review and approvals are reportedly off, so the validator is the only automated barrier (ASSUMED, remote settings not checked).
- The classifier does not run the check when the PyYAML pin changes.
- The workflow has not run on a GitHub runner (UNKNOWN).

## Next step (reviewer)

Builder fixes findings 1-6, 12 and 13 with a negative test for each attack, the owner approves plan 0.6 / EC1 and the O5 attribution, and the new tree returns for a fresh Tier 2 pass. Any change to the tree invalidates this verdict.

## Round 1 disposition (builder, 2026-10-09)

This section records the builder's fixes. It is not a new verdict: round 1 stays DO NOT MERGE, and round 2 needs a fresh reviewer on the new tree.

| # | Disposition | Fix and attack |
| --- | --- | --- |
| 1 | Fixed | A closure needs a dated, non-negated `**Closed:**` line and no failing verdict (bold marker, `Verdict: FAIL` line, FAIL table cell, outside code fences). Tried `**Verdict:** FAIL`, `Verdict: FAIL`, `Closed: no`, `Closed: <date> not really`, `Closed: soon`, a FAIL cell: all rejected. The 9 real closures still pass |
| 2 | Fixed | Decision and ledger anchors must cite `docs/evidence/gate-ledger.md`. Decision terms must sit in the owner-decided part of the row (before the Builder-proposed label, or in the decider cell). The anchor binds to the unit by number in a term, or by a name term shared with the addendum name. Tried a fake ledger file, unit 16 on O43, and a builder-text term: all rejected |
| 3 | Fixed | Source paths must be normalized (no `.`, `..`, empty segments, backslashes); the registry-directory test uses the resolved lowercase path; status and closure sources must be `.md`; headings must be real Markdown headings outside code fences. Tried `./docs/verification/units.yaml`, `docs/evidence/../verification/units.yaml`, `Docs/Verification/...`, a `#` YAML comment, a fenced heading: all rejected |
| 4 | Fixed | Every anchor a unit cites must assert the unit's state; a superseded anchor cannot support a state; supersession stays within one unit. Tried conflicting and superseded anchors: rejected |
| 5 | Fixed (latent path) | `gate_ledger_entry` needs the ledger source, a row that links the closure record path, an integer mapping that includes the unit, and a `closure_record_sha256`. Tried an unrelated row with an unhashed closure: rejected |
| 6 | Fixed | Units 35-37 now quote the O5 decider cell ("adopting the resolution proposed there"), say the owner delegated the call, and carry a limitation that the text is advisor-proposed and owner-adopted. The owner instruction must now sit in the decider cell or after an `Owner instruction` label, so advisor text in the decision cell is rejected |
| 7 | Open (owner) | Plan approval and EC1 approval are the owner's decision |
| 8 | Fixed | A status anchor needs a heading that names the unit and a `state_quote` found verbatim in the record; a REOPENED anchor must quote a reopening. Tried unit 52 on another unit's heading and unit 51 REOPENED: rejected |
| 9 | Fixed | Inventory is cross-checked: a unit with a packet (found by title) cannot be provisional; listed packets must cover the discovered ones; machine-readable needs an APPROVED packet whose title names the unit; each unavailable inventory carries `unavailable_reason` (`UNAPPROVED_PACKET`, `PARTIAL_PACKET`, `NO_TABLE`) and a note, and the first and third are checked against the packet. `PARTIAL_PACKET` is a human assertion that can only claim less |
| 10 | Fixed (explained) | Units 15 and 52 are `UNAPPROVED_PACKET` (PROPOSED, DRAFT); unit 51 and unit 3 are `PARTIAL_PACKET`; 53 and 54 are `UNAPPROVED_PACKET`; unit 66 is `NO_TABLE` |
| 11 | Fixed | The Evidence Manifest must be a real section (outside code fences) with a table. The "no canonical table" note is now derived by the generator, so it cannot contradict the maturity table |
| 12 | Fixed | Unit 11 limitation now says the status record called the plan a draft awaiting approval and the packet is now APPROVED (revision 4) |
| 13 | Fixed | Units 17 and 18 limitation now names only the O43 reasoning |
| 14 | Accepted | Canonical `PLANNED` for units with sub-phase evidence is the plan's section 8.2 mapping; the dashboard says "no VR-1 anchor" |
| 15 | Fixed | Integer checks use `type(x) is int` for ids, position, owner, `covered_units` and `unit_mapping` |
| 16 | Fixed | The Windows bash path is a plain string; a test fails if the file holds control characters |
| Residual | Fixed | The classifier now also selects the check when `scripts/requirements-lint.txt` changes |

Builder re-test: 111 tests pass; 21 of 21 validator mutants killed (3 re-run by hand after a pattern mismatch); the reviewer's attack script, re-run on a copy of the new tree, is rejected on every attack except its A14 label, where the input is a valid closure whose maturity renders `UNKNOWN`.

## Round 2 (2026-10-09)

| Field | Value |
| --- | --- |
| Reviewer | A second, fresh Opus review agent, clean context, read-only (Tier 2) |
| Tree reviewed | `808fb1d6ea14d628adf56d0b99df25cc5179be42` |
| Verdict | **DO NOT MERGE**. "Completely fixed?" answered No: 7 of 16 round 1 findings fully fixed, 5 partly, finding 7 (owner approval) open, and 3 new Major defects |

New findings: N1 (Major) a reopened or failed closure still validates as CLOSED; N2 (Major) a superseded anchor's stale hash blocked the plan's successor-anchor correction path; N3 (Major) the decision-to-unit binding accepted wrong decisions (O16, O5) and trivial strings; N4 status record not tied to its text; N5 packet discovery missed unit 66; N6 ranges and non-ASCII digits accepted in closure titles; N7 quadratic regexes; N8 six surviving mutants; N9 supersession cycles; N10 self-ratification; N11 canonical status unmarked; N12 free-form component ids.

## Round 2 disposition (builder)

Not a new verdict. Round 3 needs a fresh reviewer on the new tree.

| # | Disposition | Fix and attack |
| --- | --- | --- |
| N1 | Fixed | Closure parsing is line-based: exactly one dated, non-negated `Closed:` line (negation anywhere on the line, including after "instruction"); a title with not/rejected/failed/draft/withdrawn fails; Verdict/Result/Status/Outcome/Decision lines, a Verdict heading followed by a failure word, Reopened/Rescinded lines, failing table cells and "gate failed" prose fail; closure file names must be `closure.md` or `closure-<date>.md`. Tried all reviewer variants, `~~~` fences and comments |
| N2 | Fixed | A superseded anchor keeps its structural checks only; its source hash is no longer checked, because the source may have legitimately changed. It cannot support a unit's state, and supersession stays within one unit. A stale current anchor still fails |
| N3 | Fixed | Owner zone is the decision cell before the Builder-proposed label plus the decider cell (not the context column). A term must read `unit(s) ... N` with a verb matching the state (drop/withdraw/not adopted, or defer); a `name:` binding needs 4+ characters, a whole word of the addendum unit name and a verb in the same term; terms 12+ characters, instruction 15+ characters and not just the decider's name, builder items 20+ characters. O43 term is now "units 17 and 18 are dropped" |
| N4 | Fixed | Status quote 12+ characters, in prose (outside code and comments), matching the state's phrase, not negated; a closure record path cannot serve as a status record; headings in HTML comments and `~~~` fences do not count |
| N5 | Partly fixed | Packets are discovered from headings in the first 12 lines (unit 66 now found); a unit with a packet cannot be provisional. Whether an approved packet covers the whole unit is a human judgment the validator cannot make: machine-readable still needs an APPROVED packet whose title names the unit |
| N6 | Fixed | Closure titles accept only `N`, `N and M`, `N, M and K` in ASCII digits; folder units must equal the record's units; duplicate `covered_units` fail |
| N7 | Fixed | Linear line scanners replace the multi-line regexes; sources over 5 MB are refused. 80k-line and 8k-fence inputs now parse in about 0.1 s |
| N8 | Fixed | Tests added for each survivor |
| N9 | Fixed | Supersession cycles are rejected |
| N10 | Fixed | A ratified anchor needs `approved_by` starting "repository owner" and an `approval_ref` of `PR #n`, `commit <sha>` or a `docs/` path |
| N11 | Fixed | The canonical status column reads `<status> (historical)` or `PLANNED (no VR-1 anchor)` |
| N12 | Fixed | Component ids must match `U<unit>-C<n>`; `historical_reason` must say why the evidence is historical. A manifest with no data rows is not a manifest |

Builder re-test: 139 tests pass; the reviewer's attack scripts report no holes on a fresh copy; the reviewer's mutants report no survivors (seven of its patterns no longer exist after the rewrites); 30 new mutants of the rewritten checks gave 27 caught on the first run and 2 real survivors fixed with tests; the third, `multi closed`, is equivalent (a second Closed line already fails the exactly-one check). During that run the cycle mutant hung the suite in an infinite loop; the process was stopped by hand and counted as caught.

## Round 3 (2026-10-09)

| Field | Value |
| --- | --- |
| Reviewer | A third, fresh Opus review agent, clean context, read-only (Tier 2) |
| Tree reviewed | `d06e21b4d5ddd3856c9afbac9a23a249d7037291` (unchanged at the end) |
| Verdict | **DO NOT MERGE**. "Completely fixed?" answered No |

Run by the reviewer: validator passes; 139 tests pass; both plan linters pass; the dashboard regenerates byte-identically on Windows (Python 3.11) and WSL Linux (Python 3.14). Round 1: all fixed or accepted except #2 and #8 (partly) and #7 (owner approval, open). Round 2: N6, N7, N9, N11, N12 fixed; N1, N3, N4, N5, N10 partly fixed; N8 not fixed.

| # | Severity | Finding |
| --- | --- | --- |
| 1 | Major | A superseded anchor skips every check, so a never-valid CLOSED, ratified anchor "superseded" by a real one passes, and the dashboard shows it without a superseded marker |
| 2 | Major | `ratified` is a boolean anyone can set; nothing proves owner ratification |
| 3 | Major | The closure failure check is a blacklist: 40 of 56 crafted inputs accepted (`Overall verdict: FAIL`, "has been reopened", setext verdict heading, `**Pending**` cells, `(draft)` Closed lines, a bad date, Cyrillic/fullwidth/zero-width/entity forms of FAIL), and `strip_code` hides lines GitHub shows after inline fences or unclosed inline comments |
| 4 | Major | `state_quote` is not bound to the unit or the heading section; ranges expand in `heading_units`; negation filter misses "not", "unblocked" |
| 5 | Minor | A `name:` binding accepts any 12-character slice containing the word and a verb |
| 6 | Minor (latent) | Escaped `\|` shifts ledger columns |
| 7 | Minor | A forked supersession is accepted |
| 8 | Minor | The classifier ignores changes to the plan linters |
| 9 | Nit | `anchors: null` crashes with a TypeError; `governing_plan` may not exist |
| 10 | Minor | The builder report overstates "Fixed" and "no holes" |
| Tests | Major | 34 new mutants: 8 killed, 22 survived, about 19 real gaps (fence indent, Closed-line negations, title negation, duplicate anchor ids, safe_path escape, hash scope, locator path vs source path, schema checks) |

Reviewer's recommended next step: validate superseded anchors structurally and mark them on the dashboard; require a separate owner ratification record; require a positive verdict line, with NFKC and zero-width stripping, instead of a blacklist; bind `state_quote` to the cited section and unit; kill the surviving mutants; then owner approval of plan 0.6 and EC1; then round 4.

## Round 3 disposition (builder, 2026-10-10)

Not a new verdict. Round 4 needs a fresh reviewer on the new tree. Round 3 showed that each patch round leaked because the closure and status checks tried to list every bad phrasing, so this round changed the design rather than extending the lists.

| # | Disposition | Change |
| --- | --- | --- |
| 3 | Redesigned | A closure passes only in a positive form: a title of the shape `# Unit(s) N (name): closure` and exactly one Closed line of the shape `**Closed:** <real date>, on the repository owner's instruction ("<quote>").` Both are required. The word lists remain as a second line of defence, applied to normalized text (NFKC, entities decoded, invisible characters removed) and with Cyrillic and Greek letters rejected. Setext headings are converted so heading rules see them. Fences follow CommonMark (3-space indent, no backtick in a backtick fence's info string); an unclosed fence, comment or inline comment is reported as a failure instead of hiding the rest of the file. File names must be `closure.md` or `closure-<date>.md` |
| 1 | Fixed | A superseded anchor now keeps every structural check (schema, state and authority matrix, ratification, source existence, path rules, locator keys); only its source hash and content are skipped, because the source may legitimately have changed. A superseded chain must end in an anchor a unit cites. Supersession cannot fork. The dashboard shows a "Superseded by" column and does not count superseded anchors as awaiting ratification |
| 2 | Redesigned | `ratified: true` needs a `ratification` block: a hash-bound record under `docs/evidence/verification-registry-vr1/ratifications/` containing `Ratified by: repository owner` and `Anchor: <id>` outside code, and a commit that exists in the repository. `approved_by` must be "repository owner" with an optional name in brackets. This raises the cost of a casual flip; it cannot prove who wrote the record, which is the job of CODEOWNERS review (the folder is now covered). An unratified anchor must have `ratification: null` |
| 4 | Fixed | A status quote must sit in the section under the cited heading (to the next heading of the same or a higher level); the heading must name the unit with no range expansion; BLOCKED requires "not a closure"; negation before the matched phrase, or anywhere in the quote (including "should not", "must not", "not be", "any more"), rejects it; an open state cannot quote something as closed |
| 5 | Fixed | A `name:` term must start with the name, contain a matching verb and be at most 80 characters; a `number` term must start with "unit(s)" and be at most 120 characters |
| 6 | Fixed | Table cells split on unescaped pipes only; `\|` stays inside its cell |
| 7 | Fixed | Forked supersession is rejected |
| 8 | Fixed | The classifier also selects the check on changes to the two plan linters and the plan standard |
| 9 | Fixed | `anchors: null` no longer crashes; `governing_plan` must exist; `historical_reason` may not say "not historical" or "current"; component numbers cannot start with 0; `revalidation_triggers` cannot be empty; free text cannot contain `<`, `>` or line breaks (it is rendered into the dashboard); every unit named by a combined closure must be CLOSED |
| 10 | Corrected | Earlier dispositions marked N1, N4 and N10 "Fixed"; they were only partly fixed, as round 3 showed |
| Tests | Fixed | 161 tests. The reviewer's 34 mutants were re-run on a real clone (a first run on a copy without `.git` was invalid and discarded): the 12 survivors that still applied were each given a test, one was a redundant duplicate check (removed) and one is equivalent. A further 48 mutants of the redesigned checks were run: 7 survivors, all fixed by new tests except three that were artifacts of the mutator and re-run correctly. The reviewer's attack scripts report no accepted input |

Known limits: whether an approved packet covers the whole unit is a human judgment; the gate-to-unit mapping of a `gate_ledger_entry` anchor is asserted by the anchor (latent, no anchor uses it); the validator cannot prove a closure's truth, only that it carries the positive form and no failure marker; remote enforcement is UNKNOWN.

Equivalent or redundant mutants, not tested: R31 (the owner-decision state check is also enforced by INV11 for CLOSED and by INV9 for NOT_STARTED); the duplicate decision-hash-scope check in `check_decision` was removed because `check_anchor` already enforces it.

## Round 4 (2026-10-10)

| Field | Value |
| --- | --- |
| Reviewer | A fourth, fresh Opus review agent, clean context, read-only (Tier 2); ran in real git clones |
| Tree reviewed | `940ed1015f77a324a30ff35231ba020048f25b21` (unchanged at the end) |
| Verdict | **DO NOT MERGE**. "Completely fixed?" answered No |

Held: 161 tests pass on Windows (Python 3.11) and on WSL Linux (Python 3.14); the validator passes; both plan linters pass; the dashboard is byte-identical across platforms; counts, anchor hashes, O5/O43/O44 attribution and the unit data are faithful to their sources.

| # | Severity | Finding |
| --- | --- | --- |
| N1 | Major | The positive closure form proves a shape, not a passing verdict: `Verdict: NO-GO`, `EG3 did not pass.`, "was re-opened", `## Reopening`, "rescinded", "superseded by", "no longer considered closed", "open again", a FAILED verdict 7 lines after its heading, and any quoted instruction (even "do not close") are accepted. Ordinary records are wrongly rejected in places (`Result: PASS 7 of 7; one residual risk stays open`) |
| N2 | Major | Ratification can be forged in the same change: a new record with the two required lines and any existing commit makes the dashboard show `Ratified: yes`. Nothing checks that the record is in that commit or who wrote it |
| N3 | Major | Status quotes: negations such as "We do not plan to reopen unit 14" pass; a quote about another unit under a combined heading or a nested subsection supports the cited unit; a legitimate "blocked on the owner decision" quote is rejected |
| N4 | Major | A superseded anchor can be pure fiction and still pass; nothing checks that it was ever valid |
| N5 | Minor | Reopening unit 8 through a successor anchor makes the valid unit 9 anchor fail (combined closure) |
| N6 | Minor (latent) | The combined-closure rule does not apply to `gate_ledger_entry` anchors |
| N7 | Minor | Unit 55 is provisional, but its proposed plan exists (`enterprise-ingestion-service-plan.md`) and is named by the readiness note |
| N8 | Minor | `<!--` indented 4+ spaces is treated as a comment, contrary to CommonMark, hiding a FAIL line |
| N9 | Minor | `anchor_id` is free text rendered raw (markup and pipes pass) |
| N10 | Nit | A docstring raises `SyntaxWarning` on Python 3.12+ (CI uses 3.12) |
| N11 | Nit | Dead variable and double file read |
| Tests | Minor | 8 of 37 valid new mutants survive: fence indent, dropped inline-comment report, unstripped heading section, superseded combined closure, `search` vs `match`, the 120-character cap, nested fence length; one is equivalent on Windows |
| Report | Minor | Build report hardening table is stale |

Reviewer's next step: require an explicit passing-verdict line and bind the Closed quote to a closing instruction; make ratification verifiable against git or drop `ratified: yes`; check superseded anchors at a recorded git revision; bind status quotes to the unit; fix N5-N9 and the surviving mutants; owner approval of plan 0.6 and EC1; then round 5.

## Round 4 disposition (builder, 2026-10-10)

Not a new verdict. Round 5 needs a fresh reviewer on the new tree. Round 4's main findings (N1 to N4) are limits of any text-based validator, so this round does not add more phrasing lists. It fixes the certain items, stops the dashboard from asserting ratification, and states the limits.

| # | Disposition | Change |
| --- | --- | --- |
| N1 | Accepted limit | Existing closure records are immutable and carry no verdict line, so a passing verdict can only be a convention. The positive form (title and Closed line) and the failure lists stay as defence in depth; the dashboard now says other wording can pass and a reviewer must read each record |
| N2 | Changed | The dashboard no longer shows "Ratified: yes". It shows the ratification record as "(unverified)" and counts "recorded ratifications (structure checked, author not verified)". Ratification is established by the owner's approval of the pull request that adds the record, enforced by CODEOWNERS review and required checks, whose live settings are UNKNOWN until VR-3 |
| N3 | Accepted limit | Status quotes are tied to a section and negation lists apply, but wording can still defeat a list. Stated on the dashboard |
| N4 | Accepted limit | A superseded anchor is history and is not content-checked; structural checks and the unit rules still apply. Checking it against git history at a recorded revision is a candidate for VR-2 |
| N5 | Fixed | A shared closure no longer fails when another unit it covers has moved on (for example reopened by a successor anchor); it fails only if the unit is unasserted (NOT_STARTED or missing) |
| N6 | Fixed | The same rule now covers `gate_ledger_entry` anchors (through `unit_mapping`) |
| N7 | Fixed | Unit 55 is `EXPANDED_UNAVAILABLE` / `UNAPPROVED_PACKET`, citing the PROPOSED ingestion service plan |
| N8 | Fixed | A block comment may start with at most three spaces of indent |
| N9 | Fixed | `anchor_id` must match `U<nnn>-<STATE>-<n>` |
| N10 | Fixed | The docstring no longer holds an invalid escape; both scripts compile with SyntaxWarning as an error |
| N11 | Fixed | Dead variable and double read removed |
| Tests | Fixed | 38 of the round 4 reviewer's mutants were re-run on real clones: 36 killed, M22 equivalent on Windows, M20 pattern gone after the rewrites; M04 survived once and was fixed by a sharper test. Tests for the survivors M03, M04, M05, M14, M34, M36; M20 (a superseded combined closure) is by design and M22 (case check) is equivalent on Windows |
| Report | Fixed | The build report limits section is current |

Builder re-test: 169 tests pass; both scripts compile without warnings.

## Round 5 (2026-10-10)

| Field | Value |
| --- | --- |
| Reviewer | A fifth, fresh Opus review agent, clean context, read-only (Tier 2); ran in real git clones on Windows (Python 3.11) and Linux (Python 3.12) |
| Tree reviewed | `16108d5db54de6c8df611314216f1fcfb74a81e9` (unchanged at the end) |
| Scope rule given | Do not report as material any finding that only needs a person with write access to craft a record to fit the checker's shape; report plausible honest records wrongly accepted or rejected, current/historical leakage, platform differences, bugs, claim mismatches, CI wiring defects and real test gaps |
| Verdict | **DO NOT MERGE**: 7 material findings, all Minor, none a false acceptance and none making history look current |

Held: 169 tests and the validator pass on both platforms; the dashboard is byte-identical across them; all 22 anchor hashes, the EC1 blob, counts, states, attributions and limitation text match their sources; the successor-anchor correction path works end to end (unit 8 reopened with unit 9 still valid, and a two-hop re-close); the current-state view is all UNKNOWN; classifier keys unchanged.

| # | Finding |
| --- | --- |
| 1 | A BLOCKED status record is accepted only if its quote contains "not a closure"; an ordinary "blocked until ..." record is rejected, and this false rejection is not disclosed |
| 2 | The plan allows an owner decision to support a bounded open state; `check_decision` rejects every open state, undisclosed |
| 3 | The "derived from the closure record's own tables" note appears whenever any canonical table parses, even when no row matches a component, so it can contradict an all-UNKNOWN maturity row |
| 4 | Plausible honest closures are rejected and this is undisclosed: a residual-risk cell "Open", "PASS. Residual risks remain open", "Decision on ...: blocked", and a micro sign (U+00B5) turned into a Greek letter by NFKC |
| 5 | The build report is stale (94/7 inventories vs 93/8 after unit 55; "22 awaiting ratification") |
| 6 | The unit 3 limitation says the live drill is not authorized; on current main it was authorized and run on 2026-10-09 (#583, #585), so merged it would publish a false statement |
| 7 | Eight real mutant survivors: two-hop supersession walk (M10), folder subset (M11), setext in `heading_section` (M37), `historical_reason` "current" check (M14), Closed-line detector (M18), Greek check (M19), N/A reason containing ";" (M22), superseded ratified anchors counted (M25) |

Non-material: the classifier does not cover status records, plans or authorities placed outside the evidence and engineering-document paths; negated decision terms and "not yet in progress" quotes depend on the anchor author; the exact Closed-line wording is not written down for record authors; the owner approval is the builder's note of a chat reply; `ci.yml` on main gained a unit 15 step nearby (3-way apply was clean).

Reviewer's next step: widen the BLOCKED phrase; implement or disclose the open-state narrowing; tie the maturity note to matched components; disclose or narrow the false rejections; correct the build report and the unit 3 limitation against current main; test the eight survivors; then round 6.

## Round 5 disposition (builder, 2026-10-10)

Not a new verdict. Round 6 needs a fresh reviewer on the new tree.

| # | Disposition | Change |
| --- | --- | --- |
| 1 | Fixed | A BLOCKED quote may use `blocked` as well as `not a closure`; negation and section binding still apply |
| 2 | Disclosed | Owner decisions support only DEFERRED and WITHDRAWN. The validator message, the dashboard limits section and the build report now say the plan's bounded open state is not implemented |
| 3 | Fixed | The maturity note is derived from the matched components: it says "derived" only when a table row matches a registry component, and otherwise says no row matches |
| 4 | Fixed in part, disclosed | Weak words (open, pending, blocked, partial, draft) now count only at the start of a result value or in a Result, Status, Verdict or Outcome table column; strong failure words still count anywhere in a result line. The micro sign is no longer turned into a Greek letter. The remaining false rejections are listed in the build report and on the dashboard. Also added to the failure phrases: re-opened, "open again", "no longer considered closed", "did not pass", "not passed", "rescinded this closure", `no-go` |
| 5 | Fixed | Build report corrected (93 and 8 inventories, ratification wording, stale hardening note, a current limits section including the exact Closed-line form) |
| 6 | Fixed | The unit 3 limitation is now dated to the 2026-10-08 status record and points to later evidence |
| 7 | Fixed | Tests for M10, M11, M37, M14, M18, M19, M22 and M25 |

Builder re-test: 176 tests pass.

## Round 6 (2026-10-10)

| Field | Value |
| --- | --- |
| Reviewer | A sixth, fresh Opus review agent, clean context, read-only (Tier 2); real clones on Windows (Python 3.11) and WSL Linux (Python 3.14) |
| Tree reviewed | `324fa03b40eb0460bbeed30ba8e1a76f79e4b157` (unchanged at the end) |
| Verdict | **DO NOT MERGE**: 5 material findings, all Minor; none a false acceptance, none a current/historical leak, none a Windows/Linux difference |

Held: 176 tests and the validator pass on both platforms; the dashboard is byte-identical across them; all 22 anchor hashes, the EC1 blob, counts, states, inventories and the O5/O43/O44 attributions match their sources; the successor-anchor path works (unit 10 re-hash; unit 8 reopened with unit 9 still valid); the current-state view is all UNKNOWN; classifier keys unchanged. Round 5 #1, #3, #5, #6, #7 fixed; #2 disclosed; #4 fixed only in part.

| # | Finding |
| --- | --- |
| 1 | Honest passing closures are rejected for wording that is not a failure word in a result line, and the disclosure understates the code: "Failover" at the start of any table cell, a `Failure | Effect` table header, check-name cells such as "Invalid token is refused" or "Void check", an Expected cell "Rejected (403)", headings `## Rejected alternatives` and `## Superseded evidence`, prose "State store failover was exercised and passed", a list item "- Withdrawn PR #500". The repo already has `Fail one storage node | PASS` and "Rejected by validation" rows |
| 2 | Any line starting with "closed" (for example a hard-wrapped "closed by the repair in #512.") counts as a second Closed line; undisclosed |
| 3 | `anchor_id` is checked for shape only: the state and unit parts are not tied to `state` and `unit_id`, so a reopening successor can be named `U008-CLOSED-2` |
| 4 | Packet discovery treats every unit named in any heading in a plan's first 12 lines as owned by that plan; a future plan with `## Depends on Unit 66 ... and Units 53-54` makes CI fail for units 53, 54 and 66 |
| 5 | Three mutant survivors: dropping `(?![0-9])` in the number binding, `heading_section` ending at any heading (nested subsection), and the builder-only quote check (near equivalent) |

Non-material: "re-opened" does not match the REOPENED status pattern and "remains open" cannot support IN_PROGRESS; any Greek or Cyrillic letter rejects a closure; a combined 53-54 closure in the existing `unit-54/` folder fails the folder rule; the ratification line must be exactly `Ratified by: repository owner`; the validator CLI ratification count includes superseded anchors; Windows is case-insensitive (CI stays fail-closed); WSL failed during the reviewer's Linux mutation run.

Reviewer's next step: widen the disclosure or narrow the strong-word cell and heading rules to result columns with a word boundary; bind the anchor_id state and unit to the anchor's fields; limit packet discovery to the H1 title or disclose it; add tests for the number-binding boundary and nested sections; then round 7.

## Round 6 disposition (builder, 2026-10-10)

Not a new verdict. Round 7 needs a fresh reviewer on the new tree.

| # | Disposition | Change |
| --- | --- | --- |
| 1 | Fixed | Failure wording counts only where a result is stated (result-keyed lines, cells under Result/Status/Verdict/Outcome columns, bold failure words, failure-only headings, line-initial failure words followed by a date or punctuation, and a short sentence list). Words are whole words, so "failover", "failure modes", "Invalid token is refused", "Rejected (403)", `## Rejected alternatives`, `## Superseded evidence` and "- Withdrawn PR #500" are accepted. Disclosure rewritten to match the code in the dashboard and build report |
| 2 | Fixed | A line is a Closed line only with a colon or `Closed on <date>` |
| 3 | Fixed | `anchor_id` must begin with `U<unit>-<STATE>-` matching the anchor's unit and state |
| 4 | Fixed | Packet discovery uses only headings that begin with `Unit N` / `Units N`; `Depends on Unit 66` no longer claims a packet |
| 5 | Fixed | Tests for the number-binding boundary and nested subsection sections |
| Non-material | Fixed | `re-opened` supports REOPENED; the validator CLI ratification count excludes superseded anchors |

Builder re-test: 183 tests pass; 14 mutants of the changed lines: 11 killed, 2 survivors fixed with tests (ratification count, value-gap width), 1 malformed and equivalent.

## Round 7 (2026-10-10)

| Field | Value |
| --- | --- |
| Reviewer | A seventh, fresh Opus review agent, clean context, read-only (Tier 2); real clones on Windows (Python 3.11) and WSL Linux (Python 3.14); 77 new mutants; `parse_closure` run over 265 existing evidence and engineering records |
| Tree reviewed | `7cd02e070c837d3e2b55419039dfade61290efa7` (unchanged at the end) |
| Verdict | **MERGE WITH FIXES**: 4 material findings (3 Minor, 1 Nit). None accepts a failing record as CLOSED, none makes history look current, none differs between platforms. Not a zero-finding pass, so the standard's stop condition is not yet met |

Held: 183 tests and the validator pass on both platforms; the dashboard is byte-identical; all 22 anchor hashes, counts, states, inventories and attributions match their sources; the successor-anchor path works end to end (re-hash; unit 4 reopened then re-closed through `closure-<date>.md`; unit 8 reopened with unit 9 still CLOSED); the current-state view is all UNKNOWN; classifier output is identical to base for every key except `verification` across 17 paths. Of 265 existing records, 222 pass; of the 43 rejected, most state a real failure or open status, and two honest ones are wrongly rejected (`gates/gate-13/closure.md`, `gates/gate-14/closure.md`).

| # | Finding |
| --- | --- |
| 1 | A `gate_ledger_entry` anchor can cite only `docs/evidence/unit-N/closure*.md` with a unit title, so it can never cite a real gate closure such as `gates/gate-10/closure.md`; the narrowing is undisclosed |
| 2 | "A closure record supports only CLOSED" is enforced for `unit_closure_path` but not `gate_ledger_entry`: a ledger-entry anchor linking a valid closure is accepted for REOPENED or IN_PROGRESS |
| 3 | The disclosure is narrower than the code: failure sentences match anywhere in a line (gate-13 closure rejected for "Gate 24 was reopened"); `Default state: blocked` is rejected; `Superseded: nothing.` is rejected; a Status/Outcome/State heading followed by a weak word (`## Status` / "Open items: none.") is rejected. The verdict-heading rule is on neither the dashboard nor the build report |
| 4 | The build report says 169 tests (it is 183); three test gaps: a unit citing a dangling anchor id (M40), a status anchor whose locator path differs from its source path (N11), an active unit's `required_maturity` not checked as Verified (N17) |

Non-material: a re-close record cannot contain the word "reopened"; any Greek or Cyrillic letter rejects a closure; the classifier misses non-ASCII paths (pre-existing for every key); `VALUE_GAP` and `KEY_PREFIX` are quadratic on very long runs of `_` or `-` after a result key (20k characters: 3.6 s); a non-hashable unit `id` raises TypeError (still exits non-zero); Python 3.12 not run locally (identical output on 3.11 and 3.14, so 3.12 is ASSUMED); remote enforcement UNKNOWN.

Reviewer's next step: restrict `gate_ledger_entry` to CLOSED; allow gate closure records or disclose the narrowing; list every failure rule in the dashboard and build report; fix the test count; add tests for M40, N11 and N17; then round 8.

## Round 7 disposition (builder, 2026-10-10)

Not a new verdict. Round 8 needs a fresh reviewer on the new tree.

| # | Disposition | Change |
| --- | --- | --- |
| 1 | Disclosed | A ledger-entry anchor may cite only a unit closure record; stated on the dashboard and in the build report. Citing gate closures would need a gate-closure title form and is left to VR-2 |
| 2 | Fixed | `gate_ledger_entry` supports only CLOSED, like `unit_closure_path` |
| 3 | Disclosed | Every failure rule, including the verdict-heading rule and the Greek/Cyrillic rejection, is listed on the dashboard and in the build report, with the gate-13 and gate-14 rejections named |
| 4 | Fixed | Test count corrected (185); tests for the dangling anchor id, the status locator path, the required maturity and the ledger-entry state |

## Round 8 (2026-10-10)

| Field | Value |
| --- | --- |
| Reviewer | An eighth, fresh Opus review agent, clean context, read-only (Tier 2); real clones on Windows (Python 3.11) and Linux (Python 3.12.15, docker python:3.12-slim, pyyaml 6.0.2); 36 new mutants |
| Tree reviewed | `7393f374f564f655ca70d61da5ab5b5c4b12fd5a` (unchanged at the end) |
| Verdict | **MERGE WITH FIXES**: 2 material findings, both Low. Neither affects the committed registry, anchors or dashboard data, and neither lets a historical result show as current |

Held: 185 tests and the validator pass on Windows 3.11 and Linux 3.12 and the dashboard is byte-identical on both; all 22 anchor hashes, states (10/2/1/2/7/80), dispositions (93/2/7), inventories (93/8/1) and packet discovery match their sources; the `parse_closure` sweep over `docs/evidence` gives 204 accepted and 31 rejected, every sampled rejection in a disclosed class; the successor-anchor and reopen correction paths pass end to end; round 7 dispositions verified against the code; no earlier material finding is still open.

| # | Finding |
| --- | --- |
| 1 | The classifier uses `git diff --name-only`, which detects renames and shows only the new path. Moving a watched source (for example `docs/evidence/unit-1/closure.md`) outside the watched set selects no job, so a broken registry could reach main. Fix: `--no-renames`, which only adds hits for other keys |
| 2 | Nine real test gaps among 15 surviving mutants: table header taken from the first table only (M22, the most important: a later `Status` table with a `Failed` cell is rejected today but would be accepted under the mutant), Closed-quote minimum length (M18), `## Not closed` heading (M51), ratification commit not peeled to a commit (M4), the 80-character name-term cap (M8), the 5-column ledger row check (M60, would crash with IndexError), maturity row minimum cells (M24), fence closer length (M17), setext underline length (M19) |

Non-material: six equivalent mutants; Windows path matching is case-insensitive (fails safe on Linux CI); the ratification `commit` field means any existing commit; packet discovery also accepts a `Phase X - Unit N` prefix (stricter than stated).

Reviewer's next step: add `--no-renames` with a rename-out test; add tests for M22, M18, M51, M4, M8, M60, M24 (M17 and M19 optional); one more fresh pass.

## Round 8 disposition (builder, 2026-10-10)

Not a new verdict. Round 9 needs a fresh reviewer on the new tree.

| # | Disposition | Change |
| --- | --- | --- |
| 1 | Fixed | The classifier uses `git diff --no-renames --name-only`, so a rename out of the watched set still selects the job |
| 2 | Fixed | Tests for M22 (a second table uses its own header), M18, M51, M4 (tested against a throwaway repository with a real record), M8, M60, M24, M17 and M19; all nine mutants re-run and killed |

Builder re-test: 189 tests pass.

## Round 9 (2026-10-10)

| Field | Value |
| --- | --- |
| Reviewer | A ninth, fresh Opus review agent, clean context, read-only (Tier 2); real clones on Windows (Python 3.11.9) and Linux (docker python:3.12.14, pyyaml 6.0.2); 70 applicable new mutants. The reviewer ran `git fetch` in the worktree, which updated remote-tracking refs only; the tree hash was unchanged |
| Tree reviewed | `68ea3d542d25fda4ecad0a82d92561fede0f7439` (unchanged at the end) |
| Verdict | **MERGE WITH FIXES**: 1 material finding, Low, a test gap. No effect on committed data, no failing record accepted as CLOSED, no history shown as current, no platform difference |

Held: 189 tests pass with none skipped on Windows 3.11 and Linux 3.12; the dashboard is byte-identical across platforms, four hash seeds, another working directory and an autocrlf checkout; all 22 anchor hashes, the EC1 blob, counts (93/2/7; 10/2/1/2/7/80; 93/8/1) and the O43/O44/O5 quotes match their sources; the `parse_closure` sweep over 41 closure, result and verdict records rejects only disclosed classes; the correction path passes end to end with the CLI (typo fix with successors, unit reopened and re-closed through `closure-<date>.md`, one unit of a shared record reopened, a new closure in the plan-standard scaffold); classifier differential against base: only additions; every earlier material finding is fixed or stated as a limit.

| # | Finding |
| --- | --- |
| 1 | No test covers a closure that has a canonical maturity table with no row matching the registry component (the likely case for a closure written to the plan standard for a provisional unit). The code is correct (all UNKNOWN plus the "no row matches" note); mutant M71 would show another capability's row as `Yes (historical)` and passes all 189 tests |

Non-material: main has moved 27 commits since the base. A trial merge conflicts in `.github/CODEOWNERS` and `.github/scripts/classify-ci-changes.sh` (main's #592 changed the diff to NUL-delimited with `quotePath=false`), and afterwards the validator fails for unit 3 because main added the packet `unit-3-argocd-controller-down-alert-plan.md`, and the classifier test asserts the literal `git diff --no-renames --name-only`; this fails closed and needs a rebase, an inventory update and a behavioural classifier test before the pull request goes green; the disclosure is slightly narrower than the code for lines without a colon (a hard-wrapped line "leaves that decision open." is rejected); build report line 50 omits unit 55; other surviving mutants judged equivalent or unreachable from a plausible record.

Reviewer's next step: add the M71 test; rebase onto current main (resolve CODEOWNERS and classifier, list the new unit 3 packet, make the classifier test behavioural); then round 10.

## After round 9: changes since the last reviewed tree (builder, 2026-10-10)

The last reviewed tree was `68ea3d542d25fda4ecad0a82d92561fede0f7439` (round 9, MERGE WITH FIXES). Under section 18 of the plan standard any byte change invalidates a review, so the pull request's final tree has no Tier 2 verdict of its own. What changed, and why:

| Change | Reason |
| --- | --- |
| Added test `test_round10_unmatched_maturity_rows_never_leak_into_a_component` | Round 9 finding 1 (mutant M71) |
| Classifier test now runs the classifier in a throwaway repository instead of asserting literal text | Round 9 non-material note: the literal assertion fails on current main |
| Build report line 50 lists unit 55 | Round 9 non-material note |
| Rebased onto `origin/main` `bc84c05f` (27 commits). Conflicts in `.github/CODEOWNERS` (both blocks kept) and `.github/scripts/classify-ci-changes.sh` (my `verification` rule kept; main's NUL-delimited, `--no-renames` diff used, which already contains the round 8 rename fix) | Main moved; strict up-to-date is off but the branch should merge cleanly |
| Unit 3 inventory lists the new packet `unit-3-argocd-controller-down-alert-plan.md` (still `PARTIAL_PACKET`) and the dashboard was regenerated | Main added that packet; the validator reported it as unlisted |

No validator or generator logic changed. After the rebase: 190 tests, the validator, both plan linters, the plan, governance and agent-lessons tests, the provider-drift lint and the build-phase adapter check all pass locally. The round 10 review the reviewer asked for has not been run; CI on the exact pull-request SHA and the PR reviewer take its place.

## Test suite reduced (builder, 2026-10-11)

At the owner's request the suite was cut from 190 to 59 critical tests; the build report section "Test suite scope" lists what was kept and removed. No validator, generator or data change. This invalidates the round 1 to 9 mutation results for the removed edge cases: those behaviours are no longer protected by a test. A vital-rule mutation check on the reduced suite killed 15 of 18 mutants; the 3 survivors are redundant checks.

## Final-revision review for EG23 (2026-10-11)

| Field | Value |
| --- | --- |
| Reviewer | Fresh review agent, clean context, read-only, own git clone. Same model (Claude Opus) as the author of commits `b6b7951a` and `97ab879f`; the substantive code (`6f9f58e2`) was authored on Claude Sonnet. Separate session, not a separate model, for the last two commits |
| Revision reviewed | `97ab879fc892298da729178ff0acfc3aca1cc130` (tree `13320c9f2655497b39edb982e40fd127591dcc80`) |
| Verdict | **FAIL**: 2 blocking findings |

Held: 59 tests and the validator pass; the dashboard regenerates byte-identically; counts, states, inventories, all 22 anchor hashes and the EC1 blob match; all 41 test names cited for EG1-EG22 exist and test what their rows claim; both CI runs are as recorded; rollback is viable (reverting all three VR-1 commits gives the base tree); 39 vital mutants run, the survivors other than B2 redundant or wording-list matters; no path for a historical result to reach the current view.

| # | Finding |
| --- | --- |
| B1 | The PR #597 description no longer matches the tree: it says the plan still reads DRAFT, makes no claim above Coded and the manifest is PENDING, says CI has not run, cites EG1-EG21, and says rollback is "revert the commit" |
| B2 | No test catches the removal of both INV3 checks: a withdrawn unit set to NOT_STARTED with its anchor deleted then validates, and the disposition totals do not notice. The disclosed "15 of 18" mutation check did not include this mutant |

Non-blocking: plan section 14.5 says "both" commits, but at the final revision three must be reverted (the documented command stops on a conflict); the build report header still shows the 2026-10-09 base; no CI run on `97ab879f` yet; a type-malformed registry raises an uncaught TypeError (still a non-zero exit).

## Final-revision review for EG23 (second) (2026-10-11)

| Field | Value |
| --- | --- |
| Reviewer | Fresh review agent, clean context, read-only, own git clone. Same model (Claude Opus) as the author of the last commits; separate session |
| Revision reviewed | `0c635620c03fe1479d2da7edcd909ac00a2b09cf` (tree `2f019a6d12ddc89455a2bb5535c12535bf7e33ec`) |
| Verdict | **PASS**: no blocking findings |

Both findings of the previous review are fixed: the PR description matches plan 0.7 and passes the contract lint (B1), and `test_withdrawn_or_deferred_unit_keeps_its_decision_state` kills all three INV3 mutants (B2). Held: 60 tests and the validator pass; the dashboard regenerates byte-identically; counts, states, the EC1 blob and all 22 anchor hashes match; all 42 test names cited for EG1-EG22 exist and test what their rows claim; CI runs as recorded, including run 38131153961 on the head (success); rollback `git revert --no-edit bc84c05f..HEAD` gives the base tree; 42 mutants, 33 killed, 9 survivors redundant or edge cases.

Non-blocking, all handled in the closure commit: stale build-report lines (now corrected); the head-revision rollback run was not recorded in the evidence file (recorded in `closure.md`); the evidence file's tested-inputs table lists the test-file blob from `b6b7951a` (noted below the table); a quoted unit id crashes the validator with a traceback (fails closed; listed in `closure.md` limitations).

PR #597 was merged by the owner on 2026-10-11T10:59:23Z as `2880e435`. Closure record: `closure.md`.
