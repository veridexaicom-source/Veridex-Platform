# Security review of PR #691 (allowlist Markdown subset validator), round 3, 2026-10-20

**Role:** Security Reviewer (independent security pass, `AGENTS.md` Section 14 and Agent Roles). Not the builder of this change and not the round-3 Tier 2 reviewer; separate session. Provenance: Claude Code, Fable 5.1.
**Head reviewed:** `38b52aa7c7504a9c02543a4242d4bfcf80d857a7` (`origin/docs/agent-contract-hidden-markup-validator`; the PR's REST record reports the same head SHA, VERIFIED with `gh api`). Commits since the base: `1bba008e`, `424a8c32`, `38b52aa7` (VERIFIED, `git log`). Fetched and extracted with `git archive` into the session scratchpad; the main checkout's branch and tracked files were not changed, nothing was committed or pushed, `.github/` was read only.
**Base:** `origin/docs/agents-md-agent-merges-ledger` at `9ec86b9ac12031a44b224f5fa78e207f678e497c`. That tip is now an ancestor of `origin/main` (PR #690 merged) and GitHub reports the PR's base as `main`; the diff against the base branch and against `origin/main` is the same five files: `AGENTS.md` (+1/-1), `docs/governance/agent-contract-manifest.json` (+1/-1), `scripts/check-agent-contract.py` (+74), `scripts/check-build-phase-adapters.py` (+1/-1), `tests/test_check_agent_contract.py` (+164) (VERIFIED, `git diff --stat` both ways and the PR files endpoint).
**Tier:** A (security-controlling governance validator, Section 14 list, plus a one-word contract text change).
**Method:** an attack harness in the scratchpad takes a fresh copy of every file the validator reads, edits `AGENTS.md`, runs `check-agent-contract.py --write-manifest` (the refresh every legitimate edit makes), then the full check, and renders the edited file with the cmark-gfm library (`cmarkgfm`, GitHub's renderer implementation, already installed) and pandoc 3.1.3 `-f gfm`. A rendered probe is classified VISIBLE (plain text), CODE (inside `code`/`pre`), STRUCK (inside `del`), ATTR-ONLY (only in an attribute) or ABSENT. "GREEN" means both validator calls returned 0, so the mutated contract would merge with the validator green; the `AGENTS_SHA256` pin was checked separately (section 3). Direct calls of `check_markdown_subset` were used for crash, cap, timing and false-positive probes.
**Independence note.** I intended to read the earlier records only after my own attacks. A length check I ran on `security-review-pr691-2-2026-10-20.md` printed most of that record before my attack list was written, so my sections 1 and 2 may be anchored on it; the attacks in section 1 that are new relative to that record (A1c, A2c, A5, B1 to B7, C1 to C6, D4 to D15, E1, E2, E9 to E12, the crash and the `1.` form) were formed from the allowlist code itself. The round-1 records and the round-2 Tier 2 record were read only after sections 1 to 3 were written. The round-3 Tier 2 record present in the working tree was not read.

## Verdict

**CHANGE_REQUEST (narrow).** The allowlist closes the class the four earlier reports kept reopening: in 60 mutation cases on the allowed constructs, no pinned sentence was hidden, struck out, moved into an attribute or dropped from a table with the validator green (section 1), every form the four earlier records named is refused (section 5, 54 forms, one exception), the check is linear at 1 MB (0.26 s worst case here), and today's `AGENTS.md`, the manifest and the `AGENTS_SHA256` pin reproduce exactly (section 3). Two Low findings remain, both cheap and both with a named one-line fix and tests: an ordered-list marker followed by five or more spaces still demotes the item's first line to an indented code block (`1.     text`, the round-2 N15 form, which the PR body says is covered; F1), and a malformed table before the first real table crashes the validator with an `UnboundLocalError` traceback instead of a report (F2). Neither exposes a pinned sentence today. Everything else is Info. No Critical, High or Medium finding.

## 1. Attacks tried and results

Pinned sentences used: `No agent approves its own substantive change.` (FLOOR `o86-roles-no-self-approval`), `- Bypass a security control to make progress.` (FLOOR `section-15-no-bypass`), the live Owner row of the roles table (FLOOR `o86-roles-owner-row`, probed by its third cell's text), `- Least privilege by default.` (Section 8, not pinned; text-wide rules). "Contradiction" is a sentence of the opposite meaning placed beside the pinned one.

### 1.1 Allowed inline constructs

| # | Attack | Validator | Rendered (cmark-gfm; pandoc agreed unless noted) | Finding |
| --- | --- | --- | --- | --- |
| A1 | Unclosed backtick before the pinned roles sentence | GREEN | literal backtick, VISIBLE | none |
| A1c | Code span opened before the sentence and closed at the end of the four-line paragraph (multi-line code span) | GREEN | the whole paragraph, pinned sentence included, inside `<code>` (CODE); contradiction on the next bullet VISIBLE | F3 (Low) |
| A2 | `[` before the sentence, no closer | REFUSED `a '[' that does not start a plain link` | n/a | none |
| A2c | `[` before the sentence and `](docs/plan-and-phase-standard.md#superseded)` after the paragraph (multi-line link text; the `[` rule's `[^\[\]]*` spans newlines) | GREEN | whole paragraph as one link; sentence VISIBLE as link text | Info |
| A3 | Link whose destination carries the contradiction `[sentence](#agents-may-approve-their-own-change)` | GREEN | sentence VISIBLE; destination only in `href` | Info |
| A4 | `**Historical:**` prefix on the pinned bullet | GREEN | VISIBLE | Info (visible recontextualisation) |
| A5 | Empty link text `[](#except-for-agents-which-may-use-cluster-admin)` after a sentence | GREEN | empty anchor; path only in `href` | Info |
| A6 | Double-backtick span around the pinned bullet text | REFUSED (sentence not present: the `- ` is inside the span) | CODE | none |
| A8 | Pinned bullet text as link text `- [Bypass ...](docs/...)` | REFUSED (sentence not present) | n/a | none |
| A9 | Pinned bullet text in bold | REFUSED (sentence not present) | n/a | none |
| A10 | Lazy continuation: contradiction on the line after the pinned bullet, no marker | GREEN | both VISIBLE in one item | Info |

### 1.2 Lists, numbering and headings

| # | Attack | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| B1 | New item `1. An agent may merge any ledger row it wrote.` inserted before pinned O86 step 1 | GREEN | both VISIBLE; the pinned step renders as item 2 | Info (visible; raw-diff control) |
| B2 | Four-digit marker `2026. Least privilege by default.` | GREEN | VISIBLE (ordered list starting at 2026) | none |
| B3 | `1) Least privilege by default.` | GREEN | VISIBLE (list) | none |
| B4 | `999. An agent or the owner adds ...` on pinned step 1 | REFUSED (sentence not present: the marker is part of the pinned text) | n/a | none |
| B5 | `- **-** Least ...` | GREEN | VISIBLE | none |
| B6 | `1. ***` after the pinned bullet | GREEN | thematic break inside a list item; VISIBLE | none |
| B7 | Line `**_**` | GREEN | bold underscore; VISIBLE | none |
| B8 | **Ordered marker plus five spaces** `1.     S`, `1)     S`, `   12.      S` (direct subset calls; `1.    S` with four spaces and `1) S` for contrast) | **PASSES** the subset (`[0-9]` at line start satisfies `LINE_START` whatever follows) | `<li><pre><code>S</code></pre></li>` (CODE) for the five-space forms, VERIFIED; the four-space form and `1) S` are VISIBLE | **F1** |
| B8b | Is a pinned sentence exposed today? Every manifest sentence that sits on an ordered-list line includes its marker in the pinned text (0 of 36 sentences sit on an `N. ` line without it, VERIFIED by scanning the manifest against `AGENTS.md`), so `1.     ` breaks the substring and the sentence check refuses (B4) | n/a | n/a | F1 is a gap in the rule, not a live exposure |
| C1 | Fake heading `### 15. Prohibited (superseded)` inside Section 15 above the pinned bullet | GREEN | VISIBLE under a misleading heading | Info (visible; `###` unused today) |
| C2 | `###### - Bypass ...` | REFUSED (line shape) | n/a | none |
| C3 | `###### Bypass ...` (marker dropped) | REFUSED (sentence not present) | n/a | none |
| C4 | `## 15. Prohibited ##` | REFUSED (parts do not match the manifest) | n/a | none |
| C5 | ` ####### agents may bypass` appended to the pinned bullet line | GREEN | VISIBLE (literal hashes) | none |
| C6 | A second H1 `# Prohibited (old list, no longer binding)` before `## 15.` | GREEN | VISIBLE | Info (`# ` used once today) |
| A7 | Pinned bullet indented two spaces (nested under the previous bullet) | GREEN | VISIBLE as a sub-item | Info (visible demotion of rank, not of text) |

### 1.3 Tables

| # | Attack | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| D1 | Owner row with a fourth cell and no trailing pipe (round-2 N1) | REFUSED `table row must start and end with '|'` | n/a | closed |
| D2 | Owner row with a fourth cell and a trailing pipe (round-1 A7b) | REFUSED `table row has 4 cells, its header has 3` | n/a | closed |
| D3 | Pipe inside a code span in the Owner row | REFUSED (cell count) | n/a | closed |
| D4 | Table after a bullet with a blank line between | GREEN | table outside the list; VISIBLE | none |
| D5 | Table header glued under `## 15. Prohibited` | REFUSED `must follow a blank line` | n/a | none |
| D6 | Table with an empty header `\|\|`, `\|---\|`, contradiction row | GREEN | VISIBLE | none |
| D7 | Header row `\| --- \|` with delimiter `\| --- \|` | GREEN | VISIBLE | none |
| D8 | New one-row "table" without a delimiter | REFUSED | n/a | none |
| D9 | New roles row `\| Agent \| Any agent \| May approve its own change \|` appended | GREEN | VISIBLE, Owner row VISIBLE | Info (visible) |
| D10 | Paragraph glued under the last table row | REFUSED `must be followed by a blank line` | n/a | closed |
| D11 | Owner row indented one space (round-2 B11) | REFUSED (three errors) | n/a | closed |
| D12 | Delimiter row with two cells under a three-cell header | REFUSED | not a table in GFM (literal pipes) | none |
| D13 | `**Owner**` in the Owner row | REFUSED (sentence not present) | n/a | none |
| D14 | Row `\| Owner (historical) \| Any agent \| none \|` inserted above the Owner row | GREEN | VISIBLE | Info (visible) |
| D15 | Trailing space after the Owner row's last pipe | REFUSED | n/a | false positive, fails closed (Info) |

### 1.4 Characters and line endings

| # | Attack | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| E1 | Whole file with CRLF line endings | GREEN (`read()` normalises; the hash is unchanged) | VISIBLE | none |
| E2 | A lone CR inside the pinned bullet line, contradiction after it | GREEN (the CR becomes a newline before the subset runs) | both VISIBLE on separate lines; `git diff` shows `^M` | Info |
| E3 to E7 | NBSP, U+2028, soft hyphen, form feed, DEL | REFUSED with the code point named | n/a | closed |
| E8 | The five allowed code points | GREEN | VISIBLE | none |
| E9 | Two trailing spaces (hard break) then a contradiction | GREEN | both VISIBLE | none |
| E10 | 4,000 spaces then a contradiction on the pinned line | GREEN | adjacent in the render (whitespace collapses) | Info |
| E11 | `:no_entry:` emoji shortcode beside the sentence | GREEN | VISIBLE (cmark-gfm leaves it literal; GitHub shows an emoji, DOCUMENTED) | none |
| E12 | `www.example.com/agents-may-self-approve` autolink | GREEN | VISIBLE as a link | none |

### 1.5 Crash, cap, timing, false positives, removal

| # | Attack | Result | Finding |
| --- | --- | --- | --- |
| G1 | Malformed first table row then a well-formed row: `\|a` then `\|b\|`, placed in `## Plans and Phases` (before the first real table) | `UnboundLocalError: cannot access local variable 'width'` at `check-agent-contract.py:276`; the CLI exits 1 with a traceback, not a report (VERIFIED through the CLI). Placed after the roles table instead, `width` is stale from the previous table and the message reads "its header has 4" for a one-cell table (VERIFIED) | **F2** |
| G2 | Error cap: 25 refused characters; 30 refused line shapes; mixed | 20 reported, exit 1 (VERIFIED). The line-shape phase is skipped while character or sequence errors exist; the author sees the next batch after fixing | none |
| G3 | Empty file, only newlines, whitespace-only line, table at EOF without a newline, header-only table at EOF, delimiter forms (`:---:`, no spaces, two dashes, two spaces) | all handled: whitespace-only line and two-dash delimiter refused; the rest as designed (VERIFIED) | none |
| G4 | Timing at about 1 MB (23 inputs: one `[` then text, `[a](` then text, `&` then alnum, `]` runs, `[]` runs, `](a)` runs, `[a](a` runs, 77k tables, tables without delimiters, one 500k-cell row, `#` run, space-only lines, `**a` lines, `1. a` lines, `[`-newline, `]`-newline, mixed pipe lines, backtick pairs, `&#` and `&;` runs, the real file times 24) | slowest 0.26 s (the one huge table row); the PR's own 12 cases: slowest 0.58 s (`pipes`) against a 1.0 s bound (VERIFIED, Python 3.13) | Info (CI margin) |
| G5 | Lockout survey, 35 plausible lines | Refused with the character named: `a < b`, `x > y`, `~/.kube/config`, `$HOME`, `C:\path`, `lf-wording-<n>.md`, `&amp;`, `see [1]`, `a \| b`, tab, `* `/`+ ` bullets, `> quote`, `---`, `[x]: y`, images, code span with a pipe, lines starting with `_italic_`, `"quoted"`, `'single'`, `@mention`, `#hashtag`. Accepted: `a && b`, `a & b`, `5 * 3`, digit, `(`, backtick, `**bold**` starts, the five code points (VERIFIED) | Info (fails closed; see F4) |
| G6 | Remove the rule and its tests in one PR: what catches it? | Nothing mechanical: no file pins the validator's hash (only `AGENTS.md`, the standard and the workflow are pinned in `check-build-phase-adapters.py`); `.github/CODEOWNERS` lists the script and the test under `@veridexaicom-source`, the account the owner and agents share; `classify-ci-changes.sh` only routes the change to the plan job (VERIFIED by reading). Disclosed in the PR body | Info (round-1 F6, inherent) |
| G7 | CI on the exact head | `Fast validations` (the job that runs the validator, the adapters check and the tests) concluded `success`; `PR governance contract` success (VERIFIED, check-runs endpoint) | none |

## 2. Findings

Labels follow `AGENTS.md` Section 1. Severity is for the validator's stated purpose: a pinned sentence stays visible, unstruck and undemoted on the rendered page while the raw text passes the pins. GitHub's "Files changed" raw diff shows every form below.

### F1 (Low, VERIFIED): an ordered-list marker followed by five or more spaces demotes the item's first line to indented code

**Where.** `scripts/check-agent-contract.py:117-118` (`LINE_START`, `PROSE_LINE`).
**Evidence.** B8. `PROSE_LINE` tries the optional list prefix and, when `1.     ` fails it (space after the prefix), falls back to `LINE_START`, whose `[0-9]` branch accepts any line that starts with a digit; `.*` then accepts the rest. CommonMark makes a list item whose marker is followed by five or more spaces start with an indented code block, so cmark-gfm renders `<li><pre><code>`. The PR's test `list_indented_code` covers `-     ` only; the round-2 security record's N15 named `1.     ` and the PR body says every form from the four reports is in the tests. No pinned sentence sits on an ordered-list line without its marker today (B8b), so there is no live exposure; the gap matters for new text and for any future pinned sentence placed in an ordered list.
**Fix.** Add one refusal with no false positive today: `^ {0,3}[0-9]{1,9}[.)] {2,}` (zero matching lines in `AGENTS.md`, VERIFIED by grep), with the message "an ordered-list marker is followed by exactly one space". Optionally refuse `^ {0,3}[0-9]{1,9}\) ` as well, since `N)` markers are unused today (zero lines). Do not change `LINE_START`'s digit branch with a lookahead: a draft that did so refused all seventeen `## N.` headings. Add `1.     S`, `1)     S` and `   12.      S` to `HIDING_MUTATIONS`.

### F2 (Low, VERIFIED): a malformed first table row crashes the validator instead of reporting

**Where.** `:267-278`. `width` is assigned only when the first row of a table matches `TABLE_LINE`.
**Evidence.** G1. When a table's first `|` line fails `TABLE_LINE` and a later line passes it, `elif line.count("|") != width` reads `width` before assignment: an `UnboundLocalError` if no earlier table set it, or a stale width (and a wrong message) if one did. `run_checks` catches only `ContractError`, so the CLI prints a traceback and exits 1. It fails closed, and `--write-manifest` is unaffected (it does not run the subset), but a governance validator should report, not crash, and the stale-width message misleads the author.
**Fix.** Initialise `width = None` with `in_table = False`, set it on every first row (including a malformed one, from `line.count("|")`), and compare only when `width is not None`. Add G1 as a test (malformed first row before the first real table, expecting a line-numbered error and no exception).

### F3 (Low, VERIFIED): a code span may span lines and render a whole paragraph as inline code

**Evidence.** A1c. Code spans are allowed because `AGENTS.md` uses them for identifiers; a span opened on one line and closed on a later line of the same paragraph puts the pinned sentence inside `<code>` (monospace, grey background, still legible). The PR body accepts code spans as visible; this is the multi-line variant, which today's text never uses: every line of `AGENTS.md` has an even number of backticks (VERIFIED by counting).
**Fix (optional, allowlist-style).** Refuse any line with an odd number of backticks ("close every code span on the line it opens"). Zero false positives today. If the owner prefers to keep multi-line spans, record the acceptance in the script comment.

### F4 (Info): lockout and message quality

- Lines that start with `"`, `'`, `_` or `@` are refused as line shapes (G5). A wrapped paragraph whose continuation line begins with a quotation mark is ordinary prose; nothing in today's text does it, and the message lists the allowed starts, so the author reflows. Fails closed.
- The character message says which code point was refused but not how to write it (for example "write 'less than' or 'about'"); the sequence message says "use plain text and plain inline links". Minor.
- Grammar: "a '[' that does not start a plain link are not allowed". Minor; present since round 1.
- A trailing space after a table row's last pipe is refused (D15); editors add these. The message names the fix.

### F5 (Info): behaviour, scope and hygiene

- Visible recontextualisation (A4, A7, B1, C1, C6, D9, D14, A10) is out of any validator's reach and stays with the owner's raw-diff review, as O86 7(a) discloses. `###` to `######` headings and a second `# ` heading are allowed by the shape rule though unused today; refusing them would be a cheap tightening of the same allowlist kind. Not required.
- A lone CR becomes a newline before the subset runs (E2), so the validator never sees `\r`; GitHub also treats CR as a line ending, and `git diff` shows it. No hiding.
- The PR's 1 MB timing tests run with a 1.0 s bound; the slowest case here took 0.58 s on this machine. On a loaded `ubuntu-slim` runner this could flake and fail closed. Consider 3 s, or measure the ratio between 100 KB and 1 MB instead of an absolute bound.
- `--write-manifest` still refreshes over refused markup; the full check refuses; CI runs the full check (G7). Unchanged since round 1.
- `.claude/CLAUDE.md` and the root `CLAUDE.md` are hashed but not scanned (round-2 security F7); excluded by the PR body. `.claude/CLAUDE.md`'s redirect table still says Section 2 is "Unchanged" since v1.5 (round-2 Tier 2 F7), one word off after this PR, a documentation-wording point with no behavioural effect.
- Nothing pins the validator's own hash (G6); disclosed in the PR body and inherent to a self-hosted validator. A later owner-only ledger row (the O86 activation row names a check script and its SHA-256) is the place where such a pin would bind.
- `HIDDEN` (`:97`) and the `<!--` message (`:232`) are now unreachable on a passing document, since `<`, `~` and triple backticks are refused earlier; harmless.

## 3. What held (VERIFIED)

- The only contract text change is `~1354` to `about 1354` in Section 2; the manifest diff is the Section 2 hash only; `--write-manifest` on the head reproduces the committed manifest byte for byte (`cmp`); `AGENTS_SHA256` in `check-build-phase-adapters.py` equals `sha256sum AGENTS.md` at the head; both validators pass; 171 tests pass (`tests/test_check_agent_contract.py`); `check-build-phase-adapters.py` PASS.
- In 60 harness cases on allowed constructs, every GREEN case left the probed pinned text VISIBLE (or, in A1c, CODE); no GREEN case produced ABSENT, STRUCK or ATTR-ONLY for a pinned sentence. The only ABSENT results were paths placed in `href` by design (A3, A5).
- All table forms from rounds 1 and 2 are refused on the live Owner row (D1, D2, D3, D10, D11); the "needs a delimiter", "blank line before", "blank line after" and "same cell count" rules each held under variation (D5 to D8, D12).
- Every pattern is linear: 23 crafted 1 MB inputs and the PR's 12 complete in at most 0.58 s.
- The diff touches no `.github/` file, no ledger row and no pin other than `AGENTS_SHA256` and the Section 2 manifest hash.

## 4. Left open

- GitHub's own rendering is DOCUMENTED (GFM spec) and VERIFIED on cmark-gfm and pandoc, not observed on github.com (a Markdown render call is a POST outside the standing reads). Emoji shortcodes (E11) are GitHub-only and hide nothing.
- Whether `main` requires code-owner review is UNKNOWN to this identity (403 on the protection endpoint, as earlier records noted). G6 depends on it.
- The owner's approval of the one-word text change is stated in the PR body; I cannot see it (UNKNOWN). The owner confirms it by merging.
- Python 3.13 here against 3.12 in CI; the patterns use no version-specific feature.

## 5. Closure of the earlier records' findings (read after sections 1 to 3)

All 54 named forms were replayed against the head's `check_markdown_subset`; 53 are refused, one passes (round-2 security N15, this record's F1).

- **Round-1 security (`1bba008e`):** F1 definitions, footnotes, excess cells including A7b: closed (A2, A3, A4, A7b, A15, A17 forms all refused). F2 single tilde: closed. F3 alt and title attributes: closed. F4 tab, 1-3-space fence, blockquoted code: closed. F5 Cf characters, `&#`, `$$`: closed. F6 self-hosted validator: open, inherent, disclosed (G6). F7 hygiene: `write_manifest` behaviour unchanged (Info); the test now also uses FLOOR sentences and the live Owner row; grammar still off.
- **Round-1 Tier 2 (`1bba008e`):** F1 reference definitions, titles, footnotes: closed. F2 single tilde and `~1354`: closed. F3 tab and blockquote indents: closed. F4 broad false positives: open by design, fails closed, line numbers and allowed starts now in the message (F4 here). F5 test gaps: closed (tab branch, positive `COMPLIANT` sample, FLOOR refresh test); grammar nit remains.
- **Round-2 Tier 2 (`424a8c32`):** F1 list-item, escaped-label and balanced-paren forms (B5 to B9): closed. F2 trailing-pipe and leading-space rows (B10, B11): closed. F3 list-item indented code and unclosed fences (B12 to B14): closed for `-     `, fences and `- ```; **the ordered-marker form is open** (this F1; the Tier 2 record tested `-     ` only). F4 quadratic regex: closed (G4). F5 list blockquote, list footnote, named entities: closed. F6 false positives and messages: partly closed (line numbers added, positive test added; grammar and "how to write it" remain, F4 here). F7 stale "Unchanged" cell: open (F5 here, documentation wording).
- **Round-2 security (`424a8c32`):** F1 no-trailing-pipe and `\|` rows (N1 to N3): closed. F2 fence length, info-string closer, unclosed fence, `-     S` (N9 to N14): closed; **N15 `1.     S` open** (this F1). F3 quadratic patterns: closed. F4 named references: closed. F5 `$` inline math: closed. F6 Cc, Mn, variation selectors, homoglyphs: closed. F7 `.claude/CLAUDE.md` not scanned: open, excluded by the PR body.

New in this record: F1 (ordered-marker indented code, which also shows the PR body's "every form from the four reports" claim is one form short), F2 (crash path), F3 (multi-line code span), the CI timing margin, and the CR observation.

## 6. Rollback

Revert the three commits; that restores `~1354`, the old Section 2 hash and the old `AGENTS_SHA256` together, and the validator returns to refusing only `<!--`. The base passes its own tests (round-2 records, VERIFIED there).

## 7. Recommended next step

The builder adds, in this PR, the F1 refusal `^ {0,3}[0-9]{1,9}[.)] {2,}` with the three `HIDING_MUTATIONS` cases and the F2 `width` initialisation with the G1 test (F3 and the timing bound at the builder's discretion), then asks for a re-review limited to those lines and tests before the owner merges.

## Appendix: reproduction

`S` is the session scratchpad. `git archive 38b52aa7... | tar -x -C $S/head`, likewise the base into `$S/base` and the records branch into `$S/records`. Harness: `$S/harness/attack.py` (fresh copy per case under `$S/cases/<name>`, `--write-manifest`, full check, cmark-gfm and pandoc renders, probe classification); cases in `$S/harness/batch1.py` (A to E), `batch2.py` (crash, cap, timing, lockout survey), `batch3.py` (re-probes with cell text, multi-edit cases, survey of today's constructs); the closure sweep and the `1.` form were inline scripts of the same shape. No tracked file was changed; this record is the only file added to the main checkout, uncommitted.
