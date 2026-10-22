# Capability Specification Plan CS-1b (lean)

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 1.3.6 closes T-3, T-6, T-7 and T-8 of the security pass on revision 1.3.5 (record commit `17399461`, branch `cs1b-sec-pass-rev135`), and T-9 of the same record as a nearby fix; the change list after this table maps each one; it records decisions D-25 to D-30 as proposals and amends D-10, D-18, D-19, D-22 and D-23; revision 1.3.5 closes the findings that revision 1.3.4 left open in the security pass on it (record `docs/evidence/capability-spec-cs1b/plan-security-pass-rev134-2026-10-22.md`, commit `5b919596`, branch `cs1b-sec-pass-rev134`): S7-6 and S7-7 of the revision 1.3.2 pass, and T-1, T-2, T-3 and T-5; the change list after this table maps each one, and records decisions D-18 to D-24 as proposals; revision 1.3.4 applied S7-1 to S7-9 of the revision 1.3.2 pass (record `docs/evidence/capability-spec-cs1b/plan-security-pass-rev132-2026-10-22.md`, commit `f972c540`, branch `cs1b-sec-pass-rev132`) and records decisions D-11 to D-17 as proposals; revision 1.3.3 records decisions D-1 to D-10 and applies the planner fixes of the open list (items 11 to 16) on top of revision 1.3.2, which applied findings N-1 to N-3 of the revision 1.3.1 security pass (commit `2515c789`, branch `cs1b-sec-pass-rev131`) to the C10 assertion, the OD-3 scope, D.CSB.1(a) and M0; revision 1.3.1 applied the findings of the revision 1.3.0 security pass (commit `cac1b88e`, branch `cs1b-sec-pass-rev130`) to D.CSB.1(a), the M1 wording and the hold order; revision 1.3.0 applied SR-1 and SR-2 of head `23a2af8a` to D.CSB.1(a) only; revision 1.2.0 applied the fix brief of Tier 2 pass 2, which returned REQUEST CHANGES at head `d6c66c96`; not reviewed again, not approved; nothing in it is built) |
| Plan ID and revision | `CAPABILITY-SPEC-CS1B-PLAN` revision `1.3.6` (revision 1.3.5 was head `c2836255`, plan blob `6062d310555e4f1e5450eec17d14653124c7ee4f`, reviewed by the security pass at commit `17399461` (REQUEST CHANGES; branch `cs1b-sec-pass-rev135`); revision 1.3.4 was head `aabe84c6`, plan blob `ce31fdc3dbd777139687158c8b78baacd0946f77`, reviewed by the security pass at commit `5b919596` (REQUEST CHANGES; branch `cs1b-sec-pass-rev134`); revision 1.3.3 was head `8199944d`, plan blob `fe0afcaea710b852c8c29676e0c2413ce593c84e`, reviewed by the security pass at commit `633c3d2e` (branch `cs1b-sec-pass-rev133`); revision 1.3.2 was head `93ac761d`, plan blob `1ced3cbf4e853b11a16a0a46e36061b39b6ff94f`, reviewed by the security pass at commit `f972c540` (REQUEST CHANGES; branch `cs1b-sec-pass-rev132`); revision 1.3.1 was head `d39ae395`, plan blob `2ea200f15efea2377e59dccbe3dd529240164426`, reviewed by the security pass at commit `2515c789` (REQUEST CHANGES; branch `cs1b-sec-pass-rev131`); revision 1.3.0 was head `44267688`, plan blob `59d07bf5d62ae275d71c54dda8797d4b6a4e2d93`, reviewed by the security pass at commit `cac1b88e`; revision 1.2.0 was head `23a2af8a`, plan blob `e0aed3f82ab1519b811dff819d740648a8de94ec`, reviewed by the security pass record `docs/evidence/capability-spec-cs1b/plan-security-pass-2026-10-22.md`; revision 1.1.0 was head `d6c66c96`, plan blob `8820cd21cbb20125b613c3a72e4d5aa187dd4593`, reviewed by Tier 2 pass 2; revision 1.0.0 was head `f810a00c`, plan blob `b320ee5825b8264e8dac101f0e5fa15aaebbba5a`; revision 1.1.0 adds deliverable D.CSB.0 under row O105) |
| Standard version | `VERIDEX-PLAN-STANDARD` 5.0.0 (`ACTIVE`, ledger row O90) |
| Owner / approver | Platform Architecture / repository owner. Approval is the owner's merge of this plan's pull request after the independent reviews in the Review Manifest (Section 16), under `AGENTS.md` 2.1 "Plan approvals and review counts"; the accepted risk OD-1, the exception OD-2 and the hold OD-3 bind only through ledger rows the owner merges |
| Created / revised | 2026-10-21 / 2026-10-22 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Decisions / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (O90, O99, O100, O101, O102, O104, O105); parent: [`CAPABILITY-SPEC-METHOD-PLAN` revision 2.3.2](https://github.com/veridexaicom-source/Veridex-Platform/blob/272cec4fa403e165dff04ed440809deee10f7184/docs/capability-specification-method-plan.md) (commit `272cec4f`, split by row O101); D1 pass 5 record `docs/evidence/capability-spec-cs1/eg1-method-review-pass5-2026-10-21.md` (branch `docs/cs1-d1-method`, commit `753e22e1`); Tier 2 pass 1 record `docs/evidence/capability-spec-cs1b/plan-review-tier2-1-2026-10-21.md`; Tier 2 pass 2 record `docs/evidence/capability-spec-cs1b/plan-review-tier2-2-2026-10-22.md`; registry: [`capability-spec-cs1b-plan-id-registry.yaml`](capability-spec-cs1b-plan-id-registry.yaml) |
| Change list (revisions 1.3.4, 1.3.5 and 1.3.6) | The paragraphs "Change list, revision 1.3.4", "Change list, revision 1.3.5" and "Change list, revision 1.3.6" below this table map each finding to the sections changed: S7-1 to S7-9 of the revision 1.3.2 pass, S7-6, S7-7, T-1, T-2, T-3 and T-5 of the revision 1.3.4 pass, and T-3, T-6, T-7, T-8 and T-9 of the revision 1.3.5 pass |
| Supersedes | CS-1b as defined by row O101 item (1): deliverables D3, D4, D5, D7, D8, properties P1 to P15 and owner decisions OD-1 to OD-5 of revision 2.3.2. Those are replaced, not built. The registered identifiers `D.CS.3` to `D.CS.8` and `EG.CS.3` to `EG.CS.8` stay registered and are never reused |

Planner role: planning agent. Provenance: revision 1.0.0 drafted by Claude
Code (Sonnet 5.5) and corrected in the same session by Claude Code (Opus 5.5)
after a planner self-check against `origin/main`; that self-check is not an
independent review. Revision 1.1.0 applies the Tier 2 pass 1 fix brief (items
T2-1 to T2-27) in a planner session (Claude Code, claude-haiku-5-5). That session
is not the reviewer and reviewed nothing. Revision 1.2.0 applies the Tier 2 pass 2 fix brief (findings P2-1 to P2-29) in a planner session (Claude Code, claude-haiku-5-5); that session reviewed nothing. Revision 1.3.0 changes only D.CSB.1(a) and the text that restates it, to answer the security pass record of head `23a2af8a` (findings SR-1 and SR-2). It was written in a planner session (Claude Code, claude-haiku-5-5), which also wrote that security record; that session is not a fresh reviewer for revision 1.3.0 and must not perform the next security pass. Revision 1.3.1 applies findings F-1, F-2, F-3, F-5, F-8 and F-13 and the E2 variants of the revision 1.3.0 security pass (commit `cac1b88e`, branch `cs1b-sec-pass-rev130`), in a planner session (Claude Code, claude-haiku-5-5). That session wrote revision 1.3.1 and is not a fresh reviewer for it. Findings F-4, F-6, F-7, F-9, F-10, F-11 and F-12 of that record, and the owner items, are not changed by revision 1.3.1; revision 1.3.3 records their decisions (D-1 to D-10 below). Revision 1.3.2 applies findings N-1 to N-3 of the revision 1.3.1 security pass (commit `2515c789`, branch `cs1b-sec-pass-rev131`), in a planner session (Claude Code, claude-haiku-5-5), which is not a fresh reviewer for it. Revision 1.3.3 applies the fixes N-4 to N-7 and the decisions of the revision 1.3.1 open list (D-1 to D-10, Section 2) and does not itself approve any of them. Revision 1.3.4 applies findings S7-1 to S7-9 of the security pass on revision 1.3.2 (record commit `f972c540`, branch `cs1b-sec-pass-rev132`) and records decisions D-11 to D-17 (Section 2). It was written in a planner session (Claude Code, claude-haiku-5-5), which did not read the security record of revision 1.3.3 and is not a fresh reviewer for revision 1.3.4. Revision 1.3.5 applies the open findings of the security pass on revision 1.3.4 (record commit `5b919596`, branch `cs1b-sec-pass-rev134`) and records decisions D-18 to D-24. It was written in a planner session (Claude Code, claude-haiku-5-5), which read that record and checked each claim in it against `origin/main` and the plan text; it is not a fresh reviewer for revision 1.3.5. Revision 1.3.6 applies the open findings T-3, T-6, T-7 and T-8, and T-9 as a nearby fix, of the security pass on revision 1.3.5 (record commit `17399461`, branch `cs1b-sec-pass-rev135`), and records decisions D-25 to D-30. It was written in a planner session (Claude Code, claude-haiku-5-5), which read that record and checked its claims with scratch scans of `origin/main`; it is not a fresh reviewer for revision 1.3.6. Approving this plan authorizes the build
of its deliverables only. Every action that `AGENTS.md` Sections 4, 9, 12 and 15
reserve for the owner still needs the owner's authorization in the session.

**Change list, revision 1.3.4 (findings S7-1 to S7-9 of the security pass on revision 1.3.2).** Each entry gives the finding, whether revision 1.3.3 already closed it (checked against the diff of revision 1.3.3 from `93ac761d`, not against its review record), and what revision 1.3.4 changes. Section numbers are those of this plan. Decisions D-11 to D-17 are in Section 2.

- **S7-1** (`ansible/requirements-python.txt` and the yamllint install). Not closed by 1.3.3: D-5 refused only the two plan files and recorded the Ansible and yamllint installs as a residual. Revision 1.3.4 changes Section 3.1 (a) so the refusal also reads `ansible/requirements-python.txt`, with the same checks, and places it before every `pip` call of the job (D-11). Section 13 tests it with E2 variants 37 to 40 and E9. The yamllint install names no file and runs after the refusal, so it stays unpinned; that residual is narrowed in Section 15.
- **S7-2** (`python3` lint steps without `-I`). Partly closed by 1.3.3: D-9 adds `-I` to the plan steps (Section 3.1 (d)), but its clause that a step which cannot run under `-I` is "reported, not left unchanged" leaves a step unisolated, and the change sits in D.CSB.1, not D.CSB.2. Revision 1.3.4 puts the five lint steps that enforce D.CSB.2 under `-I` as Section 3.1 D.CSB.2 item (e), with no exception (D-12), and adds hunk class H8 to EG.CSB.2.
- **S7-3** (C10 blind to a `yaml` loaded earlier, and to `tests/__init__.py`, `conftest.py` and `meta_path` hooks). Not closed by 1.3.3. Revision 1.3.4 makes C10 fail when `yaml` is already in `sys.modules` (Section 8.3), and makes the test step refuse tracked `conftest.py` files and `tests/**/__init__.py` files before pytest starts (Section 3.1 (b0); D-13). Section 13 tests it with E4, E5 and E7.
- **S7-4** (C10 guards `yaml` only; a module in `tests/` can shadow another module). Not closed by 1.3.3. Revision 1.3.4 states the limited claim in Sections 3.1 (b), 8.3 and 11, and runs pytest with `--import-mode=importlib` and `--noconftest` (D-13). Section 13 tests it with E6.
- **S7-5** (OD-3 scope and classifier patterns). Not closed by 1.3.3: `.pytest.ini` is still missing from the OD-3 scope, and no classifier pattern is written in both forms. Revision 1.3.4 adds `.pytest.ini`, the other configuration and site files, and `scripts/requirements-lint.txt` (the file that installs the `yaml` the test loads) to the OD-3 scope (Section 2) and to the classifier (Section 3.1 (c)), with both pattern forms (D-14). Section 13 tests it with E8 and E10.
- **S7-6** (packet detection and CI selection). Not closed by 1.3.3: M0 still depends on the exact text of a key row, and the CI selection still lists `docs/*.md` and `docs/**/*.md` only. Revision 1.3.4 rewrites M0 and M1 (Section 8.3; normalised key, sixteen headings in any spelling, any location, `*.md` and `*.markdown` in any letter case), changes the selection in Section 3.1 (D.CSB.2) to `--no-renames` with case-insensitive pathspecs, and adds cases P1 to P9 to EG.CSB.2 (D-15).
- **S7-7** (M3 for a changed packet that cites a transition row). Closed in text by 1.3.3 (D-3): such a packet must pass M3, and the citation must name a row of the gate ledger that contains the packet path. One gap remained: 1.3.3 reads the ledger in the working tree, so the same pull request can add the row it cites. Revision 1.3.4 reads the ledger at the base commit (Section 8.3, M2; D-16). EG.CSB.2 cases C-a to C-e test it.
- **S7-8** (refusal shape: unconditional, quoted here-document, regular files). Closed by 1.3.3: Section 3.1 (a) says the step is unconditional, uses a quoted here-document and checks each path with `os.lstat` and `stat.S_ISREG` before reading it (its N-5 text). Revision 1.3.4 keeps that text and applies it to all three files.
- **S7-9** (pip version). Not closed by 1.3.3: it records the job's pip version in the evidence file and asserts nothing. Revision 1.3.4 adds check (a0), which fails the refusal unless `pip.__version__` is in the tested set (D-17). Section 13 tests it with E2 variant 41.

**Change list, revision 1.3.5 (open findings of the security pass on revision 1.3.4, record commit `5b919596`, branch `cs1b-sec-pass-rev134`).** That record closed S7-1 to S7-5, S7-8 and S7-9 as written, and this revision keeps those rows of the 1.3.4 list. The entries below are the open findings. Each was checked against `origin/main` (`a3152b4a`), not taken from the record.

- **S7-6** (packet detection and CI selection). Open, and worse than the 1.3.4 text said: the step "Validate changed plans and phases" runs only when the `plan` class is set, and `classify-ci-changes.sh` sets that class only for `docs/*.md` and `docs/**/*.md`, so a packet at `plans/d.md`, `docs/plans/b.MD` or `docs/plans/e.markdown` is never linted. Revision 1.3.5 sets the class for every changed `*.md` or `*.markdown` in any letter case, at any path (Section 3.1 (c2); D-18). The key had three evasions: a tag inside the key, a comment inside the key, and a bullet line without a pipe. Revision 1.3.5 removes tags and comments before the key is read, and reads the key at the start of any line, not only in a pipe row (Section 8.3, M0 and M1; D-19). Cases: EG.CSB.2 P1 to P3c and P10.
- **S7-7** (citation read at the base). Open: the lint step never passed the base commit to the script, so the base-reading rule had no input. Revision 1.3.5 passes `--base "$base"` to both packet-lint invocations (Section 3.1 item (e)), makes a citation check without a base fail closed, and matches the packet path as a whole token (Section 8.3, M2; D-20). Cases: EG.CSB.2 C-f and C-g.
- **T-1** (line 217 runs `python3 -m pip` without `-I`, so a `pip/` package at the root is imported). Revision 1.3.5 runs that line as `python3 -I -m pip` and names it in Section 3.1 (d) and in E9 (D-21). Case E11.
- **T-2** (code that runs earlier in the job can replace `yaml` in site-packages, and C10 accepts the replacement). Revision 1.3.5 states this residual in Sections 9, 11 and 15, with the OD-3 owner merge as its control, and records the follow-up with its trigger (D-22). Whether the runner's user can write to site-packages is ASSUMED, not verified.
- **T-3** (bare `pip`, and the wording "the first `pip` call"). Revision 1.3.5 makes (a0) also check that bare `pip` reports the version that `python3 -I -m pip` reports (D-23), and says "the first `pip install`", because the cache query of `actions/setup-python` installs nothing. Case E12.
- **T-5** (sibling imports). Revision 1.3.5 requires any such path to be appended with `sys.path.append`, never prepended (Section 3.1 (e); D-24). Case E13.
- **S7-5 condition.** E10 now covers every pattern of Section 3.1 (c) in both forms, one scratch commit per form (Section 13).

**Change list, revision 1.3.6 (open findings of the security pass on revision 1.3.5, record commit `17399461`, branch `cs1b-sec-pass-rev135`).** That record passed S7-6, S7-7, T-1 and T-5, and passed T-2 as a residual that the owner must accept; this revision keeps T-2 as a residual and does not mark it closed. The entries below are the other findings. Each was checked by the planner against `origin/main` (`a3152b4a`) with scratch scans, which are not evidence.

- **T-3** (the bare-`pip` check accepted a different `pip` with the same version). Fixed: check (a0) compares the installation (the directory of `shutil.which("pip")` against `sys.executable`, and the whole `pip --version` line), not the version alone (D-29; replaces the version-only check of D-23); E12 has three runs, including the same-line fake in another directory. The residual names `PATH`, `GITHUB_PATH` and `GITHUB_ENV` (D-22).
- **T-6** (packet key detection leaves five forms unchecked: a version row outside the first cell, fullwidth and Cyrillic or Greek letters, an indented fence closer, a comment inside a code span). Fixed: M0 (A) reads every cell of every line of the raw text, with NFKC and a fixed `CONFUSABLES` table (D-25; Section 8.3 M0 and M1); fences are removed by the CommonMark rule and comments outside code spans, for counting only (D-26); M3 uses the same heading pattern as M0 (B) (T-8, fix 5). Cases P11 to P15. The residual that a sentence beginning "Standard version" is a packet line is in Section 15.
- **T-7** (type changes to symbolic links are not selected; `.txt` and `.rst` packets are outside the rule). Fixed: the selection uses `--diff-filter=ACMT`; the classifier and the selection cover `.md`, `.markdown`, `.txt` and `.rst` at any path (D-28; amends D-18); M0 refuses a packet path that is not a regular file with `PACKET_NOT_REGULAR`. Case P16. Packets in other formats stay a residual for the owner's decision on the standard (Section 15).
- **T-8** (`AGENTS.md` has seventeen numbered headings and no key, and rule (B) made it a packet). Fixed: rule (B) applies only to files under `docs/` (D-27). A baseline case B0 runs M0 over the tracked files at the D.CSB.2 base and records each file that it newly matches, for the owner to accept (Section 13).
- **T-9** (the regular-file check of (b0) does not see a symbolic link in a parent directory; UNCONFIRMED in the record). Fixed as a nearby change: (b0) walks each path component with `os.lstat` (D-30). The owner may decline it.
- **Also (owner items of the record, stated here, not decided):** the active version is the constant `ACTIVE_STANDARD_VERSION` of `scripts/lint-plan-template.py`, which the owner's merge of the D.CSB.2 change sets (M2; open item 6); D-10 now names the classifier, which a pull request's own run uses (open item 3); the packet-format decision of D-28 and the newly matched files of B0 are residuals for the owner (open items 4 and 2). The CODEOWNERS position for the OD-3 scope (open item 5) is not changed by this revision and is still an owner item.

**Why this plan is shorter than revision 2.3.2.** Row O101 split revision 2.3.2
because the last Tier 2 and security passes left material findings, all in the
tools and CI work (P1 to P15, D3 to D5). Those findings guard a validator, a
selector and hardened CI steps that exist only to check and rank the catalog.
This plan keeps the goal, that every plan carries a capability list drawn from
one catalog, and drops the machinery: no new validator script, no selector, no
CI isolation steps, no `.github/` change beyond the steps of D.CSB.1, and no
pilot gate. The list is filled by hand and reviewed by a person. A selector is a
deferred plan with a trigger (Section 15). Revision 1.1.0 adds the capability
specification method as D.CSB.0 because row O105 places the method inside this
packet; it is the one deliverable that is written once and is not hand-filled
per unit.

Material claim labels (inspection of `origin/main` at `1ad3d260` and of this
branch at `f810a00c`, 2026-10-22; base re-checked for revision 1.2.0: `origin/main` is at `a3152b4a`, and `git diff --stat 1ad3d260 a3152b4a` over the files these labels cite changes one line, in `docs/evidence/gate-ledger.md`):

- **VERIFIED:** standard 5.0.0 Section 2 step 2 (Expand) requires a "capability
  list". No section, template field or validator defines its content.
- **VERIFIED:** `docs/build-workflow.md` Preflight has eight steps and none
  concerns capabilities. Its Closed-loop section only says to report the six
  maturity states per capability.
- **VERIFIED:** `docs/templates/plan-and-closure-template-v5.md` has the Section
  7 Capability Maturity table and no capability-list or map section.
- **VERIFIED:** row O101 splits revision 2.3.2: CS-1a (D1 method, D2 catalog)
  is approved for build; CS-1b is to be planned again with fresh builder and
  review counts "at its own tier"; every open finding of passes 11 and 12
  (R6-1 to R6-9, SEC6-1 to SEC6-3) is carried.
- **VERIFIED:** row O104 stopped D1 for good after its pass 5 FAIL (F-32 and F-33
  open; record `docs/evidence/capability-spec-cs1/eg1-method-review-pass5-2026-10-21.md`
  on `docs/cs1-d1-method` at `753e22e1`). Pull request #716 is an open draft and
  is not merged (`gh pr view 716`, 2026-10-22). D1 is not a precondition of this
  plan (Section 2).
- **VERIFIED:** row O105 (merged on `origin/main` in pull request #724) places the
  method inside this packet and sets the order: method, then the CS-1a D2
  catalog, then D.CSB.1, then D.CSB.2.
- **VERIFIED:** `docs/capabilities/` is absent on this branch, so D2 has not
  started.
- **VERIFIED:** `docs/verification/units.yaml` has 102 `state` fields: 80
  `NOT_STARTED`, 10 `CLOSED`, 2 `IN_PROGRESS`, 2 `DEFERRED`, 7 `WITHDRAWN` and 1
  `BLOCKED`.
- **VERIFIED:** `.github/workflows/ci.yml` (`Fast validations` job) names
  every test file it runs; no step collects `tests/` as a whole. The plan
  tests run in "Unit-test the plan linters and ingestion contracts" only when
  `.github/scripts/classify-ci-changes.sh` sets the `plan` class, and that
  classifier matches `docs/**/*.md` but not `docs/capabilities/*.yaml` or
  `docs/verification/units.yaml`. A new test therefore runs only after a
  `.github/` change (D.CSB.1).
- **VERIFIED:** `scripts/requirements-lint.txt` (PyYAML, jsonschema) is
  installed unconditionally by the step "Install pinned lint dependencies" at the
  start of the job, before the plan steps, without a hash pin. This is the install
  path that SEC6-1 describes.
- **VERIFIED:** standard Section 2 step 2 has Expand create or refresh the
  packet, and `docs/build-workflow.md` Preflight steps 3 and 4 require an
  approved packet revision and say a packet change invalidates the build input.
  So the map is filled during planning Expand, never during a build invocation.
- **VERIFIED:** `scripts/validate-plan-standard-v5.py` is the activation
  bundle validator: it pins the standard, the archive, the template and the
  profile by SHA-256, and checks required snippets (version, archive path,
  activation row text) and the sixteen packet headings of the template. It
  does not read individual plans. The per-plan check is
  `scripts/lint-plan-template.py`, which CI runs on every changed `docs/*.md`
  and `docs/**/*.md` and, with `--require-canonical`, on every added one; it
  detects the `| Standard version |` field but does not read its value today.
- **VERIFIED:** `scripts/lint-plan-template.py` lists one archived standard in
  `ARCHIVED_STANDARDS` (4.0.0, exact path). The 5.0.0 archive is not yet in
  that list, so it would fail `--require-canonical` at its planned path.
- **VERIFIED:** the step "Validate Standard 5.0.0 activation bundle" in
  `.github/workflows/ci.yml` (line 225) carries the version in its label. D.CSB.2
  changes that label, so `ci.yml` does change in D.CSB.2 (owner-merged).
- **UNKNOWN:** the exact edits that `check-build-phase-adapters.py`, the contract
  manifest and `scripts/check-agent-contract.py` need for 6.0.0. D.CSB.2's first
  step is to read them and to confirm the file set of Section 3.1.

---

## 1. Objective

Every new or materially revised plan packet carries a Capability and Function
Map: the functions the unit owns, drawn from one catalog, each marked ready or
blocked with a reason. The catalog is checked by a test in the required `Fast
validations` job. The capability specification method, which says how catalog
entries and the map are written, is built first (D.CSB.0). The standard, the
template and the build workflow each name the map in one place, and a packet
without it (Section 8.3, rule M0) fails a structural check. Nobody runs a tool to produce the map; the
planner fills it by hand, before plan review and approval, against a recorded
repository revision. The plan reviewer reconstructs it, as a duty the map
requirement states. A later Builder only confirms it is present and rechecks
current dependency closure.

## 2. Preconditions and Dependencies

- **Build order (row O105).** The four deliverables build in this order, and each
  starts only after the one before it has merged with its Exit Gates passed:
  (1) D.CSB.0, the capability specification method; (2) the CS-1a D2 catalog
  (schema and seed; its Exit Gate is CS-1a EG2 of the parent plan; required
  maturity Coded); (3) D.CSB.1; (4) D.CSB.2. Row O105 decides placement and
  order only. It approves no revision, no deliverable, no maturity state and no
  tier change, and it accepts no finding. OD-1 to OD-3 do not block D2, which O101 item (2) approves for build; OD-3 controls only who merges D2's pull request.
- **CS-1a D1 is not a precondition.** Row O104 stopped D1 for good after its pass
  5 FAIL, and rows O104 and O105 leave D1 unmerged. D.CSB.0 starts from the D1
  text only as an input (Section 3.1); it does not build on D1 as merged work.
  Row O104 item (4) is confirmed by O105, not superseded. Pull request #716 stays
  an open draft and is not a dependency of anything in this plan.
- **Owner approval** of this plan: the owner merges this plan's pull request
  after its reviews (`AGENTS.md` 2.1 needs no ledger row for a plan approval).
  OD-1 (an accepted risk) and OD-2 (an exception) need ledger rows, and OD-3
  needs a ledger row too (Owner decisions below). Row O100 acknowledges only
  the findings of passes 1 to 12 of revision 2.3.2. Nothing yet acknowledges the findings of this packet's passes 1 and 2, or accepts its carried material findings; those are owner items (Owner items below), not decided here.
- **Owner answers (chat, 2026-10-21; bind only when the rows merge).** The owner
  accepted OD-1, OD-2 and OD-3 as written in revision 1.0.0. Revisions 1.1.0
  and 1.2.0 change the text of OD-2 and OD-3 (Owner decisions below), so the
  owner confirms the current text before its row is merged. Rows bind only when the
  owner merges them.
- **CI wiring needs the owner.** D.CSB.1 changes `.github/` (Section 3.1). Every
  push of that branch needs the owner's authorization in the session (`AGENTS.md`
  Section 12), and the owner merges it (`AGENTS.md` "Agent Merges During App
  Build").
- Owner decisions (none blocks D2, which O101 item (2) approves for build):
  - **OD-1, operational risk of an unchecked map (needed before D.CSB.2 merges).** Finding: no
    tool checks that a map is right, only that its heading, placement and columns
    exist, so a wrong but well-formed map can pass every check. Scope: all
    packets created after the 6.0.0 activation. Owner: repository owner. Expiry:
    2027-01-31. Compensating control: the independent plan reviewer reconstructs
    the map at every packet review, a duty stated in the map requirement (D.CSB.2,
    traced in EG.CSB.2), and EG.CSB.3. Closure condition: the selector plan of
    Section 15 merges, or the owner extends the expiry in a new row.
  - **OD-2, temporary Section 8 and Section 12 item 3 exception (needed before D.CSB.2 merges).**
    Standard Section 8 requires every deterministic rule to be machine-enforced
    before a version is active; the derivation of READY and BLOCKED is
    deterministic, and this plan does not enforce it. The heading, placement and
    column checks are structural presence only and are not presented as
    compliance with semantic enforcement. Reason: a content check needs the real
    catalog and a selector designed against real use (Section 15); building it
    now would add a validator this plan removes from scope. Scope: map rows and the
    READY/BLOCKED derivation only. Gates touched: none. Field-level structure is
    not excepted: the heading, its placement, the header row and the
    reason pattern stay machine-enforced (Section 8.3). Compensating controls:
    independent reconstruction at plan review (a duty of the map requirement),
    and EG.CSB.3. Expiry: 2027-01-31. Closure: selector or content validation is
    activated, or a new binding decision extends or replaces the exception. The
    exception binds through its ledger row (the draft row below), which the owner merges before D.CSB.2 merges; the 6.0.0 activation row cites that row (standard Section 8: only the
    owner approves an exception, with scope, reason, expiry, gates, decision and
    closure event).
    *Draft decision row (not binding until its ledger pull request merges; the
    ID is the next free number at merge):*

    | ID | Date | Decision | Why and rollback | Decided by |
    | --- | --- | --- | --- | --- |
    | `O<next>` | the merge date | Exception to standard 5.0.0 Section 8 for the map content (OD-2 of `CAPABILITY-SPEC-CS1B-PLAN` revision 1.2.0): the READY/BLOCKED derivation of a Capability and Function Map is not machine-enforced until the expiry or closure below. Scope: map rows and that derivation only. Gates touched: none. Heading, placement, header row and N/A reason stay machine-enforced. Expiry 2027-01-31. Closure: selector or content validation active, or a later binding row extends or replaces this one. | Reason: the content check needs the catalog and a selector designed against real use. Compensating controls: plan-review reconstruction (a duty of the map requirement) and EG.CSB.3. **Rollback:** supersede this row by a later row; do not edit it. | The repository owner, by merging the pull request that adds this row (link to be added at merge); the owner's chat answer of 2026-10-21 to revision 1.0.0, to be confirmed for this text. |

  - **OD-3, catalog change hold (continues the owner-merge hold of row O101 item
    (3) for every pull request that changes `docs/capabilities/` or
    `tests/test_capability_catalog.py`).** Finding: an agent can merge a catalog
    change together with the test that checks it (Section 15). Scope: every pull
    request that changes `docs/capabilities/`, `tests/test_capability_catalog.py`, or a file that can change how pytest or the interpreter loads that test: `tests/*.py` and `tests/**/*.py`, `conftest.py` and `*/conftest.py`, `pytest.ini` and `*/pytest.ini`, `.pytest.ini` and `*/.pytest.ini`, `pyproject.toml` and `*/pyproject.toml`, `setup.cfg` and `*/setup.cfg`, `tox.ini` and `*/tox.ini`, `*.pth` and `*/*.pth`, `sitecustomize.py` and `*/sitecustomize.py`, `usercustomize.py` and `*/usercustomize.py`, `scripts/requirements-plan-tests.txt`, and `scripts/requirements-lint.txt` (the file that installs the `yaml` the test loads; D-14); `docs/verification/units.yaml` and `docs/evidence/unit-*/closure*.md` (decisions D-1 and D-2 of revision 1.3.3, which bind when the owner merges this row). Each pattern is listed in both forms, so that a file directly under a directory and a file in a subdirectory are both held.
    Compensating control: the owner merges those pull requests. Until a new binding
    row replaces it, O101 item (3) stays in force: no agent merges such a pull
    request under `AGENTS.md` "Agent Merges During App Build". The OD-3 row, once
    merged, supersedes O101 item (3) for these pull requests and continues its hold
    past that item's end condition. The hold stays in force after D.CSB.1 adds its
    CI step, because the test checks form, not whether a change is authorized.
    D.CSB.1 is owner-merged anyway because it touches `.github/`. OD-3 binds no later than the D.CSB.1 merge: its ledger row merges before or with D.CSB.1, so the end condition of O101 item (3) is never read as met while D.CSB.1 is in place. Expiry:
    2027-01-31. Gates touched: none. Closure: the selector plan merges, or
    code-owner review is turned on for `docs/capabilities/`, or a later binding
    row extends or replaces OD-3.

**Decisions recorded in revision 1.3.3 (proposals; none binds until the owner merges its row).** Each entry gives the option chosen, the option not taken, and the reason.
- **D-1, OD-3 scope (N-1, O-1).** Chosen: keep the wider hold inside OD-3, with the path list in its Scope. Not taken: a separate row, which is unnecessary while OD-3 is unmerged. Reason: the catalog test is trustworthy only if the files that load it are held.
- **D-2, closure hold (F-6, O-2).** Chosen: the OD-3 scope includes `docs/verification/units.yaml` and `docs/evidence/unit-*/closure*.md`. Not taken: an acceptance row. Reason: Preflight and the map both read the closure file, so only the hold keeps a forged closure out. Cost: owner review of routine state edits.
- **D-3, citation rule (F-7, O-3).** Chosen: a citation must match `O` and one to three digits, name an existing row of `docs/evidence/gate-ledger.md`, and that row must contain the packet path; M3 also applies to a changed packet that cites a transition row. Not taken: accepting any citation, or removing the citation exemption outright. Reason: standard Section 12 requires the map for materially revised packets, and a citation alone must not exempt one.
- **D-4, archive pins (F-10, O-4).** Chosen: keep the 4.0.0 SHA-256 pin and add the 5.0.0 SHA-256 pin, as a path-to-hash map. Not taken: dropping the 4.0.0 pin. Reason: archived standards are immutable by plan rule, and the cost is one line.
- **D-5, installs outside the refusal (F-11, SR-8, O-5).** Chosen: state that the refusal covers the two named files only, and record the `yamllint` and Ansible installs (CI lines 162 and 167) as a follow-up owner row. Not taken: extending the refusal now, or pinning `yamllint` now. Reason: the job has a read-only token and no secret, and already runs PR-controlled Python, so the residual is small; the defect was the plan's wording.
- **D-6, package names (SR-3, O-6).** Chosen: accept as a residual with an acceptance row, expiry 2027-01-31. Not taken: an expected-name list in a protected file. Reason: requirement changes already go to the owner under CODEOWNERS, and an expected list adds a second file to every version bump.
- **D-7, hold enforcement (O-2 of the revision 1.3.1 record).** Chosen: accept the text hold and record it as a residual (Section 15). Not taken: code-owner review on `main`. Reason: it changes merge rules for every CODEOWNERS path, not only the hold. Revisit with the selector plan.
- **D-8, M0 (N-3, O-8).** Chosen: M0 replaces the `is_plan()` location and name exclusions; only exact paths stay excluded. Not taken: keeping the exclusions. Reason: the plan's own M0 text says the name plays no part.
- **D-9, existing plan steps (SR-7, O-7).** Chosen: add `-I` to the existing plan steps of `ci.yml` before D.CSB.2 merges (Section 3.1 D.CSB.1(d)). Not taken: deferring. Reason: a one-line change per step, and N-1 shows the shadow path.
- **D-10, workflow edits (O-10).** Chosen: rely on the owner merging `.github/` changes, as `AGENTS.md` requires, and record that the refusal does not protect a pull request that edits `ci.yml`. Not taken: code-owner review on `.github/workflows/`. Reason: it matches the existing rule and adds no branch-protection change. The same holds for the classifier `classify-ci-changes.sh`, which the pull request's own run uses; D-18 and D-28 change that file, so the owner's merge of `.github/` changes is the control for it too (open item 3 of the record of revision 1.3.5).

**Decisions recorded in revision 1.3.4 (proposals; none binds until the owner merges its row).** Each entry gives the option chosen, the option not taken, and the reason. They answer findings S7-1 to S7-9 and are listed in the change list above. D-11 replaces the Ansible part of D-5.
- **D-11, refusal scope and placement (S7-1).** Chosen: the refusal reads three files, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` and `ansible/requirements-python.txt`, and runs before the first `pip` call of the job, so every later `pip` call is behind it. The yamllint install names no file, runs after the refusal and stays unpinned; that is a residual in Section 15. Not taken: keeping the residual that D-5 proposed for the Ansible file, which the finding rejects because the Ansible install is the install path the plan closes; and pinning yamllint now, because this planning session cannot verify a yamllint version (ASSUMED) and a pin is a separate `.github/` change. Reason: the Ansible file goes through the same pip as the lint file, so a file the refusal does not read is an open path. The three files pass the form rule in the planner's own check of their 1.3.3 blobs (a scratch check, not an evidence record).
- **D-12, `-I` for the steps that enforce D.CSB.2 (S7-2).** Chosen: the five command lines at CI lines 231, 235, 246, 247 and 248 run under `python3 -I` as D.CSB.2 item (e), with no exception clause. The pytest step of D-9 (Section 3.1 (d)) gets the same rule. A step that cannot run under `-I` stops the change and is reported; the fix is an explicit import of the script's own directory inside that script, under review, never a dropped `-I`. Not taken: D-9's clause that such a step is "reported, not left unchanged", and deferring the five steps to T2-27. Reason: these steps decide whether the D.CSB.2 map rules run, and a `scripts/re.py` shadow makes them pass silently (attack A10 of the revision 1.3.2 record).
- **D-13, C10 and the loaders in the test scope (S7-3, S7-4).** Chosen: C10 first asserts that `yaml` is not in `sys.modules`; the test step refuses any tracked `conftest.py` at any depth and any `tests/**/__init__.py` before pytest starts; pytest runs with `--noconftest --import-mode=importlib -c <empty file> --rootdir .`; C10 is stated as a guard of `yaml` only. Not taken: copying the catalog files into a scratch tree, which adds moving parts to a test that reads repository paths; and refusing every `*.py` under `tests/`, which would stop nothing the step runs and would refuse the existing plan tests in the same job for no gain. Reason: `-c` makes pytest ignore every configuration file (A6); `--noconftest` and the refusal remove `conftest.py` (A2, A4, A5); the refusal removes `tests/__init__.py` (A3), which the flags alone do not stop; and `--import-mode=importlib` keeps `tests/` off `sys.path` (A7).
- **D-14, OD-3 scope and classifier forms (S7-5).** Chosen: the OD-3 scope and the classifier list each file in both pattern forms (for example `tests/*.py` and `tests/**/*.py`, and `conftest.py` and `*/conftest.py`), add `.pytest.ini`, the other configuration and site files, and `scripts/requirements-lint.txt`, and the builder runs one scratch commit per form (Section 13, E10). Not taken: holding the whole of `tests/`, which would send every test change to owner merge. Reason: what loads the catalog test is a set of named files, so the hold names them.
- **D-15, packet detection and CI selection (S7-6).** Chosen: M0 and M1 find the version row by its first cell, after HTML entities are decoded and every character that is not a letter or digit is removed, by containing `standardversion`; a file with sixteen headings that match `^#{1,6}\s*\d{1,2}\.?(\s|$)` outside fences and comments is also a packet; CI selects `*.md` and `*.markdown` in any letter case, anywhere in the repository, with `--no-renames`. Not taken: a lower heading threshold, or any numbered heading, which would make ordinary documents packets; and a file-name rule. Residual: a file with neither the key nor sixteen headings is not a packet (Section 15). Reason: each evasion in the finding is closed by a rule that does not depend on bold markers, tags, entities, letter case or location.
- **D-16, citation read at the base (S7-7).** Chosen: M2 reads `docs/evidence/gate-ledger.md` at the base commit of the diff, not in the working tree, so a row that the same change adds is not a citation; every changed packet that passes M2 is checked by M3. Not taken: reading the head ledger, which is the gap in the finding; and exempting cited packets from M3, which D-3 already rejects. Reason: the ledger is an ordinary file that the same pull request can edit.
- **D-17, pip version (S7-9).** Chosen: the refusal asserts `pip.__version__` is one of `24.0`, `25.0.1`, `25.2` or `25.3`, the versions on which the E2 corpus of the security pass was run; the builder records CI's pip version in `eg1-catalog-test.md`, and a pip outside the set fails the step closed until a recorded run adds it. Not taken: pinning pip, because installing pip from an index before the refusal is itself an unchecked install; and asserting nothing, which is the 1.3.3 wording. Reason: an assertion fails closed on drift and adds no install.

**Decisions recorded in revision 1.3.5 (proposals; none binds until the owner merges its row).** They answer the open findings of the revision 1.3.4 pass (change list above).
- **D-18, the classifier gate (S7-6; amended in revision 1.3.6 by D-28).** Chosen: `classify-ci-changes.sh` sets the `plan` class for every changed file whose lower-cased name ends in `.md`, `.markdown`, `.txt` or `.rst`, at any path (Section 3.1 (c2)). Not taken: adding paths or extensions one by one, which leaves the next location open. Cost: a document-only pull request runs the plan steps, which are short and already run for `docs/` changes. Reason: the packet lint is reachable only through this class, so the class has to cover every place and extension a packet can take.
- **D-19, the version key (S7-6; amended in revision 1.3.6 by D-25).** Chosen: the key is read at the start of a cell, in every cell of a line, and a line is a packet line when one of its cells carries it (Section 8.3, M0). Not taken: the key anywhere in a line. The planner's scratch scan of the tracked files at `origin/main` found the key at the start of a cell in 13 files and anywhere in a line in 20 files; the wider rule would also make records that quote the key mid-sentence into packets (a planner check, not evidence). Residual: a sentence that begins with "Standard version" is a packet line and fails closed (Section 15).
- **D-20, the base input (S7-7).** Chosen: both packet-lint invocations of item (e) pass `--base "$base"`, the variable the same run block sets at its first line. The script reads the citation's ledger row from that base and fails closed with `VERSION_CITATION_NO_BASE` when a citation has to be checked and no base is given. The citation is matched as a whole token: the path in the row must not be followed or preceded by a character that can continue a path. Not taken: reading the base from `HEAD^` inside the script, which is wrong for a pull request whose base is not its parent. Reason: the base is known to the job, so the script should receive it.
- **D-21, line 217 (T-1).** Chosen: the step "Install plan-test dependencies" runs `python3 -I -m pip install --disable-pip-version-check -r scripts/requirements-plan-tests.txt` (Section 3.1 (d)). Not taken: removing the install, which pytest needs. Reason: `python3 -m` without `-I` puts the working directory first, so a checkout package named `pip` would run in place of pip.
- **D-22, code that runs earlier can replace `yaml` (T-2).** Chosen: keep the catalog test and C10 as they are, and state the residual in Sections 9, 11 and 15: code that runs in this job before the plan tests (checkout scripts and the install steps) can change the Python environment, and C10 accepts a replaced `yaml` in site-packages. The control is the OD-3 owner merge of any pull request that changes the catalog or its test, because such a pull request also changes the catalog that the test checks. Follow-up with a trigger: a plan that runs the catalog test in a job before any checkout script, or in its own job with none (trigger: the first catalog change merged after 6.0.0, or a second residual of this kind). Not taken: moving the test now, which needs a job change in `.github/`, an owner decision. Reason: the owner-merge control already covers the change that would matter, and the residual is named. The residual also covers `PATH`, `GITHUB_PATH` and `GITHUB_ENV`, which an earlier step can change so that another `python3` or `pip` runs (T-3 of the record of revision 1.3.5).
- **D-23, bare `pip` and the first install (T-3).** Chosen: the first `pip install` of the job is the first install, because the cache query of `actions/setup-python` installs nothing. The bare-`pip` check is D-29. Not taken: rewriting CI lines 85, 162 and 167 to `python3 -I -m pip`, which changes more `.github/` than the finding needs. Reason: the refusal checks the interpreter that the install would use, as D-29 states.
- **D-24, sibling imports (T-5).** Chosen: a script that needs a sibling module from `scripts/` appends that directory to `sys.path` with `sys.path.append`, so the standard library is searched first. Not taken: `sys.path.insert`, which reopens attack A10. Reason: the standard library must always win over a file in `scripts/`. Case E13 checks that a sibling import works and that `scripts/re.py` is still not used.
- **D-25, detection on the raw text (T-6, fixes 1 to 3).** Chosen: M0 (A) reads every cell of every line of the raw text, keeping fences and comments, with NFKC, lower-case, the fixed `CONFUSABLES` table and removal of every character that is not an ASCII letter or digit; the key is found at the start of a cell. Not taken: the key anywhere in a line (20 files at `origin/main` against 13, see D-19); and a Markdown parser, which would add a pinned dependency. Reason: a key that renders in any column, or sits in a fence or comment that CommonMark does not close, must still be found. `CONFUSABLES` maps the Cyrillic and Greek lower-case letters that look like the ASCII letters of `standardversion`; the mapping is written in the validator and tested by P13.
- **D-26, fences and comments for counting (T-6, fixes 3 and 5).** Chosen: a fenced block opens with three or more backticks or tildes after at most three spaces, closes with a fence of at least the same length and character after at most three spaces and with no info string, and runs to the end of the file if it is not closed; an HTML comment is removed only outside code spans and fenced blocks, where a code span is a backtick run closed by a run of the same length on the same line. Used for counting headings and for M3 to M5 only. Not taken: the column-zero fence helper of the current script, which the indented closer of finding X5 defeats; and removing comments inside code spans, which hides text that a renderer shows (X6).
- **D-27, the sixteen-heading fallback (T-8).** Chosen: fallback (B) applies only to files under `docs/`. Not taken: an exact-path list for `AGENTS.md` and `CLAUDE.md`, which would have to grow with each root governance file; and requiring a `Plan ID and revision` row for (B), which defeats the fallback for a packet that has lost its key. Reason: `AGENTS.md` has seventeen numbered headings and no key, and it is not a packet; the fallback exists for a packet under `docs/` that lost its key. Case B0 lists the files under `docs/` that (B) newly matches, for the owner to accept.
- **D-28, packet files and type changes (T-7; amends D-18).** Chosen: the CI selection and the classifier cover `.md`, `.markdown`, `.txt` and `.rst` in any letter case, at any path; the selection uses `--diff-filter=ACMT` with `--no-renames`, so a type change to a symbolic link is selected; M0 refuses a packet path that is not a regular file (`os.lstat`), with the code `PACKET_NOT_REGULAR`. Not taken: `.md` only, which needs a rule in the standard, and Invariant 6 keeps the 6.0.0 change to the map requirement; and leaving type changes unselected. Residual: packets in other formats (for example `.adoc` or `.html`) are outside the rule; Section 15 states it for the owner's decision on the standard. The planner's scratch scan found no `.txt` or `.rst` file at `origin/main` with the key at the start of a cell, so the extension adds no hit there.
- **D-29, the installation, not the version (T-3; replaces the version-only check of D-23).** Chosen: check (a0) compares the installation: `shutil.which("pip")` must resolve, after `os.path.realpath`, into the directory of `sys.executable`, and the whole `pip --version` line must equal the line of `python3 -I -m pip --version`. Not taken: the version-only comparison of revision 1.3.5, which a `pip` script earlier on `PATH` passed in the security pass (reproduced by that record). Reason: `PATH` can be changed by an earlier step (`GITHUB_PATH`, `GITHUB_ENV`; D-22).
- **D-30, real directories on the path (T-9).** Chosen: (b0) walks each path component from the repository root down to each file the test reads, with `os.lstat`; each component must be a real directory, and the last must be a regular file, with no symbolic link on the way. The record of revision 1.3.5 marks T-9 UNCONFIRMED; the fix is listed here so that the owner can decline it (Section 15). Not taken: `git ls-files -s` mode checks alone, which do not show a symbolic link in a parent directory. Reason: the same primitive as (a0) and the file check of (b0).

**Owner items (not decided by the planner; none is written as accepted).**

- Acknowledgement row for the findings of this packet's pass 1 (T2-1 to T2-18)
  and pass 2 (P2-1 to P2-29; material P2-1 to P2-16), merged with or before this
  plan (P2-15).
- Acceptance rows for the carried material findings R6-1, R6-2, SEC6-2 and SEC6-3
  (acknowledged by O100), and for SEC6-1 if a risk remains after the security
  pass (P2-14). The owner's merge of this plan waits for these rows.
- Merging the OD-1, OD-2 and OD-3 rows, after the owner confirms their current
  text (Owner answers above).
- A recorded owner reason before D.CSB.0 passes 4 and 5 start (P2-29; Section 7
  of the standard; as O102 and O104 did for D1).
- Whether the fail-closed rule of M2 applies to every changed packet that declares
  a non-active version, or only to material revisions (Section 8.3; Section 15).
- Whether closure changes get the owner-merge hold (P2-8; Section 15).
- The `-I` follow-up for pre-existing `python3` steps (P2-26; Section 15).
- The owner merges the decision rows D-1 to D-10, D-11 to D-17 and D-18 to D-30 (Section 2), or changes them. The owner also accepts or rejects the residual of D-22 (earlier code can change the Python environment; the OD-3 merge is the control), with an expiry, in a row of its own. They bind only through that merge, and D.CSB.1 does not merge before D-1, D-2, D-9, D-10, D-11, D-13 and D-14 are settled. The owner also decides whether yamllint is pinned (the residual of D-11, Section 15).
- The AGENTS 2.1 correction (T2-19) and header status (T2-25), unchanged from
  revision 1.1.0.

## 3. Scope

### 3.1 In Scope

- **D.CSB.0** The capability specification method, in `docs/capability-specification-method.md`,
  rewritten as a packet deliverable: the eight steps, the function template, the
  trace format, the catalog's use in a unit packet, and the rules for changing the
  method. Its input is the D1 method text, blob `4d8610a8e96e9493d6fd29667c501de5069ae5a1` (at commit `753e22e1`, branch
  `docs/cs1-d1-method`), which is not approved text. Its findings F-32 and F-33
  (pass 5 record, Section 15) are fixed in the new text. F-32 is the collision
  between the duplicate-function clause of Step 3 and the same-unit rule of Step
  6 that the F-31 fix created. F-33 is that a feature without functions has no trace
  row, so a change to its disposition leaves no record. The method has its own
  Exit Gate (EG.CSB.0), its own evidence path and its own review count (Tier B:
  3 builder iterations and 5 review passes, the last pass final, as row O102 and
  row O104 set for D1; the counts start fresh here, and passes 4 and 5 need the owner's recorded reason, as Section 7 of the standard requires, before they start).
- **D.CSB.1** A catalog test, `tests/test_capability_catalog.py`, that checks
  the CS-1a catalog against its schema and against `docs/verification/units.yaml`,
  loaded with the strict loader L1 (Section 8.3), and the smallest CI wiring that
  runs it. The CI wiring is three parts in `.github/workflows/ci.yml` and one
  classifier change in `.github/scripts/classify-ci-changes.sh`:
  (a) a refusal step named "Refuse option lines in pinned requirements", placed before the step "Install pinned lint dependencies", which is the first `pip install` of the job (the cache query that `actions/setup-python` makes at its own step installs nothing; D-23), so every later `pip` call, including the yamllint and Ansible installs and the plan-test install, runs after it (Section 13, E9),
  that reads the bytes of `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` and `ansible/requirements-python.txt` (D-11; the third file is installed at CI line 167 and was not refused before) before pip reads them, and runs the checks below in this order; the job fails on the
  first check that fails. The step runs as `python3 -I -` with the checks in a quoted here-document (`<<'EOF'`, so the shell does not expand the checked code). The step is unconditional (no `if:`): it checks the three files whatever the classifier sets. `-I` keeps the working directory and the script directory out of
  `sys.path`; a Python run without `-I`, from stdin or with `-c`, puts the working
  directory first and imports a root-level `re.py` (attack E2):
  (a0) pip and files, checked first: `pip.__version__` is one of `24.0`, `25.0.1`, `25.2` or `25.3`, the versions on which the E2 corpus of the security pass ran; a version outside that set fails the step, and the set grows only by a recorded run (D-17). The step also checks the installation, not only the version (D-29): `shutil.which("pip")` must resolve, after `os.path.realpath`, into the directory of `sys.executable`, and the whole `pip --version` line must equal the line that `python3 -I -m pip --version` prints, which includes the install path. A `pip` written into that directory is a write to the interpreter's installation, which is the residual of D-22; Each of the three paths is a regular file, not a symbolic link or another kind of file (`os.lstat` and `stat.S_ISREG`), checked before the file is read (N-5; S7-8);
  (a1) encoding: the bytes decode as UTF-8 with strict error handling; every byte is
  printable ASCII (0x20 to 0x7E), TAB (0x09) or LF (0x0A); and the file contains no
  occurrence of `coding` in any letter case. Any other byte fails, including CR, VT,
  FF, a UTF-8 byte-order mark, a NUL and any non-ASCII character. The word check is
  needed because pip decodes with another codec when a PEP 263 declaration (`coding`
  followed by `:` or `=`) is in one of its first two lines (pip 25.2,
  `_decode_req_file` in `pip/_internal/req/req_file.py`, lines 594 to 620). The rule
  refuses the word anywhere, so no file it accepts has a declaration;
  (a2) continuation: the text contains no backslash, so no physical line can join
  another and pip's continuation rule never applies;
  (a3) form: the text is split at LF only. Each line, with spaces and tabs stripped at
  both ends, must be empty, or start with `#`, or be a pinned requirement once a comment
  is removed (a comment runs from a `#` that starts the line or follows whitespace to
  the end of the line). What remains must match `^[A-Za-z0-9][A-Za-z0-9._-]*==[A-Za-z0-9._+!-]*[A-Za-z0-9]$`
  as a whole, and must not end, lower-cased, in one of the archive suffixes that pip
  resolves to a local file when a file of that name exists: `.tar`, `.tar.bz2`,
  `.tar.gz`, `.tar.lz`, `.tar.lzma`, `.tar.xz`, `.tbz`, `.tgz`, `.tlz`, `.txz`, `.whl`,
  `.zip` (pip 25.2, `pip/_internal/utils/filetypes.py`; `constructors.py` lines 275 to
  306; a `file:` link is returned even when the file is absent, and the install then fails). The version must end in a letter or digit: on Windows pip drops a trailing dot when it resolves a name to a file, so `foo==1.0.zip.` resolves to the archive (N-2). A line with an option (any leading `-`), a direct reference (`@` or `://`), an
  environment marker (`;`), a variable (`$`), a hash option or any other form fails.
  With (a1) and (a2), the file is ASCII, has no declaration and has no line boundary
  other than LF, so pip decodes it to the same text and splits it at the same LF; the
  lines of (a3) are the lines pip reads. This argument rests on pip 25.2's source and
  is tested by the E2 variants, not by the earlier attack list alone (attacks A1 to A8
  of `docs/evidence/capability-spec-cs1b/plan-security-pass-2026-10-22.md`; attacks X-1
  to X-31 of the record at commit `cac1b88e`, branch `cs1b-sec-pass-rev130`).
  The three real files pass every check. The check tests form only: it does not
  test that a name is the expected project (SR-3, accepted as a residual by D-6, expiry 2027-01-31). The step refuses by these checks, not by pip's
  parser (attack E2, Section 13). The refusal covers the three files only. The yamllint install (CI line 162) names no file, runs after the refusal and is unpinned; Section 15 carries it as a residual (D-11);
  (b) three parts of one test step, under the same `plan` condition as the step "Unit-test the plan linters and ingestion contracts":
  (b0) a refusal, run as `python3 -I -` in a quoted here-document, before pytest starts. It fails if `git ls-files` lists any `conftest.py` at any depth or any `__init__.py` under `tests/` (files that run code inside the pytest process before C10 runs; D-13), and if any path component from the repository root down to the test file, or to any file of `docs/capabilities/` or `docs/verification/units.yaml` that the test reads, is a symbolic link or otherwise not a real directory (the last component must be a regular file), checked with `os.lstat` on each component (T-9; D-30);
  (b1) `python3 -I -m pytest -q --noconftest --import-mode=importlib -c "$RUNNER_TEMP/empty-pytest.ini" --rootdir . tests/test_capability_catalog.py`, where the step creates the empty file first. `-c` makes pytest read no `pytest.ini`, `.pytest.ini`, `pyproject.toml`, `setup.cfg` or `tox.ini` (attack A6). `--import-mode=importlib` keeps `tests/` off `sys.path` (attack A7);
  (b2) the step passes only when pytest reports exactly one test passed and no skipped, deselected, xfailed or errored test (attack A5; the exact check is the builder's and is recorded in `eg1-catalog-test.md`).
  The `-I` flag keeps a module in the repository root or the working directory, such as `yaml.py`, from shadowing PyYAML (attack E1). C10 guards `yaml` only (Section 8.3); it does not guard other modules, and the claim is limited to that. The builder verifies that `python3 -I -m pytest` collects the existing tests of the step "Unit-test the plan linters and ingestion contracts"; a step that does not collect under `-I` is handled by item (d). The verification result goes in `eg1-catalog-test.md`;
  (c) path patterns added to the `plan` class of `classify-ci-changes.sh`, each in both forms: `docs/capabilities/*` and `docs/capabilities/**`; `docs/verification/units.yaml`; `tests/test_capability_catalog.py`; and every file of the OD-3 scope (Section 2), for example `tests/*.py` and `tests/**/*.py`, `conftest.py` and `*/conftest.py`, and `pytest.ini` and `*/pytest.ini` (D-14). The builder runs one scratch commit per form and records that each sets `plan` (Section 13, E10), so the test runs when the catalog, the unit states or anything that loads the test changes;
  (c2) the classifier gate (S7-6; D-18). The step "Validate changed plans and phases" runs only when the `plan` class is set, so the class must cover every changed packet. `classify-ci-changes.sh` sets `plan` for each changed file whose lower-cased name ends in `.md`, `.markdown`, `.txt` or `.rst`, at any path (D-18; D-28). The builder runs one scratch commit per case of E10, including `plans/d.md`, `docs/plans/b.MD` and `docs/plans/e.markdown`;
  (d) `-I` on the existing plan steps of `ci.yml`: `python3 -m pytest` in "Unit-test the plan linters and ingestion contracts"; the step "Install plan-test dependencies", whose line `python3 -m pip install ... -r scripts/requirements-plan-tests.txt` becomes `python3 -I -m pip install ...` (T-1; D-21); and the `python3` steps under the same condition that D.CSB.2 does not already cover, decision D-9. The builder records in `eg1-catalog-test.md` whether each step still collects and passes under `-I`. A step that cannot run under `-I` stops the change and is reported; it is not left unchanged (D-12).
- **D.CSB.2** Standard 6.0.0: the Capability and Function Map becomes a
  required part of every new or materially revised packet.
  - Standard Section 2 step 2 (Expand) and Section 11 name the map. The map
    requirement states the plan reviewer's duty to reconstruct the map from the same
    pinned inputs (this duty is part of the map requirement, not a new obligation;
    EG.CSB.2 traces it). Section 7's capability rows cite catalog function IDs.
  - The template gets a required map subsection, `### Capability and Function Map`
    (an unnumbered `###` under Section 6, so the sixteen numbered headings stay),
    with the columns of Section 8.1 and the presence rules of Section 8.3.
  - `docs/build-workflow.md` gets two changes. Expand: a planner who creates
    or materially revises a packet fills the map before plan review and
    approval. Preflight: the Builder confirms the approved packet carries the
    map and separately rechecks current dependency closure; the Builder does
    not rewrite an approved map, and a BLOCKED row is not built without a packet
    revision (Section 8.1).
  - `scripts/lint-plan-template.py` (the per-plan check) applies the packet rules
    M0 to M5 of Section 8.3 to every added or changed packet, as M0 defines it, and
    finds the version row by its key (M1). Mutations go in `tests/test_lint_plan_template.py`, written by a session
    separate from the builder. The archive of 5.0.0 is added to `ARCHIVED_STANDARDS`
    by its exact path, `docs/archive/plan-and-phase-standard-5.0.0.md`, in the same
    change, with a positive test and a mutation on one fixture (EG.CSB.2): the same bytes
    at the exact path pass `--require-canonical`; at another path they fail with
    code `ARCHIVE_PATH`; removing the exact-path entry fails the positive test.
  - `scripts/validate-plan-standard-v5.py` (the bundle validator) moves its
    pins, version snippets, archive path and activation-row text to 6.0.0,
    with a baseline and mutations. It keeps its file name, and so does the
    template. It keeps the SHA-256 pin of the 4.0.0 archive and adds the SHA-256 pin of the 5.0.0 archive, as a path-to-hash map; `eg2-activation-review.md` records the 5.0.0 SHA-256 (decision D-4).
  - **Item (e), `-I` and selection (S7-2, S7-6; D-12, D-15).** The five command lines of `ci.yml` that enforce or report the packet rules run under `python3 -I` in this pull request, with no exception clause: `scripts/check-build-phase-adapters.py --strict` (CI line 231), `scripts/check-agent-contract.py` (line 235), and `scripts/lint-plan-template.py` (two lines, 246 and 247) and `scripts/lint-plan-integrity.py` (line 248). `-I` keeps `scripts/` out of `sys.path`, so a `scripts/re.py` cannot replace a standard-library module (attack A10). If one of these scripts needs a sibling module from `scripts/`, the change adds an explicit import path inside that script, appended with `sys.path.append` so that the standard library is searched first (D-24), under the D.CSB.2 review; the step never drops `-I`. The two `lint-plan-template.py` lines take `--base "$base"`, the variable that the same run block sets at its first line (CI lines 243 to 248), so the citation rule of M2 has its input (S7-7; D-20). The two selection lines of the same step (CI lines 244 and 245) select the changed files by `git -c core.quotePath=false diff --name-only -z --no-renames --diff-filter=ACMT "$base" "$HEAD_SHA" -- ':(icase)*.md' ':(icase)*.markdown' ':(icase)*.txt' ':(icase)*.rst'`, and the added-only line uses `--diff-filter=A` with the same pathspecs. So a renamed packet (its new name is an addition) and a file with an upper-case extension are selected, at any path. Each changed line of item (e) and of these two selection lines is hunk class H8 in EG.CSB.2.
  - **Activation file set.** It is enumerated from a repository grep at branch
    commit `f810a00c` (base `1ad3d260`):
    `git grep -n -i -E "standard[^|]{0,40}5\.0\.0|5\.0\.0[^|]{0,40}standard|plan-and-phase-standard|PLAN-STANDARD|plan-and-closure-template-v5|archive/plan-and-phase" -- ':!docs/evidence' ':!docs/archive'`.
    Hits that concern other numbers, such as `apps/site/package-lock.json`,
    Kubernetes policy YAML and Ansible variables, are excluded because they do not
    restate the standard's version. A hit that names the standard without restating its version number is excluded too; each excluded hit is listed with its reason in `eg2-activation-review.md`, which the reviewer checks against a repeated grep at the D.CSB.2 base. The set is:
    1. `docs/plan-and-phase-standard.md` (Document Control, Sections 2, 11 and 12;
       the archive link).
    2. `docs/archive/plan-and-phase-standard-5.0.0.md` (new; the exact 5.0.0 bytes).
    3. `docs/templates/plan-and-closure-template-v5.md` (title, status, the
       `Standard version` value and the map subsection).
    4. `docs/build-workflow.md` (Expand and Preflight; the two standard references).
    5. `docs/governance/agent-team-execution-profile-v5.md` (title and status restate
       5.0.0; the optional-profile roles it preserves are named in the activation row).
    6. `scripts/validate-plan-standard-v5.py` and `tests/test_validate_plan_standard_v5.py`
       (pins, version snippets, archive path, activation-row text).
    7. `scripts/lint-plan-template.py` and `tests/test_lint_plan_template.py`
       (`ARCHIVED_STANDARDS`, the version-token rule, the presence rules).
    8. `scripts/lint-plan-integrity.py` and `tests/test_lint_plan_integrity.py` (one
       hit each; changed only if the hit restates the version).
    9. `scripts/check-build-phase-adapters.py` and `tests/test_build_phase_adapters.py`
       (the adapter text that restates the standard).
    10. `scripts/check-agent-contract.py`, `tests/test_check_agent_contract.py` and the
        contract manifest `docs/governance/agent-contract-manifest.json` (pins).
    11. `.github/workflows/ci.yml`, the step label on line 225 ("Validate Standard
        5.0.0 activation bundle"). The label changes (hunk H6), and the five lines and two selection lines of item (e) change (hunk H8); no other command line changes.
    12. `.github/CODEOWNERS` (lines 7 and 18 name the standard and the validator path;
        no change expected, because D.CSB.2 keeps both file names).
    13. `.github/scripts/classify-ci-changes.sh` (no change expected; its patterns
        already cover `docs/**/*.md` and the validator).
    14. `AGENTS.md` (changed only where it restates the version as the active
        standard).
    15. Adapters that restate the version: `.claude/CLAUDE.md`,
        `.claude/commands/build-phase.md`, `.codex/skills/build-phase/SKILL.md`,
        `.kilo/command/build-phase.md`, `.kilocode/workflows/build-phase.md` and
        `agent-skills/commands/planning.toml` (changed only where they restate the
        version).
    16. `docs/working-app-build-guide.md` (restates the active standard; the version
        statement only).
    17. `docs/plans/README.md` (names the template and the standard without a version;
        no change expected).
    18. The activation ledger row, added in the activation pull request.
    19. `docs/planning-standard.md` (named by `.github/CODEOWNERS` line 8; changed
        only if it restates the version).
    Each item is changed or checked in the diff review of EG.CSB.2. The diff must
    touch only files in this set.
  - The archive of 5.0.0, `scripts/check-build-phase-adapters.py`, the contract
    manifest, adapters that restate the version, and the activation ledger row,
    which states the optional-profile roles it preserves.

### 3.2 Out of Scope

- A selector, a catalog validator script, CI isolation or pin steps beyond the
  two refusal and test steps of D.CSB.1, CODEOWNERS lines, mutation branches
  (revision 2.3.2 D3, D4, D5, P1 to P15), and any `.github/` change other than the
  steps and classifier patterns of D.CSB.1, the `-I` of the existing plan steps (D-9), the `-I` and selection lines of D.CSB.2 item (e) (D-12, D-15), and the label of D.CSB.2.
- A pilot gate. The first packet written after 6.0.0 is the trial (Section 15).
- Machine validation of the map's content (OD-1; Section 15).
- Filling the catalog for every unit; each unit's planner adds its own
  functions.
- Any change to the six maturity states, the lifecycle steps, the review caps
  or closure rules.
- Turning on code-owner review in branch protection.

### 3.3 Prohibited Shortcuts

- Do not put maturity, completion or unit-state claims in the catalog.
- Do not treat the map as approval of scope; the approved packet decides.
- Do not give a function two owners or present a **Proposed** owner as approved.
- Do not fill or rewrite the map during a build invocation, and do not read
  `READY` as permission to build.
- Do not let an agent merge a pull request that changes `docs/capabilities/`
  (O101 item (3); OD-3 continues it once it binds) or the 6.0.0 activation.
- Do not add a rule to the standard, template or workflow beyond the map
  requirement of Section 3.1; EG.CSB.2 checks it.
- Do not edit a protected gate test in the same pull request as the code it
  guards, by the same session.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository files only; no workload |
| Security | Yes | D.CSB.1 changes a CI install path and adds a protected acceptance test, and D.CSB.2 changes the standard, a governance validator and its adapters. Both are security-controlling paths (`AGENTS.md` Section 14). **D.CSB.1 is Tier A** (standard Section 10): full loop and an independent security pass before merge. **D.CSB.2 is Tier A.** D.CSB.0 is Tier B and not security-controlling. The packet is Tier A |
| Tenancy | No | The catalog holds no tenant data |
| Migration | No | Section 12 covers plan compatibility |
| Stateful work and recovery | No | No stateful component |
| Section 12 trigger | No | No trigger area and no cluster or host write. D.CSB.1 touches `.github/`, so each push of its branch is a mutation that needs the owner's authorization (`AGENTS.md` Section 12) |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Capability expansion (lifecycle step 2) | Planner of each unit | A unit packet is created or materially revised, before review and approval | catalog and `units.yaml` at a recorded commit, method | The map in the packet with that commit SHA; proposed catalog functions | Packet review findings | `MODIFIED` |
| Build Preflight map check | Builder | Every build invocation | approved packet, current `units.yaml` and closure records | map present; current dependency closure confirmed or a stop | Preflight stop | `MODIFIED` |
| Catalog test | CI (`Fast validations`, plan steps) | A change to the catalog, `units.yaml`, the test, or any other `plan`-class path | catalog, schema, `units.yaml` | pass, or a named failing check | Required check failure | `NEW` |
| Map presence check | `lint-plan-template.py` | Every added or changed packet under `docs/` (Section 8.3, M0) | packet text | pass, or one of the codes of Section 8.3 | Required check failure | `MODIFIED` |
| Map review | Plan reviewer | Packet review | packet, catalog, `units.yaml` | reconstruction and finding, or none | Review finding | `MODIFIED`, matched to the reviewer duty of the map requirement (D.CSB.2, Section 3.1) |
| Capability specification method | Planner and reviewer of the catalog | A catalog entry or a map row is written | the method text (D.CSB.0) | catalog entries in the form the method gives | Review finding | `NEW` |

## 5. Invariants

1. The catalog makes no maturity, completion or unit-state claim.
2. Every function has exactly one owning unit, which exists in `units.yaml` and
   is not `WITHDRAWN`.
3. Catalog identifiers are immutable: never renumbered, reused or removed.
4. Dependencies resolve and form no cycle.
5. The map is advice. The approved packet decides a unit's scope.
6. The 6.0.0 change adds the map requirement and nothing else.
7. A pull request that changes `docs/capabilities/` or
   `tests/test_capability_catalog.py` is owner-merged while O101 item (3) or OD-3 binds (a text
   hold, not a mechanical lock).
8. Neither the method nor the catalog redefines the maturity states, the
   lifecycle or closure.
9. `READY` and `BLOCKED` describe a planning snapshot at a recorded commit.
   They never authorize build execution; Preflight establishes current
   eligibility, and a Builder never rewrites an approved map.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.CSB.0 | The capability specification method is rewritten from the D1 text, with F-32 and F-33 fixed and the pass 1 to 5 findings of D1 closed by named steps | Platform Architecture; `docs/capability-specification-method.md` only | None; built first. D2 waits for it | Tier B (builder cap 3, review cap 5, fresh count); not security-controlling; an agent may merge after its review (`AGENTS.md` "Agent Merges During App Build") | Reviewer separate from the D.CSB.0 builder | Static counts and a dry run on one unit's feature list (EG.CSB.0) | Specified to Coded | EG.CSB.0 | `docs/evidence/capability-spec-cs1b/eg0-method-review.md`; static | Text only; no state; the file's own version is its immutable record | Revert the document pull request; before D2 merges, nothing else reads it | EG.CSB.0 `PASS` with the reviewer's record; D2 may be planned and built in the order of O105 under O101 item (2) |
| D.CSB.1 | The catalog is checked by a test that runs in the required job whenever the catalog or the unit states change, and the install path refuses option lines before any install | Platform Architecture; `tests/test_capability_catalog.py`; `.github/workflows/ci.yml` (refusal step before the first install; one `-I` test step); `.github/scripts/classify-ci-changes.sh` (the path patterns of Section 3.1 (c)) | CS-1a D2 (and D.CSB.0, which precedes D2) | Tier A (standard Section 10; security-controlling install path and protected test); owner merge and owner-authorized pushes (`.github/`); independent security pass before merge | Session separate from the D.CSB.1 builder | Baseline on the real catalog; the variants and environment cases of EG.CSB.1 | Coded to Verified | EG.CSB.1 | `docs/evidence/capability-spec-cs1b/eg1-catalog-test.md`; unit | Offline, deterministic, no clock, no network; `-I` for the test; strict loader L1 refuses duplicates and anchors | Revert the pull request (owner merge) | EG.CSB.1 `PASS`, and the security pass on the head |
| D.CSB.2 | Standard 6.0.0 requires the map in every new or materially revised packet, and the template, workflow, validators, archive and adapters agree | Platform Architecture; `docs/plan-and-phase-standard.md`, `docs/archive/plan-and-phase-standard-5.0.0.md`, `docs/templates/plan-and-closure-template-v5.md`, `docs/build-workflow.md`, `scripts/lint-plan-template.py` and its tests, `scripts/validate-plan-standard-v5.py` and its tests, and the activation file set of Section 3.1 | D.CSB.1 | Tier A; owner merge only (standard Section 12 item 6); OD-1; OD-2; independent security pass | Protected-path reviewer separate from the D.CSB.2 builder | Validator baseline and mutations; obligation check; insertion test; diff allowlist; dry-run map | Specified to Coded | EG.CSB.2, EG.CSB.3 | `docs/evidence/capability-spec-cs1b/eg2-activation-review.md`, `eg3-dry-run-map.md`; static | One activation pull request; archive is the exact 5.0.0 bytes | Successor pull request and ledger row (standard Section 12) | EG.CSB.2 and EG.CSB.3 `PASS`, security pass, and the owner's merge |

### 6.1 ID registry

Scope `CSB`. D.CSB.0, D.CSB.1, D.CSB.2 and EG.CSB.0 to EG.CSB.3 are registered in
[`capability-spec-cs1b-plan-id-registry.yaml`](capability-spec-cs1b-plan-id-registry.yaml).

### 6.2 Merge authority

| Pull request | Who merges | Why |
| --- | --- | --- |
| D.CSB.0 | An approved agent after its review passes, under `AGENTS.md` "Agent Merges During App Build" | A document under `docs/` only; no `.github/`, protected path or activation |
| D.CSB.1 | Owner | It touches `.github/` (`AGENTS.md` "Agent Merges During App Build") |
| D.CSB.2 | Owner only | Standard Section 12 item 6; touches a governance validator, adapters and `ci.yml` |
| Any later pull request that changes a file in the OD-3 scope (Section 2) | Owner | The hold of row O101 item (3), continued by the OD-3 row once it binds |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | No | Coded | Not started | D.CSB.0; EG.CSB.0 |
| Catalog test | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D.CSB.1; EG.CSB.1 |
| Standard 6.0.0 map requirement | No | No | N/A | N/A | N/A | No | Coded | Not started | D.CSB.2; EG.CSB.2, EG.CSB.3 |

Specified evidence includes architecture and an independent adversarial
plan-review record. Declared, Reconciled and Running are `N/A`: nothing is
deployed, and reachability through the required `Fast validations` job (D.CSB.1, and
`lint-plan-template.py` for D.CSB.2) is the alternative control. D.CSB.0 and
D.CSB.2 hold documents and a validator edit; their Coded state is proved by source
inspection, the method's static counts (EG.CSB.0) and the validator's mutation
tests. Whether builders use the map is shown by the first packet after 6.0.0, not
by this plan.

## Unit Register

Not applicable: a governance plan with no numbered units. When this plan
merges, the planner adds its rows to `docs/evidence/maturity-register.md` in
that register's own table.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| N/A | Governance plan with no numbered units | N/A | N/A | N/A | N/A |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- **Catalog** (CS-1a D2, `docs/capabilities/`): the one list of features and
  functions and each function's owning unit. Authoritative for function
  ownership only.
- **Method** (D.CSB.0, `docs/capability-specification-method.md`): the rules for
  writing catalog entries and map rows. The map follows the method; the method does
  not decide scope.
- **Catalog test** (D.CSB.1): reads the catalog, its schema and `units.yaml`
  with the strict loader; changes nothing.
- **The map**, a subsection of Section 6 of each packet named "Capability and
  Function Map", one row per function the unit owns. Its header row is the exact
  text of Section 8.3, rule M3:

| Column | Content |
| --- | --- |
| Function ID | catalog ID, or `NEW` with the entry added in the same pull request |
| Title and kind | from the catalog |
| Owner unit and basis | from the catalog; `proposed` is shown as proposed |
| Source gap | the IS-1 feature or gap it serves |
| Ready now? | `READY` only when (a) the owner basis is `adopted` for the function and for every dependency; (b) every dependency is `active`; (c) every dependency owned by another unit has an owning unit that is `CLOSED` in `units.yaml`, with its closure record linked; (d) every dependency owned by this unit is itself `READY`, transitively; and (e) the owning unit of the function is neither `DEFERRED` nor `WITHDRAWN` in `units.yaml`. Dependencies owned by this unit do not require the unit to be closed; they are recorded as **internal ordering** constraints (which function first). Otherwise `BLOCKED`, naming the unmet condition (for an owning unit in state `DEFERRED` or `WITHDRAWN`, that state) |

  **Snapshot and staleness.** The map pins: (a) the repository commit SHA used for
  `catalog.yaml` and `units.yaml`; and (b) for each dependency whose owning unit is
  `CLOSED`, the closure record path and its git blob SHA. Closure records follow the
  path convention `docs/evidence/unit-<M>/closure*.md` for unit M. A unit with no
  matching file, or more than one, is not `CLOSED` for this purpose, and the map says
  so. A closure record is an ordinary repository file, so the map cannot tell a true closure from a false one (Section 15). A `NEW` function's ID comes from the same pull request's catalog change, and
  the snapshot is the pull request base plus the rows that pull request adds. A unit
  in state `DEFERRED` or `WITHDRAWN` is not `CLOSED`: a function it owns is `BLOCKED`
  and names that state. A build of such a unit exits 3 under the parent's Preflight
  rule (revision 2.3.2, commit `272cec4f`, `docs/capability-specification-method-plan.md`,
  the rule for unknown, withdrawn or deferred units). `READY` and `BLOCKED` describe
  that planning snapshot; they do not authorize build execution. Build Preflight
  checks current dependency evidence. A changed ownership or dependency graph
  requires a packet revision and renewed review; a dependency moving from open to
  `CLOSED` does not require the map to be rewritten, because Preflight establishes
  current build eligibility.

  **BLOCKED rows are outside approved scope** until a packet revision names them.
  Preflight may only stop or confirm. It never turns a `BLOCKED` row into a build
  input. A dependency that moves from `CLOSED` to `REOPENED`, or any other closure
  regression, is a stop.

  A unit with no catalog entries states that and adds its functions with the
  method. A plan that owns no product function (a governance, standard or
  infrastructure plan) writes the N/A line of Section 8.3, rule M3, with its
  reason; the presence check accepts that line and a reviewer checks the reason.
  The Section 7 capability rows cite these function IDs.
- **Flow for one unit.** During planning Expand, before packet review and
  approval, the planner reads the catalog and `units.yaml`, fills the map,
  and proposes any missing catalog entries (an owner-merged change while OD-3
  binds). The independent plan reviewer rebuilds the map from the same
  revision-bound inputs, as the duty the map requirement states. During a later
  build invocation, Preflight confirms that the approved packet carries the map and
  separately verifies current dependency closure; the Builder does not rewrite the
  approved map.

| Lifecycle point | Governing artifact | Map treatment |
| --- | --- | --- |
| Select | Standard Section 2; build workflow | Identify the unit, ownership boundary and dependencies; do not edit an approved packet |
| Planning Expand | Unit plan | Planner fills the revision-bound map and proposes missing catalog entries |
| Plan review | Unit plan and review record | Independent reviewer reconstructs the map from the same pinned inputs |
| Build Preflight | Build workflow | Builder confirms the approved map exists and separately verifies current dependency closure; a BLOCKED row is not built |
| Specify to Verify | Unit plan Section 7 | Each kept function has a maturity row citing its catalog ID |
| Close | Closure record | Copy the maturity table and function IDs; add no new map state |

### 8.2 State and Data Model

The catalog schema is CS-1a D2's. This plan adds only checks over it
(Section 8.3 lists them). The test never writes.

### 8.3 API and Event Contracts

**Checks of the catalog test** (`tests/test_capability_catalog.py`). Each check has
a name, and the test asserts each name in its failure message. The checks run over
the catalog, its schema and `units.yaml`:

- C1 `schema_closed`: the catalog matches its closed schema (no unknown key).
- C2 `ids_unique`: IDs are unique.
- C3 `owner_single_known`: each function has exactly one owning unit, and that unit
  exists in `units.yaml`.
- C4 `owner_not_withdrawn`: an active function's owning unit is not in state
  `WITHDRAWN` (the `state` field of `units.yaml`).
- C5 `active_depends_on_withdrawn`: no active function depends on a withdrawn
  function (parent check P3).
- C6 `feature_not_withdrawn_or_out_of_scope`: no active function sits under a feature
  whose `disposition` field (the key D2's schema gives each feature entry) is `withdrawn` or
  `out_of_scope` (parent check P3).
- C7 `deps_resolve_acyclic`: every dependency resolves, and the graph has no cycle.
- C8 `no_banned_maturity_key`: no key or value names a maturity state, unit state or
  completion. The banned list is fixed in the test and quoted in
  `docs/capabilities/README.md`.
- C9 `f_gaps_cited`: each of F1 to F33 is cited at least once.
- L1 `strict_yaml`: the strict loader refuses duplicate keys at any depth, anchors,
  aliases and merge keys. It is a subclass of `yaml.SafeLoader` that rejects an
  anchored node or an alias in `compose_node`, and a duplicate key or a `<<` key in
  the mapping construction. Two NaN keys count as duplicates: NaN is compared with an explicit NaN test, because a set or dict lookup misses two NaN objects (SR-11). Duplicate detection compares the constructed key, not its text, so `yes` and `true`, which construct to the same boolean, count as duplicates (attack AT-24 of the pass 2 record). The loader is tested directly, and every file the test
  reads goes through it.

A `DEFERRED` unit is not an error for C3 or C4: its functions are not withdrawn, and
the map marks them `BLOCKED` with the state named (Section 8.1).

C10 (`yaml_from_site_packages`) runs first and asserts that `"yaml"` is not in `sys.modules` (S7-3). If `yaml` is already loaded, code that ran earlier in the pytest process has imported it, and C10 fails under its own name. Then C10 checks the origin of `yaml` before the test imports it. It takes `importlib.machinery.PathFinder.find_spec('yaml', sys.path)` and fails unless that origin is in a site-packages directory outside the repository root and outside `tests/`; it compares paths with `Path.resolve()` and `is_relative_to()`, and asserts `sys.flags.safe_path`. Only then does the test import `yaml`, and it checks that `yaml.__file__` equals the origin. A module found on `sys.path` that sets its own `__file__` cannot pass, because the origin is found from `sys.path` before the import. C10 does not see a module that code run earlier has already placed in `sys.modules` or in an import hook, which is why the pre-check is first and why the test step refuses the files that run such code (Section 3.1 (b0)). C10 guards `yaml` only (S7-4). It uses no other file than the
catalog, its schema and `units.yaml`, and reads them through L1. It does not compare
against a base commit; ID immutability (invariant 3) is a reviewer and owner duty under
OD-3.

**Packet rules of `lint-plan-template.py`** (D.CSB.2). They apply to every added or
changed packet, as M0 defines it:

- M0 `packet_scope`: a packet is an added, changed or type-changed file, at any path, whose name ends in `.md`, `.markdown`, `.txt` or `.rst` in any letter case (CI selects these; Section 3.1 (c2) and item (e); D-18 and D-28), and that either (A) carries the key of M1 on some line, read as below, or (B) is under `docs/` and has at least sixteen headings, counted as below, that match `^#{1,6}\s*\d{1,2}\.?(\s|$)` (the sixteen numbered headings of the template, dotted or not; D-27). The reading for (A) is applied to the raw text: no fence and no comment is removed, so a key in a fenced block or a comment is still found (D-25). Each line is split into cells at each `|` (a line with no `|` is one cell; an empty element before a leading `|` and after a trailing `|` is dropped). In the first cell only, the leading markers `#`, `>`, `-`, `*`, `+`, a number followed by `.` or `)`, and whitespace are removed. Then, for each cell: remove HTML tags; apply NFKC; lower-case; replace each letter of the fixed table `CONFUSABLES` by its ASCII letter (the Cyrillic and Greek letters that look like the ASCII letters of `standardversion`; the table is in `scripts/lint-plan-template.py` and EG.CSB.2 case P13 tests it); decode HTML entities (`html.unescape`); remove every character that is not an ASCII letter or digit. A cell carries the key when, after any leading digits are also removed, the result begins with `standardversion`. A line carries the key when one of its cells does, so a version row is found in any column (T-6). For (B), fenced code is removed by the CommonMark rule and HTML comments outside code spans are removed (D-26), and the headings are counted on the remaining text. The file name and the words `plan` and `phase` play no part: a packet named without them is still checked. M0 replaces the location and name exclusions of the current `is_plan()` (any path part `evidence`, `templates` or `incidents`; any file named `planning-standard.md`; the name and first-60-lines test for `plan` or `phase`). Only the exact paths of the standard, the template and the archived standards are excluded, by exact path (N-3; decision D-8). A file under `docs/` that has the sixteen headings and no version row fails `VERSION_ROW_MISSING`. A file that is neither is not a packet and is not read by M1 to M5.

- M1 `version_token`: the version row is a line that carries the key of M0 (A), read in the same way. Its value is the cell after the key cell, for a pipe row, or, for a line without `|`, the text after the first `:` (after the key, when there is no colon). The value does not need to match the key. Exactly one version row is required: two rows fail `VERSION_ROW_AMBIGUOUS` (N-6). The declared version is the first `MAJOR.MINOR.PATCH` token of the value. The first token is compared, not the last: "VERIDEX-PLAN-STANDARD 5.0.0 (ACTIVE)" declares 5.0.0, and "written under 2.0.1" declares 2.0.1. A value with no token fails `VERSION_TOKEN_MISSING`, and a key cell with no cell after it fails the same way.
- M2 `applicability`: an added packet whose declared token is not the active version
  fails `VERSION_NOT_ACTIVE`; after 6.0.0 activates, a new packet declaring 5.0.0 or
  9.9.9 fails. A changed packet whose declared token is not the active version also
  fails `VERSION_NOT_ACTIVE`, unless its `Standard version` value cites a recorded
  transition row by ID (for example `O90`). The citation must match `O` and one to three digits, and must name a row of `docs/evidence/gate-ledger.md` that contains the packet's path. The row is read at the base commit of the diff (`git show <base>:docs/evidence/gate-ledger.md`), not in the working tree, so a row that the same change adds is not a citation (otherwise `VERSION_CITATION_INVALID`; decisions D-3 and D-16). The script receives the base as `--base <commit>` (Section 3.1 (e); D-20) and fails closed with `VERSION_CITATION_NO_BASE` when a citation has to be checked and no base is given. The packet path must occur in the row as a whole token: the characters before and after it may not be letters, digits, `.`, `_`, `/` or `-`, so `docs/plans/a.md` does not match `docs/plans/a.md.old` (S7-7). The active version is the constant `ACTIVE_STANDARD_VERSION` of `scripts/lint-plan-template.py`, set by the D.CSB.2 change; that script is in `.github/CODEOWNERS`, so a change to the constant is owner-merged (open item 6 of the record of revision 1.3.5). This fails closed:
  a typo fix to a packet written under an older version needs a transition row (P2-3;
  Owner items). A packet that is not changed is not read by the check, so
  `docs/governance/agent-lessons-plan.md` keeps passing.
- M3 `map_presence`: every packet that passes M2 must carry the map (a packet that declares the active version, or a changed packet whose citation is valid under M2; so every changed packet is checked, and no citation exempts one): the
  heading `### Capability and Function Map` exactly once, after the numbered heading 6 and before the numbered heading 7, where a numbered heading is a line that matches the pattern of M0 (B) with that number, so `## 6`, `## 6.` and `### 6` are read alike (T-8, fix 5) (otherwise `MAP_MISPLACED`, or `MAP_MISSING` if
  there is no heading); the first table after the heading has the header row exactly
  `| Function ID | Title and kind | Owner unit and basis | Source gap | Ready now? |`
  (otherwise `MAP_COLUMNS`); and the table has at least one body row, or the map has one
  N/A line of the form `N/A. Reason: <text>` (otherwise `MAP_EMPTY`). A heading with
  no body row and no N/A line is `MAP_EMPTY`. The check runs on the text with fenced code removed by the CommonMark rule and HTML comments removed outside code spans (D-26), so a commented table or heading does not count.
- M4 `na_reason`: the reason text has at least 10 characters, contains no `<` or `>`,
  and is not whitespace (otherwise `MAP_NA_REASON`).
- M5 `map_cells`: every body row has five non-empty cells, and its `Ready now?` cell is
  exactly `READY`, or begins `BLOCKED:` followed by a reason of at least 10 characters
  (otherwise `MAP_ROW_CELLS`). M5 checks the form of each value only; whether a value is
  right is the reviewer's duty under OD-2.

### 8.4 Transactions, Idempotency, and Ordering

Not applicable: no state. Reruns on the same bytes give the same result.

### 8.5 Runtime and Capacity

Not applicable: the test finishes in seconds on a catalog of a few hundred
entries.

### 8.6 IIR Delivery

- Immutable: the archive of 5.0.0 is the exact released bytes; IDs are
  registered and never reused.
- Idempotent: the test, the presence rules and the refusal step are read-only reruns.
- Repeatable: a clean checkout reproduces each from declared inputs.

### 8.7 Agent-Team Charter

Not applicable: the optional profile is not used. The review loop is standard
Section 7.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Catalog breaks a check | Pull request | Test fails, naming the check | Pull request author | Fix the catalog | Required check failure |
| A requirements file line is outside the pinned form (an option, a direct reference, a marker, a hash or any other form), or the file has a backslash, a byte outside printable ASCII, TAB and LF (CR, form feed, a byte-order mark, a UTF-16 file), the word `coding` in any letter case, or a pin ending in an archive suffix; in any of the three files of the refusal, including `ansible/requirements-python.txt` | Pull request | Refusal step fails before any install | Pull request author | Remove the line; a change to the refusal step is owner-merged | Required check failure |
| The pip version of the job is outside the tested set, or a requirements path is a symbolic link or another non-regular file | Runner image or pull request | Refusal step fails (checks a0) before any install | Repository owner | Record a tested run for the new pip version (D-17), or replace the file | Required check failure |
| A test-scope loader (a tracked `conftest.py` or a `tests/**/__init__.py`), or a `yaml` loaded before C10 | Pull request | Test step fails at (b0) or at C10 before pytest's test runs | Pull request author | Remove the file, or fix the code that imports `yaml` early | Required check failure |
| A packet written so that its version row or its numbered headings are not in plain form (bold or HTML markers, HTML entities, undotted headings, an upper-case extension, a path outside `docs/`, a renamed file) | Pull request | Detected by M0 (A or B), or selected by the CI pathspec; checked by M1 to M5 | Packet author | Fix or remove the packet; the cases are in EG.CSB.2 (P1 to P16 and B0) | Required check failure |
| Map missing from a packet that declares the active version | Pull request | `MAP_MISSING` (or `MAP_MISPLACED`, `MAP_COLUMNS`, `MAP_EMPTY`, `MAP_NA_REASON`) | Packet author | Add or fix the map | Required check failure |
| Map wrong but present | Packet | Not caught by a tool | Plan reviewer | Review finding (OD-1) | None |
| Catalog and test edited together by an agent merge | Merged change | Not caught by a tool; while OD-3 binds the pull request changes `docs/capabilities/`, so it is owner-merged | Repository owner | Owner-merge hold (OD-3) | None |
| Dependency graph or ownership changes after the map is approved | Approved packet | Map is stale | Planner | Packet revision and renewed review (Section 8.1) | None |
| Dependency moves from open to `CLOSED` after approval | Approved packet | Map still says `BLOCKED` | Builder | Preflight confirms current closure; the BLOCKED row is not built without a packet revision; no rewrite | Preflight stops for that row; the row is not built until a packet revision names it. |
| Dependency regresses from `CLOSED` to `REOPENED` after approval | Approved packet | Build input no longer confirmed | Builder | Stop; revise the packet under review | Preflight stop |
| Builder rewrites the approved map | Packet | Build input invalidated | Builder, then reviewer | Stop; revise the packet under review | Preflight stop |
| A unit becomes `WITHDRAWN` while it still owns active functions | `units.yaml` | Catalog test fails (C4) on the `units.yaml` change (the classifier now includes it) | Author of the `units.yaml` change | Move or withdraw the functions in an owner-merged catalog change | Required check failure |
| A closure record set or forged by an ordinary change | `units.yaml` and a closure file | Dependents of the unit read as `READY` in the map | Planner and plan reviewer | Not caught by a tool (Section 15) | None |
| Code that runs earlier in the job (a checkout script or an install step) replaces `yaml` in site-packages, which C10 accepts (T-2; D-22) | Pull request, through the runner's Python environment | The catalog test passes against a broken catalog if the catalog is also broken and the test is not changed | Repository owner | Owner-merge hold on the catalog (OD-3); the follow-up of D-22 | None |
| The CI step is skipped because no `plan`-class path changed | None | No run, and none is needed: neither the catalog nor `units.yaml` changed | n/a | n/a | None |

## 10. Observability and SLOs

Not applicable: no running service. The alternative is the required check
result on every pull request.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Required checks green on `main` | 100% | CI | Required check failure | None |

## 11. Security and Privacy

- **Assets and boundary.** The catalog and the standard are governance inputs.
  An unauthorized change to ownership data misleads planners; an unauthorized
  change to the standard or its validator weakens every later plan; an option line in
  a requirements file would let a pull request choose the package index that the test
  imports.
- **Controls.** Safe YAML loading only, through the strict loader L1; no catalog text is
  executed, rendered as markup or sent anywhere; the test makes no network call and
  writes nothing. The refusal step runs before the first install and fails on any backslash, any byte
  outside printable ASCII, TAB and LF, or the word `coding` in any letter case (all checked on the whole file), and any line of
  any of its three requirements files that is not a comment, a blank line or a pinned `name==version`
  requirement (an allowlist, checked after the first two). The refusal covers the three files `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` and `ansible/requirements-python.txt` (D-11). The `yamllint` install (CI line 162) names no file and runs after the refusal; it is unpinned and is a residual with an owner row (D-11, Section 15). The `-I` flag and C10 keep a
  module in the repository root or the working directory from shadowing PyYAML. A test-scope loader in `tests/` or at the root (`conftest.py`, `tests/__init__.py`) is refused before pytest starts (Section 3.1 (b0)), and `--import-mode=importlib` keeps `tests/` off `sys.path`; C10 guards `yaml` only, so the claim about other modules is limited to that (S7-3, S7-4). D.CSB.1 adds one refusal step, one test step
  and the path patterns of Section 3.1 (c) to the classifier; it adds no secret, permission or install
  beyond the existing install. D.CSB.1 and D.CSB.2 are owner-merged, and both get an
  independent security pass before merge.
- **Attacks the tests must show failing** (EG.CSB.1, EG.CSB.2): the catalog variants V1
  to V19, the environment cases E1 to E13 and the E2 variants 1 to 42 of Section 13; and, in EG.CSB.2, the packet cases P1 to P16 (with P3a to P3c), the baseline case B0, the citation cases C-a to C-g, the shadow case R1, and a 6.0.0 plan
  without the map heading, a malformed map, a 5.0.0 plan added after activation, a version
  string mismatch in the bundle, a copy of the 5.0.0 archive at another path, a changed packet with a non-active version, a renamed version row, and a packet without the words `plan` or `phase` in its name.
- **Not covered by a tool (residual, Section 15).** An agent-merged change to the catalog
  together with its test, merged against the owner-merge hold (O101 item (3)); a record-only ledger row that can
  stand as authority; a wrong but well-formed map; a closure record set by an ordinary change; code that runs earlier in the job replacing `yaml` in site-packages, which C10 accepts (T-2; D-22; the control is the OD-3 owner merge, which reviews the catalog diff that such an attack needs). Controls are the owner-merge hold (O101 item (3), continued by OD-3) and the plan
  review.
- No secrets, tenant data or credentials are read or written.

## 12. Migration and Compatibility

- Existing plans and packets do not change. The map is required only for a
  packet created or materially revised after the 6.0.0 activation; other
  packets keep the version in force at their latest approval (standard
  Section 12). A changed one with a non-active version needs a transition row (Section 8.3, M2).
- 6.0.0 is a major version because a required packet field changes the
  standard (Section 12). It adds the map requirement and nothing else
  (Invariant 6).
- The template's map is an unnumbered `###` under Section 6, so the sixteen
  numbered headings that `validate-plan-standard-v5.py` and
  `lint-plan-template.py` check stay.
- `lint-plan-template.py` finds the packet's version row by its key and decides by the first version token of its
  `Standard version` value (Section 8.3, M1 and M2), so plans approved under 5.0.0
  keep passing without the map.
- The activation follows standard Section 12 in full: archive the exact 5.0.0
  bytes, update the validator's version and activation checks with mutation
  tests, update every document in the Section 3.1 activation file set, and state in
  the ledger row the optional-profile roles it preserves.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.CSB.0 | The method defines the eight steps, the function template, the trace and the freeze so that an independent reviewer following it, on one pinned input set, gets the same function list; and each finding of the D1 passes 1 to 5 is closed by a named step | D.CSB.0; INV 3, 5, 8 | Specified to Coded | Static counts as in D1's EG1: each of the 8 steps defines inputs, outputs and a check that can fail; the ownerless case fails at Step 4; redefined terms counted; every one of the 119 attacks of Section 13.1 (the D1 pass 1 to 5 records, rows O102 and O104) is accounted for by a named step, including F-32 and F-33; a dry run on one unit's feature list by a reviewer separate from the builder gives the same IDs | static | No / reviewer independent of the D.CSB.0 builder | 8 of 8 steps; 0 redefined terms; 119 of 119 attacks of Section 13.1 accounted for at a named step (an attack the record marks as succeeding is blocked by a named step after the fix); F-32 and F-33 each blocked at a named step; dry-run IDs identical to the planner's | `eg0-method-review.md` | Changes to the method text | `PENDING` |
| EG.CSB.1 | The catalog test passes on the real catalog and fails each broken variant at its named check | D.CSB.1; INV 1-4 | Coded to Verified | `python3 -I -m pytest -q tests/test_capability_catalog.py` on the real catalog. Variants generated in a temporary directory, never committed: V1 unknown key (C1); V2 ownerless function (C3); V3 two owners (C3); V4 unknown owner unit (C3); V5 `WITHDRAWN` owner unit with an active function (C4); V6 active function depending on a withdrawn function (C5); V7 active function under a withdrawn or out-of-scope feature (C6); V8 dependency cycle (C7); V9 banned maturity key (C8); V10 F-gap removed (C9); V11 duplicate top-level key (L1); V12 duplicate key inside a function entry (L1); V13 anchor (L1); V14 alias (L1); V15 merge key (L1); V16 two functions with the same ID (C2); V17 duplicate `.nan` keys (L1); V18 `1` and `1.0` as keys (L1); V19 two YAML documents in one file (L1). Environment cases: E1 a root-level `yaml.py` in a scratch copy, which must pass under `-I` and fail the C10 assertion when the test is run without `-I`; E2 each of these scratch variants of a requirements file, which the refusal step must reject before any install: an `--index-url` line; a tab-led `--no-index` line; a tab-led `-f .` line; a space-led `-r other.txt` line; an option that starts on a backslash continuation line; a line with `@`; a line with `://`; a `name==version` line with an inline `--hash` option; a comment line ending in a backslash followed by an option line; a comment followed by an option line after each of the nine characters that `str.splitlines()` treats as a line boundary other than LF (CR, VT, FF, FS, GS, RS, NEL, U+2028, U+2029), nine variants; a non-breaking space (U+00A0) before an option line; a UTF-8 byte-order mark before the first line; a UTF-16 file with a byte-order mark. Revision 1.3.1 adds: an archive-suffix pin (`foo==x.zip`, `foo==1.0.tar.gz`, `foo==1.0.whl`), each with and without a file of that name in the working directory (six variants); a PEP 263 declaration `# -*- coding: utf-7 -*-` on line 1 with the payload `# x +AAo---index-url https://evil.example/simple`, and the same declaration on line 2 (two variants); a declaration on line 3 (one variant); `coding: cp037` with a pin, and a declared UTF-16 file (two variants); a root-level `re.py` run by a Python without `-I` (one variant); a pin with a trailing dot, `foo==1.0.zip.`, with and without the file (two variants); a pin ending in `+` (one variant). That is thirty-six variants in all. E3 is one further case: a `tests/yaml.py` that sets its own `__file__` to a site-packages path, which C10 must refuse before the import (N-1). The unmodified real files and a pinned line with a trailing comment must pass. Expected results: each variant is refused by the step, except the `re.py` variant, which the step accepts under `python3 -I` (the file is valid) and which shows the shadow when run without `-I`; the positive controls (the real files, a pinned line with a trailing comment, and `zipper==1.0`) pass. The harness is the step's own `run:` text: the test in `tests/test_capability_catalog.py` loads `.github/workflows/ci.yml`, finds the step named "Refuse option lines in pinned requirements", and runs its `run:` text with `bash` in a temporary working directory that holds one variant at a time (N-4; SR-12). The classifier, run locally on a scratch commit that changes only `docs/capabilities/` and on one that changes only `units.yaml`, sets `plan` both times. Revision 1.3.4 adds E2 variants 37 to 42, run by the same harness against the refusal step's text (variants 37 to 40 and 42 change `ansible/requirements-python.txt`, which the step now reads): 37, an `--index-url http://127.0.0.1:9/simple` line added to that file, refused at (a3) as an option line; 38, that file replaced by a symbolic link to `scripts/requirements-lint.txt`, a valid pinned file, refused at (a0) as a non-regular file; 39, `foo==1.0.whl` in that file, refused at (a3) as an archive suffix; 40, a `-r ansible/requirements-python.txt` line added to `scripts/requirements-plan-tests.txt`, refused at (a3) as an option line; 41, the step run with `python3` set to a scratch virtual environment whose pip is 24.3.1, refused at (a0) by the pip check; 42, a comment line `# coding` added to `ansible/requirements-python.txt`, refused at (a1) by the word check. Environment cases added by revision 1.3.4: E4 (S7-3; attack A3), a `tests/__init__.py` that places a `yaml` object in `sys.modules`, refused at (b0) before pytest starts. E5 (S7-3; attacks A2 and A4), a root-level `conftest.py` and, as a second variant, a `tests/conftest.py`, each placing a fake `yaml` in `sys.modules`, refused at (b0). E6 (S7-4; attack A7), a scratch copy of the catalog test with `import colorsys` at its top and a `tests/colorsys.py` that exits on import: under the flags of (b1) the test passes, because the standard `colorsys` is used; the same copy run without `--import-mode=importlib` fails, because the shadow is imported. E7 (S7-3), a scratch copy of the catalog test whose first statement is `import yaml`: C10 fails under its own name, because `yaml` is already in `sys.modules` at the pre-check. E8 (attack A6), a `.pytest.ini` in the scratch checkout whose `addopts` deselects the catalog test: under (b1) the test runs and is not deselected (one test passed, no deselected count), and a broken variant V2 fails at C3. E9 (S7-1, S7-2 and T-1, ordering and flags), two scratch copies of `ci.yml`: in one, a `pip` line is moved above the refusal step; in the other, the step "Install plan-test dependencies" keeps `python3 -m pip` without `-I`. The check also covers every `python3` command line of the plan steps that must carry `-I` (line 221, line 227, lines 231 and 235, and lines 246 to 248; D-9, D-12), so a copy with one of them without `-I` fails. The check, which the builder writes as a comparison of the line numbers of every line that calls pip as a command (`pip`, `pip3`, `python3 -m pip`, `python -m pip`) with the refusal step's line, plus a test that every such line starting with `python3` or `python` carries `-I`, fails each copy and names the line. E10 (S7-5 and S7-6, classifier), one scratch commit per form, each touching one file; the classifier must set `plan` for each. The forms are every pattern of Section 3.1 (c) in both forms: `docs/capabilities/x.yaml` and `docs/capabilities/sub/x.yaml`; `docs/verification/units.yaml`; `tests/test_capability_catalog.py`; `tests/x.py` and `tests/sub/x.py`; `tests/__init__.py`; `conftest.py`, `tests/conftest.py` and `sub/conftest.py`; `pytest.ini` and `sub/pytest.ini`; `.pytest.ini` and `sub/.pytest.ini`; `pyproject.toml` and `sub/pyproject.toml`; `setup.cfg` and `sub/setup.cfg`; `tox.ini` and `sub/tox.ini`; `x.pth` and `sub/x.pth`; `sitecustomize.py` and `sub/sitecustomize.py`; `usercustomize.py` and `sub/usercustomize.py`; `scripts/requirements-plan-tests.txt`; `scripts/requirements-lint.txt`; `docs/evidence/unit-1/closure1.md`; and the packet forms of (c2): `plans/d.md`, `docs/plans/b.MD`, `docs/plans/e.markdown`, `docs/plans/f.Md`, `README.MARKDOWN`, `notes/a.txt` and `docs/plans/g.RST` (D-28). E11 (T-1), a `pip/__init__.py` at the repository root that prints a marker: the step "Install plan-test dependencies" as changed by D.CSB.1 (d) installs pytest from site-packages and the marker does not print; the unchanged line (control) prints it. E12 (T-3, D-29), three runs of check (a0) with a `pip` script placed first on `PATH`: (i) a script in another directory that prints a different line fails at the directory check; (ii) a script in another directory that prints exactly the line that `python3 -I -m pip --version` prints fails at the directory check (the case that a version-only comparison passed in the security pass); (iii) the runner's own `PATH` passes. The builder records `sys.executable` and the resolved `pip` path in `eg1-catalog-test.md`. A `pip` written into the interpreter's own directory is the residual of D-22 and is not a case that passes. E13 (T-5), a `scripts/re.py` that exits 0, and a scratch lint script that appends `scripts/` with `sys.path.append` and imports a sibling module there: the sibling imports, `re` resolves to the standard library, and the real lint result is reported; a copy that uses `sys.path.insert` (the rejected option) fails the same check. The builder records whether `python3 -I -m pytest` collects the existing tests of the job | unit | Yes / gate-test session separate from the builder | Baseline passes; 19 of 19 catalog variants fail, each at its named check; E1, E3, E4 to E13 and the forty-two E2 variants behave as stated; the CI log of the D.CSB.1 head shows the refusal step, the test step and its result | `eg1-catalog-test.md` | Catalog, schema, loader or test changes | `PENDING` |
| EG.CSB.2 | 6.0.0 adds the map requirement and no other obligation; the validators, archive, adapters, ledger row and CI label agree; the diff touches only the activation file set of Section 3.1 | D.CSB.2; INV 6, 8 | Specified to Coded | Diff review against an allowlist written by the protected-path reviewer, not the D.CSB.2 builder, before the activation diff is opened, and committed in `eg2-activation-review.md`. Every changed hunk of the standard, template, build workflow, validators, archive, adapters and ledger row is listed under one of eight hunk classes: H1 the map requirement (standard Section 2 step 2 and Section 11); H2 the reviewer's reconstruction duty (part of the map requirement); H3 the template's map subsection; H4 the Expand and Preflight rules of `docs/build-workflow.md`; H5 the version, pin, archive and activation-row text; H6 the step label in `ci.yml`; H7 adapter text that restates the version; H8 the `-I` and selection lines of D.CSB.2 item (e). A hunk outside the eight classes fails. Obligation check: every added sentence that places a duty on a reader (a sentence containing `must`, `shall`, `required`, `requires`, `only`, `never` or `always`) sits in H1 to H4, or the check fails and names the sentence. Role-preservation check: the activation ledger row names the same optional-profile roles as `docs/governance/agent-team-execution-profile-v5.md` at blob `eb7ba5524dda5486ccbd892b20b6ff0e81814cb2`, and adds none; insertion test with 3 variants written by a session separate from the builder, each hiding one extra obligation (a duty, a condition, an implied requirement without a keyword); the Build Preflight walkthrough: a BLOCKED row whose blocker closes after approval is confirmed, not built; a closure regression is a stop; `lint-plan-template.py` baseline and mutations: a 6.0.0 plan without the map heading fails `MAP_MISSING`; with the heading but no body row fails `MAP_EMPTY`; heading outside Section 6 fails `MAP_MISPLACED`; wrong header columns fail `MAP_COLUMNS`; `N/A` with empty or placeholder reason fails `MAP_NA_REASON`; `N/A` with a reason passes; a body row passes; a blank body row fails `MAP_ROW_CELLS`; `maybe` in `Ready now?` fails `MAP_ROW_CELLS`; a `BLOCKED` value with no reason fails `MAP_ROW_CELLS`; a commented map table fails `MAP_MISSING`; a packet named without `plan` or `phase`, with the sixteen headings and no map, fails `MAP_MISSING`; a packet under `docs/evidence/`, `docs/plans/planning-standard.md` and `docs/plans/capability-catalog.md`, each with the sixteen headings, a `Standard version` row of `2.0.1` and no map, fails `VERSION_NOT_ACTIVE` (N-3); a changed packet declaring 5.0.0 after activation fails `VERSION_NOT_ACTIVE` unless it cites a transition row, and passes with one; a renamed row (`Standard version and status`) is detected and its packet fails the map rules; sixteen headings with no version row fail `VERSION_ROW_MISSING`; a value with no token fails `VERSION_TOKEN_MISSING`; an `N/A` with a 10-character reason passes M4 (the residual of Section 15); a 5.0.0 plan without the map passes; `9.9.9` declared after activation fails `VERSION_NOT_ACTIVE`; a 5.0.0 plan added after activation fails `VERSION_NOT_ACTIVE`; a changed packet declaring 2.0.1 fails `VERSION_NOT_ACTIVE` unless it cites a transition row, and an unchanged one is not read; the archive pair of Section 3.1 (the exact path passes; another path fails with `ARCHIVE_PATH`; removing the exact-path entry fails the positive test); bundle validator baseline and mutations (wrong version string fails; changed pinned file fails); archive equals the 5.0.0 blob `8169dcdade9ced443df1def69cd6fd0541961706` (the standard at `origin/main`); role-preservation check of the ledger row; all required checks on the head | static | Yes / owner and protected-path reviewer | Zero obligations beyond the map requirement; 3 of 3 insertions found; the diff touches only the Section 3.1 set; each mutation fails with its named code; archive bytes equal; roles stated; all required checks `success` | `eg2-activation-review.md` | Any later change to the standard or template | `PENDING` |
| EG.CSB.3 | A map written by hand for one real unit can be reproduced by an independent reviewer from the catalog and `units.yaml` at one pinned commit | D.CSB.2; INV 5, 9 | Specified to Coded | Order: D2 seed merged; then unit 57 catalog entries merged; then the dry run, before the activation merges. A planner fills the map for one unit (unit 57 File Manager is the candidate) with catalog entries and records the commit SHA. A reviewer who did not see that map checks out the same SHA and fills it independently from the two files and the template. The unit chosen, or a variant that the reviewer approves in writing before the planner fills the map (the approval names the unit and each case's function and dependency IDs, in `eg3-dry-run-map.md`), must contain: at least one function that depends on another function of the same unit (the internal ordering case, which must be `READY` with an ordering note when its other conditions hold); one dependency on another unit that is not `CLOSED`; one `proposed` owner; and one case in which an own-unit dependency is blocked by an external unit that is not `CLOSED`, which must come out `BLOCKED` naming both; and a fixture case (a scratch copy of `units.yaml` with the unit's state set to `DEFERRED`), in which every row comes out `BLOCKED` naming that state | static | No / reviewer independent of the planner | Both maps cite the same SHA; READY and BLOCKED agree on 100% of rows, including the own-unit blocked case; PASS requires 100% agreement after at most one fix round of the template text; any disagreement after that round is a no-go and the result is FAIL; a go or no-go is recorded | `eg3-dry-run-map.md` | Template map text changes | `PENDING` |

**Revision 1.3.4, 1.3.5 and 1.3.6 cases for EG.CSB.2** (cases P3b, P3c, P10, C-f and C-g are added by revision 1.3.5; P11 to P16 and B0 by revision 1.3.6) (static; each case is a scratch repository holding one changed file, and the stated result is the required result; the same cases run on the D.CSB.2 head):

- P1 (S7-6): a packet whose version row reads `**Standard version**` and declares 2.0.1, with no map, fails `VERSION_NOT_ACTIVE`. P2: the same with `<span>Standard version</span>` in the first cell fails the same way. P3: the same with `Standard&nbsp;version` in the first cell (an HTML entity) fails the same way. P3a: the P1 row written without leading pipes (`**Standard version** | 2.0.1`) fails the same way. P3b (S7-6): `| <span>Standard</span> version | 2.0.1 |` fails `VERSION_NOT_ACTIVE`. P3c: `| Standard<!-- x --> version | 2.0.1 |` fails the same way. P10: a bullet line `- Standard version: 2.0.1` with no pipe, and no map, fails `VERSION_NOT_ACTIVE`. P11 (T-6, X1): fifteen undotted headings and a version row in the third cell, `| Plan | x | Standard version | 2.0.1 |`, with no map, fail `VERSION_NOT_ACTIVE` (the key is found in any cell). P12 (T-6, X3): `| Ｓtandard version | 2.0.1 |` with a fullwidth first letter fails `VERSION_NOT_ACTIVE` (NFKC). P13 (T-6, X4): `| Ѕtandard vеrsion | 2.0.1 |` with a Cyrillic capital letter and a Cyrillic `e` fails `VERSION_NOT_ACTIVE`, and a Greek iota in `versιon` is found the same way (`CONFUSABLES`). P14 (T-6, X5): a fence whose closer is indented, then the version row, then a column-zero fence, fails `VERSION_NOT_ACTIVE`, because the key is read on the raw text. P15 (T-6, X6): an inline code span `<!--` before the version row and `-->` after it fails `VERSION_NOT_ACTIVE`, because comments are not removed for detection. P16 (T-7): a packet under `docs/plans/` changed from a regular file to a symbolic link is selected (`ACMT`) and the lint fails with `PACKET_NOT_REGULAR`; a `.txt` packet `notes/a.txt` and a `.rst` packet `docs/plans/g.rst`, each declaring 2.0.1, are selected and fail `VERSION_NOT_ACTIVE`. B0 (T-8, D-27): the builder runs M0 over every tracked `.md`, `.markdown`, `.txt` and `.rst` file at the D.CSB.2 base and records in `eg2-activation-review.md` each file that M0 matches, the current `is_plan()` decision and the new decision; `AGENTS.md`, which M0 must not match, is listed with the result that it is not a packet and that a change to it passes the lint. The planner's scratch scan at `origin/main` (not evidence) found 13 files with the key at the start of a cell and 30 files under `docs/` with sixteen headings (counted without the CommonMark fence rule, so the builder's count may differ); the owner accepts or fixes each file that is newly matched.
- P4 (S7-6): sixteen undotted headings (`## 1 Objective` to `## 16 Evidence Manifest`) and no version row fail `VERSION_ROW_MISSING`. P5 (a stated boundary, not a pass): fifteen undotted headings and no version row are not a packet, so no M-rule runs; this boundary is the residual of Section 15.
- P6 (S7-6): `plans/d.md`, outside `docs/`, declaring 2.0.1, is selected by the CI pathspec and fails `VERSION_NOT_ACTIVE`. P7: `docs/plans/b.MD` and `docs/plans/e.markdown`, each declaring 2.0.1, are selected and fail the same way. P8: a packet renamed from `docs/plans/x.md` to `docs/plans/y.md` in the change is selected (under `--no-renames` its new name is an addition) and fails the same way. P9: a file named `docs/plans/capability-catalog.md` with the sixteen headings and no version row fails `VERSION_ROW_MISSING`, because a file name exempts nothing.
- C-a (S7-7): a changed packet declaring 2.0.1 and citing `O999`, which has no row, fails `VERSION_CITATION_INVALID`. C-b: the same packet citing `O90`, a row that does not name it, fails `VERSION_CITATION_INVALID`. C-c: the same packet citing a row that the same change adds to `docs/evidence/gate-ledger.md` fails `VERSION_CITATION_INVALID`, because the base commit has no such row. C-d: the same packet citing a base row that names it passes M2 and, without a map, fails `MAP_MISSING`, so the citation does not exempt it. C-e: the same packet with a map passes. C-f (S7-7): the packet `docs/plans/a.md`, declaring 2.0.1 and citing `O90`, where the base row names only `docs/plans/a.md.old`, fails `VERSION_CITATION_INVALID` (the match is by whole token). C-g: the same packet and citation, run without `--base`, fails `VERSION_CITATION_NO_BASE`; run with `--base` set to the base commit, it passes M2 and, with a map, passes M3.
- R1 (S7-2): a `scripts/re.py` that exits 0, beside a packet that fails the real lint, makes `python3 scripts/lint-plan-template.py <packet>` exit 0 (attack A10), and `python3 -I scripts/lint-plan-template.py <packet>` exits 1, the CI command line of item (e).
- H8 (S7-2, S7-6, S7-7): each changed line of item (e), including the two `--base "$base"` arguments, and of the two selection lines is hunk class H8, and the allowlist lists each of them. The classifier change of item (c2) is a hunk of `.github/scripts/classify-ci-changes.sh` under the D.CSB.1 review, not of this class. A `-I` line that is missing from the diff, or a selection line that keeps `docs/*.md` only, fails the review.

### 13.1 D1 attack set (EG.CSB.0)

Attacks are cited as pass number and ID (for example `5:A10`). Each row pins the
pass record by blob at commit `753e22e1` (the pass 4 record is also at PR #716
commit `d8894520`, which has the same blob).

| Pass | Record (`docs/evidence/capability-spec-cs1/`) | Blob at `753e22e1` | Attack IDs | Count |
| --- | --- | --- | --- | --- |
| 1 | `eg1-method-review-pass1-2026-10-21.md` | `a49216c4d4a7bc5f14c58fc278fe1aa4a28b2307` | A1 to A15 | 15 |
| 2 | `eg1-method-review-pass2-2026-10-21.md` | `4fb95fe930507fb92aa35af04498867f6955cc17` | A1 to A21 | 21 |
| 3 | `eg1-method-review-pass3-2026-10-21.md` | `5e3f431ee1216535f9cd7d1d8cc3b8fcf3c95332` | A1 to A26 | 26 |
| 4 | `eg1-method-review-pass4-2026-10-21.md` | `349e065484824be569fed2434fa6af15d799e2ca` | A1 to A26 | 26 |
| 5 | `eg1-method-review-pass5-2026-10-21.md` | `6dd228465732ddb6be5bc7c33dcc086ac1f4b02b` | A1 to A31 | 31 |
| Total | | | | 119 |

The threshold is 119 of 119. `eg0-method-review.md` gives, for each attack, the
record's result and the named step of the new method text that handles it. An
attack the record marks as succeeding must be blocked by a named step after the fix;
an attack the record marks as blocked or as passing by design must stay handled at
its named step.

All evidence files are under `docs/evidence/capability-spec-cs1b/`.

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.CSB.0 / `docs/capability-specification-method.md` | D.CSB.0 builder (to be named) | Platform Architecture | Reviewer separate from the D.CSB.0 builder | Agent merge under `AGENTS.md` after review | `PENDING` |
| EG.CSB.1 / `tests/test_capability_catalog.py` and the refusal step | D.CSB.1 builder (to be named) | Platform Architecture | Session separate from the D.CSB.1 builder | Repository owner (merge) | `PENDING` |
| EG.CSB.2 / `tests/test_lint_plan_template.py`, `tests/test_validate_plan_standard_v5.py` | D.CSB.2 builder (to be named) | Platform Architecture | Session separate from the D.CSB.2 builder | Repository owner (merge) | `PENDING` |
| EG.CSB.2 / standard, template, validators, adapters | D.CSB.2 builder (to be named) | Platform Architecture | Protected-path reviewer separate from the builder | Repository owner (merge) | `PENDING` |

The owner and agents may share one GitHub account, so independence is shown by
separate sessions, models where practical, and review records. Validators do
not yet check these identity combinations (exception D, O90).

## 14. Rollback

- **D.CSB.0:** revert its document pull request. It holds no state. Revert it only
  before D2 merges; after D2 merges, a method change is a successor revision of this
  packet and of D2.
- **D.CSB.1:** revert its pull request (owner merge; each push needs the owner's
  authorization because it touches `.github/`). Nothing else reads the test. A revert removes the refusal step and reopens SEC6-1 (High, Section 15), so it needs the owner's acceptance row or a successor control first.
- **D.CSB.2:** after the activation, rollback is a reviewed successor decision
  and change (standard Section 12): a pull request that restores the 5.0.0 text
  from the archive, reverts the validator and adapter changes, and a ledger row that
  supersedes the activation row. Packets created under 6.0.0 keep their map section;
  the 5.0.0 validator ignores it. Verification: the required checks pass on the
  revert head and a 5.0.0 packet fixture passes.
- Before the activation merges, withdraw the pull request.
- Revert order: D.CSB.2 first, then D.CSB.1, then D.CSB.0. Each can be reverted
  alone: D.CSB.2 does not read the catalog test, and the method is read by nothing
  before D2 merges.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Map content is not machine-checked (OD-1; exception OD-2) | Medium | Plan reviewer reconstructs the map from the same commit, as a duty of the map requirement; EG.CSB.3 dry run | Repository owner | 2027-01-31 | Selector plan |
| Catalog and test edited together by an agent merge; a record-only ledger row can stand as authority | Medium | Owner-merge hold on `docs/capabilities/` and `tests/test_capability_catalog.py` (O101 item (3), continued by OD-3). The hold is a text rule that nothing enforces mechanically. Accepted as a residual by D-7: branch protection on `main` requires no approval and no code-owner review | Repository owner | Ends when the selector plan merges or code-owner review is on for `docs/capabilities/`; OD-3 expiry 2027-01-31 | Selector plan |
| No pilot before the map is required | Medium | EG.CSB.3 dry run; the first packet after 6.0.0 is reviewed for map usability; a no-go there reopens the template text by a successor change | Platform Architecture | 2027-01-31 | First packet after 6.0.0 |
| The CI wiring of D.CSB.1 is a `.github/` change: a refusal step, a test step and classifier patterns, so it costs owner-authorized pushes and an owner merge | Low | Kept to those steps and patterns; the refusal step is the first check of the job. A pull request that edits `ci.yml` runs its own refusal step, so the refusal does not protect it; the protection rests on the owner merging `.github/` changes (`AGENTS.md`; D-10) | Repository owner | n/a | D.CSB.1 |
| A unit set `CLOSED` by an ordinary change, with a `closure*.md` file, makes its dependents `READY`; the map cannot tell a true closure from a false one | Medium | Closure is outside this plan's controls: the unit closure process governs `CLOSED`, and Preflight rechecks the closure record at build time (Section 8.1). The owner-merge hold extends to `docs/verification/units.yaml` and closure files (D-2) | Repository owner | 2027-01-31 | Selector plan, or the owner's extended hold |
| The yamllint install (CI line 162) is unpinned. It names no file, runs after the refusal (E9) and takes no text from the checkout, so only an owner-merged change to `ci.yml` can alter it (D-11, narrowing D-5 to this install) | Low | Ordering by the refusal; the owner merges `ci.yml` (D-10) | Repository owner | 2027-01-31 | Owner row to pin `yamllint` with a verified version |
| Packet detection leaves unchecked a file with neither the version key nor sixteen numbered headings (P5, a stated boundary) | Low | The reviewer reads every changed document that the reviewer treats as a plan; M0 covers every form with the key or the full heading set (D-15) | Plan reviewer | 2027-01-31 | Selector plan, or an owner change to M0 |
| The test-scope loader refusal lists `conftest.py` and `tests/**/__init__.py`. A later loader kind (a plugin entry point, a `sitecustomize.py` in the checkout) needs a list change, which is owner-merged | Low | `-c` and `--noconftest` ignore configuration and conftest files; the OD-3 hold covers the listed files (D-13, D-14) | Repository owner | n/a | D.CSB.1 review, then any later change to the list |
| The pip set of the refusal (24.0, 25.0.1, 25.2, 25.3) is a tested set. A runner whose pip is outside it fails closed until a recorded run adds the version (D-17) | Low | Fail-closed assertion; the builder records CI's pip in `eg1-catalog-test.md` | Repository owner | n/a | D.CSB.1 evidence |
| Code that runs earlier in the job (a checkout script, an install step) can replace `yaml` in site-packages, and C10 accepts the replacement (T-2; D-22). `PATH`, `GITHUB_PATH` and `GITHUB_ENV` are part of the same residual. Whether the runner's user can write to site-packages is ASSUMED | Medium | The owner-merge hold on the catalog and its test (OD-3), which reviews the catalog diff such an attack needs; the planned follow-up moves the test before any checkout script or into a job with none | Repository owner | 2027-01-31 | D-22 follow-up plan, with its trigger (the first catalog change merged after 6.0.0, or a second residual of this kind) |
| A sentence that begins with `Standard version` is read as a packet line, so a document that is not a packet fails `VERSION_TOKEN_MISSING` or `VERSION_ROW_AMBIGUOUS` (fail-closed false positive) | Low | The author rewrites the sentence; the reviewer sees the failure in CI (D-19) | Plan reviewer | n/a | First packet after 6.0.0 |
| `ansible-core==2.21.4` metadata (whether it bounds the PyYAML that line 167 would replace) is UNKNOWN: the index the security pass of revision 1.3.4 could reach stopped at 2.19.14 | Low | The security pass checked the yamllint 1.38.0 metadata (no PyYAML bound, for that one version); the builder records the ansible-core metadata in `eg1-catalog-test.md` | Repository owner | n/a | D.CSB.1 evidence |
| Packets in formats other than `.md`, `.markdown`, `.txt` and `.rst` (for example `.adoc` or `.html`) are outside the packet rule (D-28). The standard does not define a packet format, and Invariant 6 keeps this plan from adding one | Low | The owner decides whether the standard names the formats (open item 4 of the record of revision 1.3.5) | Repository owner | 2027-01-31 | Owner decision on the standard |
| Files under `docs/` that the sixteen-heading fallback (D-27) newly matches, found by case B0 | Low | The owner accepts the list in `eg2-activation-review.md` before D.CSB.2 merges, or fixes each file | Repository owner | n/a | D.CSB.2 review |
| M2 fails closed: a typo fix to a packet written under an older version needs a transition row | Low | The owner chooses the fail-closed rule as written or material revisions only (Owner items) | Repository owner | 2027-01-31 | Owner decision |
| N/A accepted for any reason of 10 characters (M4) | Low | The plan reviewer checks that the catalog has no entry owned by the unit (EG.CSB.2 case) | Plan reviewer | n/a | First packet after 6.0.0 |
| `lint-plan-integrity.py` checks nothing for v5 plans (it parses only the old table widths; the 13- and 11-column v5 tables are skipped) | Low | Known gap; the presence rules of D.CSB.2 do not depend on it | Platform Engineering | Outside this plan | Row O90 validators |
| `READY` goes stale, or a reviewer reads it as permission to build | Low | Snapshot SHA and pinned closure records in the map; Invariant 9; Preflight rechecks closure; BLOCKED rows are outside approved scope | Planner and Builder | n/a | First packet after 6.0.0 |
| ID immutability and base comparison are not machine-checked (revision 2.3.2 P4 dropped) | Low | Reviewer and owner at merge | Repository owner | Selector plan | Selector plan |
| AGENTS 2.1 Section 14 caps conflict with standard Sections 7 and 10 (T2-19 of the Tier 2 pass 1 record). The planning standard ranks above `AGENTS.md` (Section 0) | Low | Reported only; this plan does not correct AGENTS 2.1 | Repository owner | n/a | Owner correction to AGENTS 2.1 |
| Owner notes, no action in this plan: AGENTS 2.1 header status (T2-25); draft pull requests get no test result (T2-26); `-I` for pre-existing `python3` steps (T2-27; deferred for the steps this packet does not change, because changing them alters CI steps outside this packet, Section 3.2, so the follow-up needs an owner row. The steps this packet changes are the pytest step (D.CSB.1 (d)) and the five lint steps of D.CSB.2 item (e), so the exposure that remains is the other `python3` steps of the job (the T2-6 exposure)) | Info | Recorded only | Repository owner | n/a | Owner decision |
| **Deferred: selector and catalog validator CI plan.** Trigger: a plan reviewer or builder records a map error in two packets, or hand-filling takes longer than a reviewer's pass; the plan must be designed against real code with its own reviews | n/a | Carried findings of the table below are inputs to it | Platform Architecture | 2027-01-31 | Separate plan |

**Carried findings.** Row O101 carries the findings of passes 11 and 12 of revision
2.3.2. Each finding below has one status. "UNCONFIRMED" means the finding is not
reproduced against this plan; it is not an assumption. Expiry 2027-01-31 is the
expiry of the deferred plan.

| Finding | Source and summary | Status | Owner | Expiry | Compensating control | Closure condition |
| --- | --- | --- | --- | --- | --- | --- |
| R6-1 | Tier 2 pass 11; Medium, material. P5 requires a `change_ref` that names the function ID of a base-ledger decision row | Deferred: P5 is not built here (Section 3.2) | Platform Architecture | 2027-01-31 | OD-3 owner merge of catalog changes | The selector plan designs P5 against real rows, or an owner row closes it |
| R6-2 | Tier 2 pass 11; Medium, material. P5 checks only that the `change_ref` differs from its base value, not that it is fresh per change | Deferred: P5 | Platform Architecture | 2027-01-31 | OD-3 owner merge of catalog changes | The selector plan designs P5's freshness check, tested with adversarial rows |
| R6-3 | Tier 2 pass 11; Low. P1 size and line-length limits have no numbers or headroom | Deferred: P1 | Platform Architecture | 2027-01-31 | None needed while P1 is not built | The selector plan sets limits against the real ledger |
| R6-4 | Tier 2 pass 11; Low. A table break and an indentation in revision 2.3.2 | Does not apply: text of revision 2.3.2 only; this packet's manifest is new | Platform Architecture | n/a | n/a | Closed as not applicable |
| R6-5 | Tier 2 pass 11; Low. The sentence on how passes 11 and 12 were started can be read two ways | Does not apply to this packet: its reviews start in fresh sessions under `AGENTS.md` (Section 16) | Repository owner | n/a | Section 16 | Owner may state the rule for parent passes; no action here |
| R6-6 | Tier 2 pass 11; Low. The P4 base-SHA assumption was not verified | UNCONFIRMED: P4 is not built here | Platform Architecture | 2027-01-31 | None needed while P4 is not built | The selector plan verifies the P4 assumption |
| R6-7 | Tier 2 pass 11; Low. A WITHDRAWN owner unit | Closed in this plan: check C4 and variant V5 | Platform Architecture | n/a | Check C4 | Closed |
| R6-8 | Tier 2 pass 11; Low. The P11 command rule is satisfied by any shell command line | Deferred: the CI isolation steps are not built here | Platform Architecture | 2027-01-31 | None needed while those steps are not built | The deferred plan states the `-I` rule for every Python invocation |
| R6-9 | Tier 2 pass 11; Info. The 2.3.1 disposition wording still reads as current | Does not apply: superseded text of revision 2.3.2 | Platform Architecture | n/a | n/a | Closed as superseded |
| SEC6-1 | Security pass 11; High, material. `pip install` reads the requirements files before any pin check, and the files can carry a package index | Addressed in revision 1.3.1: the refusal step (D.CSB.1 part a) checks bytes, backslashes, the word `coding`, archive suffixes, the version's last character and line form before the first install, and attack E2 tests it. Revision 1.2.0 was bypassable (SR-1, SR-2; record `docs/evidence/capability-spec-cs1b/plan-security-pass-2026-10-22.md`); revision 1.3.0 answered those two. The security pass on head `44267688` (commit `cac1b88e`, branch `cs1b-sec-pass-rev130`) found the coding-declaration bypass (F-1) and the archive-suffix case (F-2), which revision 1.3.1 answers. The security pass on revision 1.3.1 (commit `2515c789`, branch `cs1b-sec-pass-rev131`) found the C10 origin gap (N-1), the trailing-dot case (N-2) and the M0 exclusions (N-3); revision 1.3.2 answers them, and the OD-3 scope extension of N-1 is decision D-1. The Ansible install is refused by the step (D-11); the `yamllint` install is a residual with an owner row (D-11, narrowing D-5). SR-3 (package names are not checked) is accepted as a residual (D-6, expiry 2027-01-31). Revision 1.3.4 answers the security pass on revision 1.3.2 (S7-1 to S7-9, Document Control change list): the Ansible install is refused too (D-11), the test step refuses the loaders that run before C10 (D-13), and the pip version is asserted (D-17); the yamllint residual is in Section 15. Open until a security pass by a session other than the planner of revision 1.3.0 confirms the control on the revised head | Repository owner (acceptance); Platform Architecture (control) | n/a: closes at the security pass on the head | Refusal step before install; the `-I` test step | EG.CSB.1 E2 passes; the security pass confirms; the owner's acceptance row, if any risk remains, is merged. Until then D.CSB.1 is blocked from merge |
| SEC6-2 | Security pass 11; Medium, material. The packet route of P5 accepts the catalog itself, and the packet is named by a file the same change can edit | Deferred: P5 | Platform Architecture | 2027-01-31 | OD-3 owner merge of catalog changes | The selector plan closes the route |
| SEC6-3 | Security pass 11; Medium, material if it applies. The isolated environment's location is unstated | Not triggered by this plan: it creates no isolated environment, and its tests run under `-I` in the checkout | Platform Architecture | 2027-01-31 | Not needed here | The deferred plan states the location and checks it |
| SEC5-2 | Security pass 5 (parent); Low, not material. P5 route 2 accepts any file in the repository, which is wider than the owner's wording | Deferred: P5 | Platform Architecture | 2027-01-31 | OD-3 owner merge of catalog changes; the OD-4b note of the parent | The selector plan restricts route 2 to unit packet or plan files, or the owner accepts the wider route in a binding note |

**Disposition of the findings carried by row O101.** The table above is the
disposition. The findings of revision 2.3.2 concern properties P1 to P15 and the
CI isolation steps (D3 to D5), which this plan does not build; they move to the
deferred plan. The finding SEC6-1 is the one that touches this plan's install path,
and this revision addresses it (D.CSB.1).

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg0-method-review.md` | D.CSB.0/EG.CSB.0 | 1.3.6 | static | pending | repository | pending | reviewer separate from the builder | the method's counts, the attack list of passes 1 to 5 and the dry run | pending | repository lifetime | `PENDING` | text only; no executable form |
| `eg1-catalog-test.md` | D.CSB.1/EG.CSB.1 | 1.3.6 | unit | pending | GitHub Actions, Python 3.12 | pending | gate-test implementer | `python3 -I -m pytest -q --noconftest --import-mode=importlib -c <empty ini> tests/test_capability_catalog.py`; 19 catalog variants, E1 to E10 and the 42 E2 variants; the CI pip version | pending | repository lifetime | `PENDING` | form only, not meaning |
| `eg2-activation-review.md` | D.CSB.2/EG.CSB.2 | 1.3.6 | static | pending | protected `main` | pending | protected-path reviewer | diff, allowlist, insertion test, validator and presence mutations, checks on head | pending | repository lifetime | `PENDING` | document, validator and label edits only |
| `eg3-dry-run-map.md` | D.CSB.2/EG.CSB.3 | 1.3.6 | static | pending | repository | pending | independent reviewer | two independent maps at one commit SHA compared | pending | repository lifetime | `PENDING` | one unit only |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Tier 2 pass 1 (Tier A cap 11) | Reviewer (Tier 2) | Full Context Review | blob `b320ee5825b8264e8dac101f0e5fa15aaebbba5a` (revision 1.0.0) | `f810a00c5aa31caf5e05ad69fe5b25e7404958bf` | Fresh session, not the planner; authored no fix | Revision 1.0.0 | Eighteen material (T2-1 to T2-18); T2-1 to T2-27 applied in revision 1.1.0 by the planner, 12 only partly (pass 2 record, Section 1) | N/A | `REQUEST CHANGES` | 2026-10-21 | `docs/evidence/capability-spec-cs1b/plan-review-tier2-1-2026-10-21.md` |
| 2 | Tier 2 pass 2 (Tier A cap 11) | Reviewer (Tier 2) | Full Context Review of the frozen revision 1.1.0 head | blob `8820cd21cbb20125b613c3a72e4d5aa187dd4593` (revision 1.1.0) | `d6c66c96a642a43ab3c5ab088e4fbf22e42984d1` | Fresh session; took part in no earlier pass for this packet; authored none of revision 1.1.0 | Revision 1.1.0 | 29 findings, P2-1 to P2-29: 16 material (P2-1 to P2-16), 13 low; attacks AT-1 to AT-42 | N/A | `REQUEST CHANGES` | 2026-10-22 | `docs/evidence/capability-spec-cs1b/plan-review-tier2-2-2026-10-22.md` |
| 3 | Security pass 1 (counted in the Tier A review cap of 11) | Security Reviewer | Full security pass of the frozen revision 1.2.0 head | blob `e0aed3f82ab1519b811dff819d740648a8de94ec` (revision 1.2.0) | `23a2af8af230773befa9375bdd2e9278a0b7df7a` | Fresh session, `claude-haiku-5-5`; session id not confirmed; separate from Seq 1 and Seq 2; the planner of revision 1.3.0 also wrote the security record cited in Document Control, so it is not an independent check of revision 1.3.0; authored none of revision 1.2.0 | Revision 1.2.0 (the allowlist text; the pass on revision 1.1.0 does not cover it) | SR-1 to SR-12: 2 High (SR-1, SR-2), 4 Medium (SR-3 to SR-6), 6 Low (SR-7 to SR-12). `REQUEST CHANGES`. SR-1 and SR-2 answered by revision 1.3.0; the rest open | N/A | `REQUEST CHANGES` (stale for revisions 1.3.0 to 1.3.3: any packet change makes the verdict stale) | 2026-10-22 | `docs/evidence/capability-spec-cs1b/plan-security-pass-2026-10-22.md` (commit `b37f6212`) |
| 4 | Tier 2 pass 3 (Tier A cap 11; the next pass) | Reviewer (Tier 2) | Full Context Review of the frozen revision 1.3.6 head | pending | pending | Fresh session that took part in no earlier pass for this packet (passes 1 and 2 and the security passes excluded); authored none of revision 1.3.6 | Revision 1.3.6 | pending | N/A | `PENDING` | pending | pending |
| 5 | Security pass 2 (counted in the Tier A review cap of 11) | Security Reviewer | Full security pass of the frozen revision 1.3.0 head | blob `59d07bf5d62ae275d71c54dda8797d4b6a4e2d93` (revision 1.3.0) | `442676881ec5f6e9c638ca42d7677f052b871e95` | Fresh session `cs1b-sec-rev130` (`local_49174d3c-6f37-4885-92b7-0716b798f75f`), started at the owner's request; separate from the planners of revisions 1.3.0 and 1.3.1 and from the Seq 3 reviewer | Revision 1.3.0: SR-1 closed and SR-2 boundaries closed; F-1 to F-13 raised | F-1 (High); F-2, F-3, F-4, F-6, F-7, F-11 (Medium); F-5, F-8, F-9, F-10, F-12, F-13 (Low). `REQUEST CHANGES` | N/A | `REQUEST CHANGES` (stale for revisions 1.3.0 to 1.3.3) | 2026-10-22 | `docs/evidence/capability-spec-cs1b/plan-security-pass-rev130-2026-10-22.md` on branch `cs1b-sec-pass-rev130` (commit `cac1b88e`) |
| 6 | Security pass 3 (counted in the Tier A review cap of 11) | Security Reviewer | Full security pass of the frozen revision 1.3.1 head | blob `2ea200f15efea2377e59dccbe3dd529240164426` (revision 1.3.1) | `d39ae395cb054da83490b956d04812eed13a3057` | Fresh session `cs1b-sec-rev131` (`local_215315bd-acde-459c-9e81-f437e873c066`); separate from the planners of revisions 1.3.0 to 1.3.2 and from the Seq 3 and Seq 5 reviewers | Revision 1.3.1: closure of F-1, F-2, F-3, F-5, F-8, F-13 and the E2 variants | N-1 (Medium, C10 origin), N-2 (Low, trailing dot on Windows), N-3 (Medium, M0 exclusions); N-4 to N-7 (Low, text); F-4 widened by N-1; `REQUEST CHANGES` | N/A | `REQUEST CHANGES` (stale for revisions 1.3.1 to 1.3.3) | 2026-10-22 | `docs/evidence/capability-spec-cs1b/plan-security-pass-rev131-2026-10-22.md` on branch `cs1b-sec-pass-rev131` (commit `2515c789`) |
| 7 | Security pass 4 (counted in the Tier A review cap of 11; reserved) | Security Reviewer | Full security pass of the frozen revision 1.3.2 head `93ac761d4328c225fd88572f4e70cb3c1b581a77` | pending | pending | Fresh session `cs1b-sec-rev132` (`local_ce3d0058-bd60-4395-b147-adfa4cddbeef`), if its record lands; the result is stale for revision 1.3.3 and is not a pass of revision 1.3.3 | Revision 1.3.2: closure of N-1 to N-3 | pending | N/A | `PENDING` | pending | pending |
| 8 | Security pass 5 (counted in the Tier A review cap of 11; reserved) | Security Reviewer | Full security pass of the frozen revision 1.3.3 head | pending | pending | Fresh session; not the planner of revision 1.3.3; not the author of Seq 3, 5, 6 or 7 | Revision 1.3.3: decisions D-1 to D-10 and planner fixes items 11 to 16; status of the rest | pending | N/A | `PENDING` | pending | pending |
| 9 | Security pass 6 (counted in the Tier A review cap of 11) | Security Reviewer | Full security pass of the frozen revision 1.3.4 head | blob `ce31fdc3dbd777139687158c8b78baacd0946f77` (revision 1.3.4) | `aabe84c61c9646ce9d491748a0a45272d390fa22` | Fresh session, `claude-haiku-5-5`; separate from the planners of revisions 1.3.4 and 1.3.5 | Revision 1.3.4: closure of S7-1 to S7-9 and decisions D-11 to D-17 | S7-1 to S7-5, S7-8 and S7-9 closed as written; S7-6 and S7-7 open; T-1, T-2, T-3 and T-5 new | N/A | `REQUEST CHANGES` (stale for revision 1.3.5) | 2026-10-22 | `docs/evidence/capability-spec-cs1b/plan-security-pass-rev134-2026-10-22.md` on branch `cs1b-sec-pass-rev134` (commit `5b919596`) |
| 10 | Security pass 7 (counted in the Tier A review cap of 11) | Security Reviewer | Full security pass of the frozen revision 1.3.5 head | blob `6062d310555e4f1e5450eec17d14653124c7ee4f` (revision 1.3.5) | `c2836255513cf4fb5483888619dae73baf77eed7c` | Fresh session, `claude-haiku-5-5`; separate from the planners of revisions 1.3.5 and 1.3.6 | Revision 1.3.5: closure of S7-6, S7-7, T-1, T-3 (open), T-5, and T-2 as a residual | S7-6, S7-7, T-1, T-2 (residual), T-5 closed as written; T-3 open; T-6, T-7, T-8 new | N/A | `REQUEST CHANGES` (stale for revision 1.3.6) | 2026-10-22 | `docs/evidence/capability-spec-cs1b/plan-security-pass-rev135-2026-10-22.md` on branch `cs1b-sec-pass-rev135` (commit `17399461`) |
| 11 | Security pass 8 (counted in the Tier A review cap of 11; reserved) | Security Reviewer | Full security pass of the frozen revision 1.3.6 head | pending | pending | Fresh session; not the planner of revision 1.3.6; not the author of Seq 3, 5, 6, 7, 8, 9 or 10 | Revision 1.3.6: closure of T-3, T-6, T-7, T-8 and T-9; decisions D-25 to D-30; status of the rest | pending | N/A | `PENDING` | pending | pending |

The counts for Tier A (this packet) start at pass 1 under row O101 item 1 and
continue; fixes do not reset them, and revisions 1.3.0 to 1.3.3 are not passes. Passes 1 to 12 of revision 2.3.2 belong to the parent
plan and are listed in its Review Manifest; their open findings are carried as Section 15
states. The method's own counts are separate: D.CSB.0 is Tier B, with 3 builder
iterations and 5 review passes, the last pass final, starting fresh. The plan is at
builder revision 2 of 5.

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Merge of any pull request that changes a file in the OD-3 scope (Section 2) (O101 item (3) for the two paths now; the OD-3 scope once it binds) | owner merge | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of the 6.0.0 activation (D.CSB.2) | owner merge only; an agent never merges it | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Every push of the D.CSB.1 branch (it differs from `main` under `.github/`) | each such push, or a push class the owner names | repository owner | per message | none | `AUTHORIZATION_REQUIRED` |
| Merge of D.CSB.1 | owner merge (`.github/`) | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of D.CSB.0 (a document under `docs/`) | agent merge after review under `AGENTS.md` | approved agent | N/A | none | `NOT_REQUIRED_FROM_OWNER` (agent merge rules apply) |

Repository references describe the planned boundary but never replace
interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG.CSB.0 to EG.CSB.3: `PENDING`.
- Required maturity: not met (Section 7).
- Rollback: specified, not exercised.
- Residual risks: listed in Section 15; OD-1 to OD-3 await the owner, and OD-2
  is an exception that only the owner can approve.
- Closure record: not created.
