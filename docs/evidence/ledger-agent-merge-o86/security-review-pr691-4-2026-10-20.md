# Security review of PR #691 (allowlist Markdown subset validator), round 4, 2026-10-20

**Role:** Security Reviewer (independent security pass, `AGENTS.md` Section 14 and Agent Roles). Not the builder of this change and not the round-4 Tier 2 reviewer; separate session. Provenance: Claude Code, Fable 5.1.
**Head reviewed:** `638378a2906a290bd122f7d366959afe728b03c8` (`origin/docs/agent-contract-hidden-markup-validator`; the PR's REST record reports the same head, base `main`, state open, `mergeable_state` clean, VERIFIED with `gh api`). Commits since the base: `1bba008e`, `424a8c32`, `38b52aa7`, `638378a2` (VERIFIED, `git log`). Fetched and extracted with `git archive` into the session scratchpad; the main checkout's branch (`docs/agents-md-agent-merges-ledger-97ck1u`) and its tracked files were not changed, nothing was committed or pushed, `.github/` was read only.
**Base:** `origin/main` at `ea6534c1e14ff9db7a379e021ed027262dd9409e` (PR #690 merged). Diff: `AGENTS.md` (+1/-1, `~1354` to `about 1354`), `docs/governance/agent-contract-manifest.json` (+1/-1, Section 2 hash), `scripts/check-agent-contract.py` (+83), `scripts/check-build-phase-adapters.py` (+1/-1, `AGENTS_SHA256`), `tests/test_check_agent_contract.py` (+185) (VERIFIED, `git diff --stat`).
**Tier:** A (security-controlling governance validator, Section 14 list, plus a one-word contract text change).
**Method:** a harness in the scratchpad loads `check_markdown_subset` from the extracted head and renders each probe with the cmark-gfm library (`cmarkgfm` 2025.10.22, GFM extensions; GitHub's renderer implementation, DOCUMENTED; results are VERIFIED on cmark-gfm only). 110 hand-written probes on the allowed constructs (sections 1.1 to 1.5), a 150,000-document random fuzz whose render oracle flags `pre`, `hr`, `blockquote`, `del`, `img`, a second `h1`, a heading inside a list item and a code span over several lines, 19 inputs of about 1 MB through the full `run_checks()` path, CRLF and lone-CR files through `read()`, the error cap, and source mutations of each round-4 fix against the PR's tests. A fix for the Medium finding was applied to a separate scratch copy and put through the same tests, probes, fuzz and timing. The earlier records were read only after sections 1 and 2 were drafted.

## Verdict

**CHANGE_REQUEST (narrow).** The allowlist holds against every hiding form (HTML, entities, tildes, fences, indented code at column 0 or after `- `, definitions, titles, images, footnotes, invisible characters, excess table cells, glued tables, indented headings, a mid-file `# ` title): in 110 probes and 46,992 fuzz documents that pass the check, no pinned sentence was hidden, struck out or moved into an attribute. The check is linear (0.26 s worst case at 1 MB through the full script), today's `AGENTS.md`, manifest and `AGENTS_SHA256` pin reproduce exactly, CI on the head is green, and every round-4 fix except the line-loop error cap is pinned by a test that fails without it. One Medium finding remains, a reopening of round 3's M1/F1 rather than a new class: a line that starts with a digit is accepted whatever follows, so a second list marker on the same line (`1. 1.     S`, `1. -     S`, `- 1. 1.     S`) still puts a FLOOR sentence into `<pre><code>` with every validator green, and the same gap renders `1. # x` or `1. ## 12. High-Risk Operations` as an `h1`/`h2` inside a list item (round 3 L1 bypassed) and `1. ***` as a rule. A one-line fix (section 2, F1) passes the PR's 181 tests, the real file and the fuzz with zero flagged renders. Two Low findings (a double-backtick code span over several lines; the line-loop error cap is untested) and Info items follow.

## 1. Attacks tried and results

Pinned sentence used: S = `No agent approves its own substantive change.` (FLOOR `o86-roles-no-self-approval`); the live Owner row and `- Least privilege by default.` for table and bullet forms. "PASSES" means `check_markdown_subset` returned no error; where the full path matters, `--write-manifest` then `run_checks()` were run in a scratch root ("GREEN"). Render column: cmark-gfm.

### 1.1 List markers and indentation (allowed constructs)

| # | Probe | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| A1 | `1. 1.     S`, `1. 2)     S`, `1) 1)     S`, `123. 1.     S` | PASSES | `<ol><li><ol><li><pre><code>S` (indented code block) | **F1** |
| A2 | `- 1. 1.     S`, `1. -     S` | PASSES | S in `<pre><code>` | **F1** |
| A3 | `1. # S`, `12. ###### S`, `- 1. ## S`, `1234. ## S` | PASSES | `<li><h1>`, `<li><h6>`, `<li><h2>` | **F1** (round 3 L1 bypass inside a list item) |
| A4 | `## 11. Change Workflow` then `1. ## 12. High-Risk Operations` then a contradiction | PASSES; `split()` sees no new section, the numbered-section check is unaffected | a second `<h2>12. High-Risk Operations</h2>` at section level, visible | **F1** (fake section at `h2`) |
| A5 | `1. ***`, `1. ---`, `1. - - -` | PASSES | `<hr>` inside a list item | F1 (same root cause; visible) |
| A6 | `1. + S`, `1. * S`, `1. - S`, `1. 1.  S` (two spaces) | PASSES | nested lists, visible | Info (F1's fix refuses them; harmless) |
| A7 | `1.     S`, `1)     S`, `- 1.     S`, `1.  S`, `-     S`, `- - S`, `   -     S`, `2026.  foo` | REFUSED | n/a | round 3 M1/F1 closed for the first marker |
| A8 | `1234. S` (four digits), `1234567890. S` (ten digits), `0. x`, `1) S` | PASSES | list, paragraph, list, list; visible | none |
| A9 | Fuzz, 150,000 documents of list markers, hashes, spaces, backticks, brackets and pipes; 46,992 pass the subset | 1,741 flagged: 1,064 heading-in-`li`, 413 extra `h1`, 180 `hr`, 84 `pre` | every flagged body starts an item with a digit marker followed by `#`, another marker, or a break | **F1** (no other class found) |
| A10 | `- a` then `  - b` then `    - c` (third level); `10. item` then blank then `    S` | REFUSED (indent at most 3) | n/a | Info (lockout, fails closed) |
| A11 | `Some text` then `2. S` (ordered list cannot interrupt a paragraph unless it starts at 1); `- item` then `S` (lazy continuation) | PASSES | S visible as paragraph text / as part of the item | Info (visible) |

### 1.2 Backticks and code spans

| # | Probe | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| B1 | ``Intro `` `` on one line, S on the next, ``end `` `` on the third (every line has an even count) | PASSES | `Intro <code>S end</code>`; also as a lazy continuation of a bullet and as an indented continuation | **F2** |
| B2 | ``` `` ``` alone on a line, S, ``` `` ``` alone on a line | PASSES | `<code>S</code>` | **F2** |
| B3 | ``Intro `a` `` `` then S then ``end `` `` (single spans before the opener) | PASSES | S in `<code>` | **F2** |
| B4 | ``Intro `` x `` `` then S then ``end `` y `` `` (closed double spans) | PASSES | S visible, no span | none |
| B5 | Double-backtick opener on a `- a` line, `  - S` nested bullet, closer on a continuation line | PASSES | the span does not cross the block boundary; S visible as a nested item | none |
| B6 | Opener on a `### ` heading line, S on the next line, closer after | PASSES | heading is its own block; S visible | none |
| B7 | ``` ``math ``` / `x` / ``` `` ``` | PASSES | inline `<code>math x</code>`, visible (no math block) | none |
| B8 | Odd backtick in a table cell; `- Least privilege `by default.` | REFUSED | n/a | round 3 F3 closed for odd counts |
| B9 | `` `[0-9]` `` and `` `a[0]` `` in a code span | REFUSED (`[` rule) | n/a | Info (lockout, fails closed) |

### 1.3 Headings and sections

| # | Probe | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| C1 | `### 12. High-Risk Operations` under `## 11.` | PASSES | visible `h3` with a section-like title | Info (visible recontextualisation; owner's diff review) |
| C2 | `###### S` | PASSES | `h6`, visible | Info |
| C3 | `### Foo ######`; `### Foo # S` | PASSES | closing hashes dropped (only `#` characters can vanish); S visible | none |
| C4 | `####### S`, `##S`, `##  S`, ` ## S`, `- ## S`, mid-file `# Repository Operating Contract` | REFUSED | n/a | round 3 L1 closed outside list items |

### 1.4 Tables, links and adjacency

| # | Probe | Validator | Rendered | Finding |
| --- | --- | --- | --- | --- |
| D1 | Table glued under a heading, under a bullet; a bullet, a heading or text glued under a table; two tables with no blank line; paragraph then a lone delimiter row; header without a leading pipe | REFUSED | n/a | closed |
| D2 | Cell with `` `x|y` ``; a row with fewer cells; a lone `|`; trailing space after the last pipe; `| - |` delimiter | REFUSED | n/a | closed (two false refusals fail closed) |
| D3 | `| a || b |` with a matching delimiter; `|a|b|` without spaces | PASSES | tables with an empty column; visible | none |
| D4 | `[` on one line, S on the next, `baz](docs/x.md)` on the third (the `[` rule's `[^\[\]]*` spans newlines) | PASSES | one link whose text spans three lines; S visible; across a bullet boundary the brackets stay literal | Info |
| D5 | `[](docs/x.md)`; `- [ ](x) S`; `- [x](x) S`; `[a](b)("S")`; `[a](#No-agent-approves-its-own-substantive-change.)` | PASSES | empty anchor; link with a space as text (not a task item); S visible; title text visible in parentheses; sentence-like path only in `href` (cannot hold a pinned sentence: no spaces allowed) | none |
| D6 | `www.example.com`, `https://example.com` bare (GFM autolinks) | PASSES | links, visible | none |
| D7 | `**- - -**`, `**-** x`, `foo  ` (hard break) | PASSES | bold text / `<br>`; visible | none |

### 1.5 Characters, line endings, cap, timing

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| E1 | Lone CR inside a line, CRLF file, BOM, NBSP, tab after `-`, U+2265, `$`, `<`, `&#x1F;` (direct subset calls) | REFUSED with the code point or sequence named (`&amp bar` without `;` is accepted and renders literally) | closed |
| E2 | Whole file as CRLF through `read()` and `run_checks()` | GREEN (normalised to LF before the subset and the hash; CommonMark treats CR and CRLF as line endings, DOCUMENTED) | none |
| E3 | Lone CR inside the `- Least privilege by default.` line followed by a contradiction, through `read()` | hash changed (manifest refresh needed); after it both halves render on separate lines, visible; `git diff` shows `^M` | Info (unchanged since round 3 E2) |
| E4 | 400 spaces before S inside a code span and in prose; 500 blank lines before S | PASSES; visible (whitespace collapses in prose; a code span keeps spaces but GitHub wraps `code`, DOCUMENTED) | Info |
| E5 | Error cap: `"~\n" * 10000` (character loop), 30 lines each with a stray `|`, 30 whitespace-only lines (line loop) | 20 reported each; exit 1 | none |
| E6 | Timing, 19 inputs of about 1 MB through `run_checks()` (fences, tildes, unclosed fence then text, `[` runs, `[a](b` runs, valid links, double backticks, `1.` plus 999k spaces, 160k valid table rows, a 1 MB unterminated row, 500k unterminated cells, `&` plus text, 999k spaces in prose, `(` runs, unclosed HTML comments, 160k `###` headings, valid bullets with code spans) | slowest 0.26 s (unclosed fence then text, exercising `HIDDEN` in `check_sentences`); the PR's own 12 cases pass under the 2 s bound | none |

### 1.6 Tests, pins and CI

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| G1 | Source mutations against the PR's tests: remove the `ORDERED_CODE` rule; allow indented headings; allow a `# ` title on any line; remove the odd-backtick rule; move the `width` assignment back after the header check | each fails exactly one test (`ordered_marker_five_spaces`, `indented_heading`, `title_heading_mid_file`, `odd_backticks_open_a_code_span`, `malformed_first_table_row[]`) | fixes pinned |
| G2 | Remove the `break` at `MAX_REPORTED` in the line loop; remove the "followed by a blank line" rule | cap removal: 181/181 pass (`test_the_error_list_is_capped` only reaches the character-loop cap); blank-line rule: one test fails | **F3** (cap test gap) |
| G3 | `sha256sum AGENTS.md` = `57e59713...c0f6` = `AGENTS_SHA256`; `--write-manifest` reproduces the committed manifest byte for byte (`cmp`); both validators pass; `check-build-phase-adapters.py` PASS; 181 tests pass (Python 3.13) | VERIFIED | none |
| G4 | CI on the exact head (`check-runs`, read-only): `Fast validations` (runs the tests, the adapters check and the validator) success; `PR governance contract` success | VERIFIED | none |
| G5 | The subset check runs inside `check_structure` before the hash and sentence checks, so a refusal is reported whatever the manifest says; `--write-manifest` does not run it (CI's full check does) | VERIFIED by reading | Info (unchanged since round 1) |

## 2. Findings

Labels follow `AGENTS.md` Section 1. Severity is for the validator's stated purpose: a pinned sentence stays visible, unstruck and undemoted on the rendered page while the raw text passes the pins.

### F1 (Medium, VERIFIED): a line that starts with a digit is accepted whatever follows, so a second list marker still demotes a pinned sentence to a code block, and a heading or rule can sit inside a list item

**Where.** `scripts/check-agent-contract.py:117-119` (`LINE_START`'s `[0-9]` branch, `PROSE_LINE`, `ORDERED_CODE`).
**Evidence.** A1 to A5, A9. `PROSE_LINE`'s list prefix is optional and `LINE_START` accepts a digit, so `1. ` followed by anything matches as "plain text starting with a digit"; `.*` accepts the rest. `ORDERED_CODE` looks only at the first marker (optionally after `- `). In CommonMark the content of a list item may itself be a list item, and a marker followed by five or more spaces begins an indented code block; it may also be an ATX heading or a thematic break. So `1. 1.     S` renders S in `<pre><code>` (the class round 3 rated Medium and the round-4 commit says it closed), and `1. ## 12. High-Risk Operations` renders an `h2` at the same visual level as a real section, which `split()` and the numbered-section check never see (round 3 L1 was closed only outside list items). Every flagged fuzz document (1,741 of 46,992) comes from this one gap. S stays an exact substring, so `check_sentences` passes and `--write-manifest` makes the hashes green. Live exposure today: no pinned sentence sits on an ordered-list line without its marker in the pinned text, so an attacker must add the marker in front of an existing pinned line (`1. 1.     - Bypass ...` and `1. 1.     ` before S both pass, VERIFIED in the fuzz class); the raw diff shows it.
**Fix (VERIFIED in a scratch copy, not committed).** Give list-item content its own start that refuses a digit which begins another marker, and keep `LINE_START` for headings so `## 0.` to `## 16.` still pass (the round-3 security record's warning against a lookahead on `LINE_START` itself is respected):

```python
ITEM_START = r"(?:[A-Za-z`(\[]|[0-9](?![0-9]*[.)](?: |$))|\*\*[^*\s])"
PROSE_LINE = re.compile(r" {0,3}(?:- |[0-9]{1,9}[.)] )?" + ITEM_START + r".*|#{2,6} " + LINE_START + r".*")
```

With this change: the real `AGENTS.md` passes; the PR's 181 tests pass; A1 to A6 and A7 are refused (`ORDERED_CODE` becomes redundant but harmless); the fuzz (same seed, 26,403 passing documents) flags nothing; every remaining passing probe renders visibly; timing is unchanged (0.26 s worst case). Side effects: `1. - S`, `1. 1. S` (one-line nested lists) and a ten-digit number followed by `. ` are refused, none used today. Add `1. 1.     S`, `1. -     S`, `- 1. 1.     S`, `1) 1)     S`, `1. # S` and `1. ## S` to `HIDING_MUTATIONS`. This is the same fix the round-4 Tier 2 record proposes; it was tested here independently.

### F2 (Low, VERIFIED): a double-backtick code span over several lines bypasses the odd-backtick rule

**Where.** `:292-293`.
**Evidence.** B1 to B3. The rule counts backticks per line; a run of two backticks opens a span that only a run of two closes, so ``Intro `` `` / S / ``end `` `` has an even count on every line and renders S inside one `<code>` element joined to the previous line. The text stays legible, as with a single-line span (allowed by design), so this is a demotion the round-4 rule meant to refuse ("close the span on the same line") and does not. `AGENTS.md` contains no double backtick today (VERIFIED by grep).
**Fix.** Refuse the sequence ``` `` ``` in `DISALLOWED_SEQUENCE` (then every run is a single backtick and an even count per line means every span closes on its line); VERIFIED in the scratch copy together with F1: real file and 181 tests pass. Or record in the script comment that multi-line code spans are accepted as visible.

### F3 (Low, VERIFIED): the line-loop error cap is untested

**Where.** `:296-297`; `tests/test_check_agent_contract.py::test_the_error_list_is_capped`.
**Evidence.** G2. The cap test feeds `~` lines, which the character loop refuses and returns early, so removing the `break` in the line loop passes 181/181. The cap works (E5), and its removal would only lengthen the report, so this is a test gap, not an exposure.
**Fix.** Add a second input that reaches the line loop, for example `"- a |\n" * 30` expecting `MAX_REPORTED` errors.

### F4 (Info): messages, lockouts and hygiene

- The `ORDERED_CODE` message says two or more spaces "renders as a code block"; only five or more do. The stricter refusal is fine; the message is inaccurate.
- Lockouts that fail closed with a line number: a third list level or a four-space continuation under a two-digit marker (A10), `[` inside a code span (B9), `$`, `<`, `>`, `~`, `\`, U+2265, smart quotes, a trailing space after a table row's last pipe, whitespace-only lines, and lines that start with `"`, `_`, `*emphasis*`, `@` or `:`. A reflowed paragraph can hit the backtick rule when a code span wraps. Each needs a reviewed change to the validator to lift; acceptable for a contract file, but the builder should expect edit friction.
- `width = 0` before the loop is redundant now that every first table line sets it; harmless.
- Carried over, unchanged: `--write-manifest` refreshes hashes over refused markup and CI's full check refuses it (G5); `.claude/CLAUDE.md:26` still calls Section 2 "Unchanged" from v1.5 while it differs by one word (documentation wording, no behavioural effect); the two `CLAUDE.md` files are hashed but not scanned (excluded by the PR body); nothing pins the validator's own hash except CODEOWNERS on a shared account (inherent to a self-hosted validator; a later owner-only ledger row is where such a pin would bind).
- Visible recontextualisation (a `###` heading that looks like a section, a contradicting sentence beside a pinned one, a pinned bullet nested under another, a new table row) is out of any validator's reach and stays with the owner's raw-diff review, as the PR body discloses.
- The `HIDDEN` regex and the `<!--` message are unreachable on a passing document; harmless, and `HIDDEN` stays linear on an unclosed fence (E6).

## 3. What held (VERIFIED)

- The only contract text change is `~1354` to `about 1354`; the manifest diff is the Section 2 hash only; the manifest and `AGENTS_SHA256` reproduce exactly (G3); CI on the head is green (G4); the diff touches no `.github/` file and no ledger row.
- No probe and no fuzz document hid, struck out, moved into an attribute or dropped a pinned sentence: the only non-visible renderings are the `pre`, heading-in-list and `hr` forms of F1, all of which keep the text on the page.
- All hiding forms from rounds 1 to 3 are refused (the PR's 49 `HIDING_MUTATIONS` and 5 `TABLE_MUTATIONS` pass as refusals; A7, B8, C4, D1, D2, E1 replay the named forms).
- Every pattern is linear at 1 MB through the full script (E6); the cap limits the report, never the verdict (E5).
- Each round-4 fix except the line-loop cap is pinned by a test that fails without it (G1, G2).
- CRLF and a lone CR are normalised before the subset and the hash, matching CommonMark's line-ending rule; neither hides text (E2, E3).

## 4. Left open

- GitHub's own rendering is DOCUMENTED (GitHub uses cmark-gfm) and VERIFIED on cmark-gfm only; not observed on github.com (a render call is a POST outside the standing reads). GitHub-only features (emoji shortcodes, mentions, alerts, math, mermaid) are either refused by the character rules or hide nothing.
- Whether `main` requires code-owner review is UNKNOWN to this identity (earlier records report 403 on the protection endpoint).
- The owner's approval of the one-word text change is stated in the PR body; I cannot see it (UNKNOWN). The owner confirms it by merging.
- Python 3.13 here against CI's interpreter; the patterns use no version-specific feature.

## 5. Closure of the earlier records' findings (read after sections 1 to 3)

Records read: all seven PR #691 records in `docs/evidence/ledger-agent-merge-o86/` on `origin/docs/agents-md-agent-merges-ledger-97ck1u` (rounds 1 to 3 Tier 2 and security, and the round-4 Tier 2 record `tier2-review-pr691-4-2026-10-20.md`, which reviewed this same head).

| Earlier finding | Status at `638378a2` |
| --- | --- |
| Round 1 security F1 / Tier 2 F1: link reference definitions, titles, footnotes hide text | Closed (`[` and `]` rules; D4, D5 show only visible link forms remain) |
| Round 1 security F2 / Tier 2 F2: single tilde; `~1354` | Closed (`~` refused; text reads `about 1354`) |
| Round 1 security F3: alt and title attributes | Closed (`![` refused; `]` must be followed by a plain destination) |
| Round 1 security F4 / Tier 2 F3: tab, space-tab, 1-3-space fences, blockquoted code | Closed (tab, `>` and triple backticks refused; indent at most 3) |
| Round 1 security F5 / round 2 security F4, F6: Cf characters, numeric and named references, other Unicode, homoglyphs | Closed (allowlist of five code points; `&...;` refused) |
| Round 1 security F6: nothing defends the validator but ownership review | Open, inherent, disclosed (F4 here) |
| Round 1 Tier 2 F4 / round 2 Tier 2 F6 / round 3 F4: broad false positives | Open by design, fails closed with line numbers and the allowed starts (F4 here) |
| Round 1 Tier 2 F5: test gaps, grammar | Closed except the grammar nit (unchanged) and the new cap gap (F3 here) |
| Round 2 Tier 2 F1 / security F1: list-item definitions, balanced parentheses, rows without a trailing pipe or ending in `\|` | Closed (D1, D2; `\` refused) |
| Round 2 Tier 2 F2: leading space or tab before a row | Closed (D2) |
| Round 2 Tier 2 F3 / security F2: list-item indented code, unclosed fences, `1.     S` (N15) | Closed for `-     `, fences and the first ordered marker; **open for a second marker on the line (F1 here)** |
| Round 2 Tier 2 F4 / security F3: quadratic patterns | Closed (E6) |
| Round 2 Tier 2 F5: list blockquote, list footnote, named entities | Closed |
| Round 2 Tier 2 F7: stale "Unchanged" in `.claude/CLAUDE.md` | Open, documentation wording (F4 here) |
| Round 2 security F5: `$` inline math | Closed (`$` refused) |
| Round 2 security F7: `CLAUDE.md` files hashed, not scanned | Open, out of scope by the PR body (F4 here) |
| Round 3 Tier 2 M1 / security F1: ordered marker plus five spaces | **Partly closed**: first marker, `)` markers and `- N.` refused; second marker open (F1 here) |
| Round 3 Tier 2 L1: indented heading, mid-file `# ` title | Closed at column 0 to 3; **open inside a list item** (`1. # x`, F1 here) |
| Round 3 Tier 2 L2 / security F2: `UnboundLocalError` on a malformed first row | Closed (G1; the test and the reorder are in place) |
| Round 3 security F3: multi-line code span | Closed for odd counts; **double-backtick form open (F2 here)** |
| Round 3 security F5: 1 s timing bound could flake on a loaded runner | Closed (bound raised to 2 s; slowest case here 0.26 s) |
| Round 3 Info: `ORDERED_CODE` message, `width` init, grammar | Unchanged (F4 here) |
| Round 4 Tier 2 M1, L1, L2, Info | Agree: M1 = F1 here (same fix, independently verified), L1 = F2 here, L2 = the lockout item of F4 here; the Info items match. New in this record: F3 (the cap test gap), the fake `h2` section form of F1 (A4), and the CRLF/lone-CR path check (E2, E3) |

## 6. Rollback

Revert the four commits (or the PR's merge commit); that restores `~1354`, the old Section 2 hash and the old `AGENTS_SHA256` together, and the validator returns to refusing only `<!--`. The base passes its own tests. No live system is touched.

## 7. Recommended next step

The builder applies the F1 fix (`ITEM_START`, with the six `HIDING_MUTATIONS` cases named above) and decides F2 (refuse ``` `` ``` or record the acceptance) and F3 (a second cap input), in this PR; then a fresh reviewer re-runs A1 to A5 and B1 to B3 on the new head before the owner merges.

## Appendix: reproduction

`S` is the session scratchpad. `git archive 638378a2... | tar -x -C $S/pr691`, likewise the base into `$S/main`. Harness: `$S/harness/probe.py` and `probe2.py` (110 probes: subset call plus cmark-gfm render), `fuzz.py` (random token documents, render oracle, seed 7, 150,000 documents), `timing.py` (19 inputs of about 1 MB through `run_checks()` in a scratch root), `mutate.py` (seven source mutations, each against the full test file in a fresh copy). The fix was applied to `$S/fixed` and put through the same four scripts. No tracked file was changed; this record is the only file added to the main checkout, uncommitted.
