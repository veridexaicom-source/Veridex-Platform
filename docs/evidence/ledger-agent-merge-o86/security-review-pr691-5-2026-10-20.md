# Security review of PR #691 (allowlist Markdown subset validator), round 5, 2026-10-20

**Role:** Security Reviewer (independent security pass, `AGENTS.md` Section 14 and Agent Roles). Not the builder of this change and not the round-5 Tier 2 reviewer; separate session. Provenance: Claude Code, Fable 5.1.
**Head reviewed:** `a14f7a66d5a06ec0544f7c1bc402209270a843b0` (`origin/docs/agent-contract-hidden-markup-validator`; the PR's REST record reports the same head, base `main`, state open, `mergeable_state` clean, 5 changed files; VERIFIED with `gh api`). Commits since the base: `1bba008e`, `424a8c32`, `38b52aa7`, `638378a2`, `a14f7a66` (VERIFIED, `git log`). Fetched and extracted with `git archive` into the session scratchpad; the main checkout's branch and tracked files were not changed, nothing was committed or pushed, `.github/` was read only (in the extracted copy).
**Base:** `origin/main` at `ea6534c1e14ff9db7a379e021ed027262dd9409e`. Diff: `AGENTS.md` (+1/-1, `~1354` to `about 1354`), `docs/governance/agent-contract-manifest.json` (+1/-1, Section 2 hash), `scripts/check-agent-contract.py` (+83), `scripts/check-build-phase-adapters.py` (+1/-1, `AGENTS_SHA256`), `tests/test_check_agent_contract.py` (+201) (VERIFIED, `git diff --stat`).
**Tier:** A (security-controlling governance validator, Section 14 list, plus a one-word contract text change).
**Method:** findings were formed before any earlier record was read. A harness in the scratchpad loads `check_markdown_subset` from the extracted head and renders with the cmark-gfm library (`cmarkgfm` 2025.10.22, GFM extensions, in a scratchpad venv; GitHub's renderer implementation is DOCUMENTED, results are VERIFIED on cmark-gfm only) and, as a second opinion, `markdown-it-py` 4.2.0 (`gfm-like`). The render oracle requires, for every document that passes the check: the alphanumeric content of every source line (minus list markers, link destinations and delimiter rows) appears contiguously in the rendered visible text; exactly one `h1`; as many `h2` as `## ` lines and as many `h3`-`h6` as `###`-`######` lines; no `hr`, `del`, `pre`, `img`, `blockquote`, `div`, `span`, `details`, `script`, `style`, `input`, `sup` or HTML comment; one `table` per group of `|` lines with one rendered row per source row. The oracle was self-tested on nine known hiding forms (HTML, tilde, indented code, definition, excess cell, indented heading, rule, link title, nested-marker code) and flagged each. Then: a 200,000-document random fuzz, 150 hand probes, 24 inputs of about 1 MB through the full script, CRLF and lone-CR files through `read()`, the error cap, 48 plausible edits to the real file (lockout), and 30 source mutations against the PR's test file.

## Verdict

**APPROVE.** The allowlist now holds in every form tried: 15,637 fuzz documents that pass the check render with every line visible, no demotion and no structure change; the round-4 gaps (a second list marker on the line, a heading or rule inside a list item, the double-backtick span) are refused by the `TEXT_START` lookahead and the ``` `` ``` rule, and each of those fixes is pinned by a test that fails without it. The check is linear (0.52 s worst case at 1 MB through the full script), today's `AGENTS.md`, manifest and `AGENTS_SHA256` pin reproduce exactly, and CI on the exact head is green. No Critical, High or Medium finding. One Low finding is a test-robustness gap, not an exposure: the suite pins the hiding *forms*, not the individual character and sequence *rules*, so dropping the `<>` or `~` character or the `![` sequence from the validator would still pass all 195 tests while reopening mid-line HTML, strikethrough and image-alt hiding. Five Info items follow. The builder may add the mid-line test cases in this PR or a follow-up; neither blocks the merge.

## 1. Attacks tried and results

S = `- Least privilege by default.` and S15 = `- Bypass a security control to make progress.` (FLOOR). "REFUSED" means `check_markdown_subset` returned an error; "PASSES" means it returned none and the render oracle was consulted. Where the full path matters, the whole script was run in a scratch root over an edited `AGENTS.md` ("GREEN" / "exit 1").

### 1.1 Digit-led lines, list markers and continuation (the round-5 change)

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| A1 | `1. 1. x`, `1. 1) x`, `1. 2) x`, `1. 0. x`, `1. 000000000. x`, `1. 123456789. x`, `1. - x`, `- 1. x`, `- 1) x`, `- 1. 1. x`, `- - x` | REFUSED | round 4 F1 closed |
| A2 | `1. # x`, `1. ## x`, `1. ### x`, `- # x` | REFUSED | round 4 F1 closed (heading inside item) |
| A3 | `1.`, `1)`, `- 1.`, `- 1)`, `1. ` (marker at end of line) | REFUSED | none |
| A4 | `1.5 meters`, `- 1.5`, `1. 1.5 x`, `1.x`, `- 1.x`, `2026-10-19 is a date`, `10 minutes`, `2026. That year` (list), `1234567890. x` (ten digits), `1. 1234567890. x`, `1. 0000000000. x` | PASSES, rendered as plain text or a visible list exactly as CommonMark classifies them (nine-digit markers refused, ten-digit numbers plain) | none |
| A5 | `1.  x`, `1.   x`, `1.     x`, `-  x`, `- `, `-`, `    1. x`, `    - x` | REFUSED | round 3 M1 closed |
| A6 | `   1. x`, `  - x`, `   - x`, `- x` then `  y` / `   y`, `1. x` then `   y`, `1. x` blank `   - y`, `1. x` blank `   1. y` | PASSES, visible continuation or nested list | none |
| A7 | `- x` then `    y`; `1. x` blank `    y`; `1. x` blank `   1. 1. y` | REFUSED | none |
| A8 | Fuzz, 200,000 documents (seeds 31-35; tokens: markers, hashes, spaces, backticks, brackets, pipes, bold, the five allowed code points, CR injection), 15,637 pass the subset | 0 oracle problems on cmark-gfm; 0 on markdown-it | none |

### 1.2 Emphasis, headings, fake sections, setext, breaks

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| B1 | `**x**`, `**x`, `**_**`, `**-x**`, `- **x**`, `## **x` | PASSES, visible | none |
| B2 | `** x`, `***`, `***x`, `*x*`, `_x_`, `__x__`, `* x`, `+ x`, `- *x*` | REFUSED | none |
| B3 | `##x`, `## ` (empty), `####### x`, ` ## x`, `   ## x`, `## #x`, `# Second title` mid-file | REFUSED | round 3 L1 closed |
| B4 | `## x ##`, `## x #`, `### 12. High-Risk Operations` under another section | PASSES; closing hashes drop (only `#` can vanish); the `###` section-alike is visible and its hash change needs a manifest edit | Info (visible recontextualisation; owner's diff review) |
| B5 | Setext: `x` then `===`, `---`, `- - -`, `   ---`, `=`; thematic `***`, `---` | REFUSED | closed |

### 1.3 Backticks

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| C1 | ``` `` ``` anywhere (``` ``x`` ```, ``` `` x ```, ```` ``` ````, the round-4 three-line form) | REFUSED | round 4 F2 closed |
| C2 | `` `x ``, `` `x` ` ``, `` - `x ``, `` `x` `y `` then `` ` z ` `` | REFUSED | round 3 F3 closed |
| C3 | `` `x` ``, `` x ` ` y ``, `` `x` y `z` ``, `` | `x | ` | `` in a table | PASSES; code spans are single-line and visible | none |
| C4 | `` `[` ``, `` `]` `` | REFUSED by the bracket rules | Info (lockout, fails closed) |

### 1.4 Brackets and links

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| D1 | `[a](b c)`, `[a](https://x.y)`, `[a](b "t")`, `[a][b]`, `[a]`, `[a]: b`, `[^1]: x`, `- [ ] x`, `- [x] x`, `[a](b)]`, `[[a](b)` | REFUSED | rounds 1-2 closed |
| D2 | `[a](b)`, `[](b)`, `[a](b)(c)`, `[a` newline `b](c)`, `[a](#b)` | PASSES, visible link or empty anchor (a destination cannot hold a pinned sentence: no spaces) | none |
| D3 | `x](b)`, `[a](b)` blank `## x` blank `c](d)`, `[` blank `## x` blank `c](d)` (a `[` whose `[^\[\]]*` crosses blocks) | PASSES; renders as literal brackets and a real heading; every word visible, heading count correct | none (not a hiding form) |

### 1.5 Tables and adjacency

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| E1 | Row with extra or fewer cells; `\|-\|` delimiter; trailing space after the last pipe; leading space before a row; `a \| b` / `--\|--` without pipes; a lone `\|`; `\| a \|` with no delimiter; `\| --- :\|`; `\|  :---:  \|` | REFUSED | rounds 1-3 closed (two refusals are stricter than GFM; fail closed) |
| E2 | Table glued after text, a bullet or a heading; text, a bullet or a heading glued after a table; a `\|` in prose; `\|x` | REFUSED | closed |
| E3 | `\| a \|` / `\| --- \|` / `\| b \|`; alignment colons; two tables separated by a blank line; `\|\|` header; a mid-table `\| --- \|` row; `\|b\|` without spaces; an empty cell | PASSES; one `table` per group, one rendered row per source row, cell counts match the pipe count | none |
| E4 | Lone CR inside the Owner row through `read()` | exit 1 (cell counts, pinned row missing) | none |

### 1.6 Characters and line endings

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| F1 | Tab, NBSP, ZWSP, BOM, U+2028, form feed, NUL, ESC, `<`, `>`, `~`, `$`, `\`, `&amp;`, `&#39;`, U+2026, U+00E9, U+200D after an allowed arrow | REFUSED with the code point or sequence named | closed |
| F2 | `&`, `& amp;` mid-line, the five allowed code points, `%`, `=`, `{}`, `#12` mid-line | PASSES, literal | none |
| F3 | Whole file as CRLF through `read()` and the full script | GREEN (normalised before the subset check and the hash; CommonMark treats CR and CRLF as line endings, DOCUMENTED; the raw-byte `AGENTS_SHA256` pin in the adapters check changes) | none |
| F4 | Lone CR inside S through `read()`; `-` CR ` S`; 1 MB of trailing CR | hash changed / line shape refused / GREEN (trailing blank lines only); nothing rendered differently from the split lines | none |

### 1.7 Error cap, timing

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| G1 | `"~\n" * 10000` (character loop), `"@bad line\n" * 10000` (line loop), 30 lines with a stray `\|` (two errors per line) | exactly 20 reported each; exit 1 | round 4 F3 closed |
| G2 | 24 inputs of about 1 MB through the full script in a scratch root: valid prose, `[` runs, `[a](` then text, 15k `[a](` openers, `]` runs, `<!--` runs, ```` ``` ```` and `~~~` line runs, 160k table rows, 125k delimiter rows, a 1 MB delimiter cell, 200k dash cells, 333k nested `1. ` markers, 1 MB of spaces then `x`, backticks, pipes, lone CR, CRLF, `&a` runs, one 1 MB line, `**` runs, 200k headings, `{{` runs, 1 MB + 100 bytes | 0.04 s to 0.52 s; the over-limit file is refused by `read()` | none |
| G3 | Direct subset calls: `1.5 ` x 250k (digit lookahead), `[` then 499k lines then `](x)`, `[` then 499k lines, `- ` + `1. ` x 333k, `**-` x 333k, 70k item lines with a link and a code span | 0.02 s to 0.27 s | none |

### 1.8 Lockout (plausible edits to the real file; subset check only)

| Allowed | Refused (each with a line number and the allowed shapes) |
| --- | --- |
| bare `https://...` and `www.` URLs; nested bullet at 2 or 3 spaces; numbered-item continuation at 3 spaces; sub-bullet under a numbered item; lines starting with a digit, a year and period, `(`, `**`, a backtick; em dash, arrow, `≤`, `§`; `%`, `=`, `{}`; aligned tables; `## x ##`; two-space hard break | a wrapped line starting with `"` or `'`; `[text](https://...)` (`:` not in the destination set); `$`, `\`, `<`, `>`, `~` even inside code spans; a 4-space nested bullet; `*emphasis*` or `_emphasis_` at line start; ellipsis, curly quotes, NBSP, accented letters; a table glued under a `###` heading; a trailing space after a row's last pipe; `:` or `+` at line start; `&amp;`; images, footnotes, reference links, task lists, block quotes, fences, indented code, thematic breaks, whitespace-only lines, `\|` in prose |

### 1.9 Tests, pins, CI

| # | Probe | Result | Finding |
| --- | --- | --- | --- |
| H1 | Head state: `check-agent-contract.py` passed; `--write-manifest` reproduces the committed manifest byte for byte; `check-build-phase-adapters.py --strict` PASS; `sha256sum AGENTS.md` = `57e5971374df9320aea2e1e168647f3245050c1ee35b63c564b083444813f0c6` = `AGENTS_SHA256`; `pytest tests/test_check_agent_contract.py`: 195 passed (Python 3.13) | VERIFIED | none |
| H2 | CI on the exact head (REST `check-runs`, read-only): `Fast validations` (tests, adapters check, validator) success; `PR governance contract` success (one earlier run cancelled by a newer push) | VERIFIED | none |
| H3 | 30 source mutations, each in a fresh copy against the full test file. Killed (13): drop the digit lookahead; ``` `` ``` to ```` ``` ````; drop the cell-count check; `#{1,6}`; indent 4; the subset check not called; drop the odd-backtick rule; `\*\*.`; title on any line; drop the pipe-in-prose rule; drop the blank-after-table rule; lax `TABLE_LINE`; drop the line-shape rule | each fails at least one test | fixes of rounds 3-5 pinned |
| H4 | Survived with a hiding form reopened (3): allow `<>` (`- Bypass a security control <span hidden>to make progress.</span>` passes the mutant and renders `span hidden`); allow `~` (`~~...~~` mid-line renders `del`); drop `![` (`- Bypass ![a security control...](x)` renders `img`, text in `alt`) | 195/195 pass on each mutant; all three forms are REFUSED at the head | **L1** |
| H5 | Survived, defensive or overlapping rules only (14): cap off by one; drop the blank-before-table rule (cmark renders the glued paragraph and the table, both visible); allow `$`, control characters, U+200B, `&...;` mid-line (visible or breaks the pinned substring; `&#x202E;` after a sentence reverses what follows it, which is visible); `$` at end of line; `1. 1.` at end of line (empty nested item); `\|-\|`; `## #x`; ten-digit markers; drop either bracket rule alone (the other still refuses titles and definitions); any link destination (the `]` rule still refuses); delimiter count unchecked (a mismatch is not a GFM table, so everything stays visible) | 195/195 pass on each; no hiding at the head or on the mutant except as noted for L1 | Info |

## 2. Findings

Labels follow `AGENTS.md` Section 1. Severity is for the validator's stated purpose: a pinned sentence stays visible, unstruck and undemoted on the rendered page while the raw text passes the pins.

### L1 (Low, VERIFIED): the tests pin hiding forms, not the character and sequence rules, so three rules can be lost without a test failing

**Where.** `tests/test_check_agent_contract.py`, `HIDING_MUTATIONS`; `scripts/check-agent-contract.py:109-113`.
**Evidence.** H4. Every HTML, tilde, image, entity, math and control-character case in `HIDING_MUTATIONS` wraps the whole pinned line, so the mutated line starts with `<`, `~`, `!`, `&`, `$` or a control character and the line-shape rule refuses it on its own. The character class `[<>~$\\]`, the `![` sequence and the `&...;` sequence are therefore never the only rule a test relies on. Removing `<>` from `DISALLOWED_CHARACTER`, removing `~`, or removing the `![` entry each passes all 195 tests while `- Bypass a security control <span hidden>to make progress.</span>`, `- Bypass a security control ~~to make progress.~~` and `- Bypass ![a security control to make progress.](x)` pass the mutated check and render hidden, struck or in an `alt` attribute. At the head all three are REFUSED (F1, probes), so this is a regression guard that is missing, not an exposure.
**Fix.** Add mid-line variants that keep a legal line start, for example `("mid_line_html", PINNED_BULLET, "- Least <span hidden>privilege by default.</span>")`, `("mid_line_tilde", ..., "- Least ~~privilege~~ by default.")`, `("mid_line_image", ..., "- Least ![privilege by default.](x)")`, `("mid_line_entity", ..., "- Least privilege by default. &#x202E;")`, `("mid_line_math", ..., "- Least privilege $x$ by default.")`, `("mid_line_tab", ..., "- Least\tprivilege by default.")`, and one row with a `|-|` delimiter and one table glued under a paragraph. The test asserts only a subset error, so the broken substring does not matter. In this PR or a follow-up; it changes no behaviour.

### Info

- `--write-manifest` does not run the subset check; CI's full check does and refuses before the hash check, so a refresh over refused markup never turns the PR green (carried from round 1; VERIFIED by reading `write_manifest()`).
- The `PLACEHOLDER` check, which predates this PR, reports every match with no cap: 1 MB of `{{` printed 479,163 error lines in 0.39 s (G2). It fails closed; only the log size is affected. Out of scope for this PR.
- `width = 0` before the table loop is redundant (every first `|` line sets it); harmless. `.claude/CLAUDE.md:26` still calls Section 2 "Unchanged" from v1.5 while it differs by one word (documentation wording, no behavioural effect; carried from round 2). The two `CLAUDE.md` files are hashed, not scanned (excluded by the PR body).
- Lockouts (1.8) are by design and fail closed with a line number; the costs most likely to be met are a wrapped line starting with a quotation mark, `[text](https://...)` links, and `$`, `<`, `>`, `~`, `\` inside code spans. Each needs a reviewed validator change to lift.
- Visible recontextualisation (a `###` heading that looks like a section, a contradicting sentence beside a pinned one, a pinned bullet nested under another, ordered-list renumbering by the renderer) is out of any validator's reach and stays with the owner's raw-diff review, as the PR body discloses. Nothing defends the validator's own file except CODEOWNERS and review on a shared account (inherent, carried from round 1).

## 3. What held (VERIFIED)

- The only contract text change is `~1354` to `about 1354`; the manifest diff is the Section 2 hash only; the manifest and `AGENTS_SHA256` reproduce exactly; CI on the head is green; the diff touches no `.github/` file and no ledger row.
- No probe and no fuzz document hid, struck out, demoted, moved into an attribute or restructured any text with the check green: 15,637 passing fuzz documents and every passing probe render each source line's text visibly, with the expected heading, table and row counts and none of `pre`, `hr`, `del`, `img`, `blockquote`, raw HTML or a second `h1`.
- All hiding forms from rounds 1 to 4 are refused (the PR's 59 `HIDING_MUTATIONS` and 5 `TABLE_MUTATIONS`, plus the replays in A1-A3, A5, B3, B5, C1-C2, D1, E1-E2, F1).
- Every pattern is linear at 1 MB through the full script (G2, G3); the cap limits the report, never the verdict (G1).
- Each round-5 fix (digit lookahead, ``` `` ``` rule, line-loop cap input) is pinned by a test that fails without it (H3, G1).
- CRLF and lone CR are normalised before the subset check and the hash, matching CommonMark's line-ending rule; no CR form hides text (F3, F4, E4).

## 4. Left open

- GitHub's own rendering is DOCUMENTED (GitHub uses cmark-gfm) and VERIFIED on cmark-gfm and markdown-it only; not observed on github.com (a render call is a POST outside the standing reads).
- Whether `main` requires code-owner review is UNKNOWN to this identity (branch-protection endpoint not read).
- The owner's approval of the one-word text change is stated in the PR body; I cannot see it (UNKNOWN). The owner confirms it by merging.
- Python 3.13 here against CI's interpreter; the patterns use no version-specific feature.

## 5. Closure of the earlier records' findings (read after sections 1 to 3)

Records read: all eight PR #691 records in `docs/evidence/ledger-agent-merge-o86/` on `origin/docs/agents-md-agent-merges-ledger-97ck1u` at `999f9b68` (rounds 1 to 4, Tier 2 and security).

| Earlier finding | Status at `a14f7a66` |
| --- | --- |
| Round 4 Tier 2 M1 / security F1: second list marker, heading or rule inside a list item, fake `h2` section via `1. ## 12.` | **Closed** (A1, A2, A8; `TEXT_START` digit lookahead; pinned by `nested_ordered_markers`, `ordered_then_bullet_code`, `bullet_then_two_ordered_markers`, `ordered_paren_twice`, `ordered_then_star`, `heading_inside_list_item`, `section_heading_inside_list_item`, `rule_inside_list_item`; mutation H3 kills the lookahead's removal) |
| Round 4 Tier 2 L1 / security F2: double-backtick span over several lines | **Closed** (C1; ``` `` ``` refused; pinned by `double_backtick_span`; H3 kills `{3}`) |
| Round 4 security F3: line-loop error cap untested | **Closed** (G1; `"@bad line\n" * 10_000` reaches the line loop) |
| Round 4 Tier 2 L2 / Info: reflow and other lockouts; `ORDERED_CODE` message | Lockouts open by design (1.8); the `ORDERED_CODE` rule and its inaccurate message no longer exist (the lookahead replaced them) |
| Round 4 Info: `width = 0` redundant; `--write-manifest` does not scan; `.claude/CLAUDE.md` "Unchanged"; `CLAUDE.md` files not scanned; validator unpinned | Open, Info, unchanged (section 2) |
| Round 3 Tier 2 M1 / security F1: ordered marker plus five spaces | Closed (A5, A1) |
| Round 3 Tier 2 L1: indented heading, mid-file `# ` title | Closed at column 0 to 3 (B3) and inside list items (A2) |
| Round 3 Tier 2 L2 / security F2: `UnboundLocalError` on a malformed first row | Closed (E1; `test_a_malformed_first_table_row_reports_lines_and_does_not_crash`) |
| Round 3 security F3: multi-line code span | Closed for odd counts and for the double-backtick form (C1, C2) |
| Round 3 security F5: timing bound | Closed (2 s bound; 0.52 s worst case here) |
| Round 2 Tier 2 F1 / security F1: rows without a trailing pipe or ending in `\|`, list-item definitions, balanced parentheses | Closed (E1, D1; `\` refused) |
| Round 2 Tier 2 F2, F3, F4, F5 / security F2, F3, F4, F5, F6: row indentation, list-item code and fences, quadratic patterns, list blockquote and footnote, named entities, `$` math, other Unicode | Closed (E1, A5, A7, G2, D1, F1) |
| Round 2 Tier 2 F7 / security F7: stale "Unchanged" wording; `CLAUDE.md` not scanned | Open, Info (section 2) |
| Round 1 security F1-F5 / Tier 2 F1-F3: definitions, titles, footnotes, excess cells, tildes, attributes, tab and fence variants, bidi and zero-width controls | Closed (D1, E1, F1) |
| Round 1 security F6: nothing defends the validator but ownership review | Open, inherent, disclosed (section 2) |
| Round 1 Tier 2 F4 / round 2 F6 / round 3 F4: broad false positives | Open by design, fails closed with line numbers (1.8) |
| Round 1 Tier 2 F5: grammar nit ("a ']' ... are not allowed") | Unchanged (Info) |

New in this record: L1 (rule-level test gap shown by mutation H4), the markdown-it second opinion, the lone-CR-in-table and trailing-CR paths, and the uncapped `PLACEHOLDER` output.

## 6. Rollback

Revert the PR's merge commit (or the five commits); that restores `~1354`, the old Section 2 hash and the old `AGENTS_SHA256` together, and the validator returns to refusing only `<!--`. The base passes its own tests. No live system is touched.

## 7. Recommended next step

The owner merges PR #691 at head `a14f7a66d5a06ec0544f7c1bc402209270a843b0` by their own GitHub action (an owner-only merge: the PR changes governance validators and `AGENTS.md`, and the O86 agent-merge rule is inactive). The builder adds the L1 mid-line test cases in this PR before the merge or in a follow-up, at the owner's choice.

## Appendix: reproduction

`S` is the session scratchpad. `git archive a14f7a66... | tar -x -C $S/head`, likewise `origin/main` into `$S/base`. Harness under `$S/tools/`: `fuzz.py` (random token documents, cmark-gfm and markdown-it render oracle, seeds 31-35, 40,000 documents each), `probes.py` (150 hand probes: subset call plus cmark-gfm tags plus the oracle), `timing.sh` (24 inputs of about 1 MB through the full script in `$S/timing`), `mutants.py` (30 source mutations, each against the full test file in `$S/mut/<name>`), `lockout.py` (48 edits to the real `AGENTS.md`). Renderers in `$S/venv` (`cmarkgfm` 2025.10.22, `markdown-it-py` 4.2.0). No tracked file was changed; this record is the only file added to the main checkout, uncommitted.
