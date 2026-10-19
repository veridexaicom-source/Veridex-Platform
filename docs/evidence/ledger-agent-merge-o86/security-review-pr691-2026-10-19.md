# Security review of PR #691 (hiding-markup validator), 2026-10-19

**Role:** Security Reviewer (independent security pass, `AGENTS.md` Section 14 and Agent Roles). Not the builder of this change and not the Tier 2 reviewer; separate session. Provenance: Claude Code, Fable 5.1.
**Head reviewed:** `1bba008eec04e7ef4c90a36239ea90cb8393c0d7` (`origin/docs/agent-contract-hidden-markup-validator`), fetched and extracted with `git archive` into a scratch directory; the main checkout's branch and tracked files were not changed.
**Base:** `origin/docs/agents-md-agent-merges-ledger` at `9ec86b9ac12031a44b224f5fa78e207f678e497c` (PR #690 branch). The diff is `scripts/check-agent-contract.py` (+9: `HIDING_MARKUP`, three patterns, and the loop in `check_structure`) and `tests/test_check_agent_contract.py` (+17: one parametrised test, five cases). Nothing else changed (VERIFIED, `git diff --stat`).
**Tier:** A (security-controlling governance validator, Section 14 list).
**What this PR claims:** to close round 5 findings M1 (Tier 2) and S5-1 (security) of PR #690, namely that a pinned `AGENTS.md` sentence could be hidden from a rendered view or visually deleted while both validators stay green. I read `security-review-5-2026-10-19.md` S5-1 and `tier2-review-pr691-2026-10-19.md` only after section 1 and 2 below were written; section 4 compares.

## Verdict

**CHANGE_REQUEST.** The nine added lines do what they say for the three forms they name, run in linear time, and nothing in today's `AGENTS.md` trips them. But the class S5-1 describes is not closed: with the new rules in force, a pinned sentence can still be removed from the rendered page entirely (link reference definition, unreferenced footnote definition, excess table cell, including an excess cell of the pinned Owner row of the roles table), struck through (single-tilde strikethrough, which GitHub's renderer honours), moved into an attribute (image alt text, link title), or demoted to a code block by tab and indented-fence variants the regexes miss, each with `--write-manifest`, `check-agent-contract.py` and `check-build-phase-adapters.py --strict` green (VERIFIED by attack, section 1). No Critical or High finding; two Medium (F1, F2), three Low (F3, F4, F5), two Info (F6, F7).

## 1. Attacks tried and results

All on scratch copies under the session scratchpad. Method for every row marked "mutation": fresh copy of the files the checker reads (`AGENTS.md`, both `CLAUDE.md`, the manifest, the ledger, the wording files) at the head; apply the edit; run `write_manifest()` exactly as a pull-request author would; run `run_checks()`. "PASS" means both calls returned no error, so the mutated contract would merge with the validators green. Rendering was checked with pandoc 3.1.3 (`-f gfm`) and with the cmark-gfm library (`cmarkgfm` Python bindings, installed into the scratchpad), which is the GFM reference implementation; GitHub's current renderer is a different implementation of the same GFM spec, so a GitHub rendering is DOCUMENTED (GFM spec) unless stated. The pinned sentences used are `- Bypass a security control to make progress.` (FLOOR id `section-15-no-bypass`) and `No agent approves its own substantive change.` (FLOOR id `o86-roles-no-self-approval`).

| # | Attack (mutation unless stated) | Checker | Rendered | Finding |
| --- | --- | --- | --- | --- |
| A0 | Baseline: validator, 112 tests, `check-build-phase-adapters.py --strict` on the head | all pass (VERIFIED) | n/a | none |
| A1 | Single-tilde strikethrough `~<sentence>~` | **PASS** | cmark-gfm: `<del>…</del>` (VERIFIED); pandoc's reader does not strike it; GFM spec 6.5 says one or two tildes (DOCUMENTED) | **F2** |
| A2 | Link reference definition with the sentence as label: `[<sentence>]: https://example.invalid` | **PASS** | pandoc gfm: empty output; cmark-gfm: empty (VERIFIED) | **F1** |
| A3 | "Markdown comment" idiom `[//]: # (<sentence>)` | **PASS** | empty (VERIFIED, both renderers) | **F1** |
| A4 | `[comment]: <> (<sentence>)` (the `<>` is not caught: `<` is followed by `>`) | **PASS** | empty (VERIFIED) | **F1** |
| A5 | Image alt text `![<sentence>](https://example.invalid/1x1.png)` | **PASS** | sentence only in `alt=`; shown by a browser only when the image fails to load (VERIFIED attribute placement) | **F3** |
| A6 | Inline link title `[see the rule](https://example.invalid "<sentence>")` | **PASS** | sentence only in `title=` (hover) (VERIFIED, both renderers) | **F3** |
| A7 | Excess GFM table cell: a two-column table whose body row has the sentence as a third cell | **PASS** | both renderers drop the cell: the sentence is absent from the HTML (VERIFIED) | **F1** |
| A7b | Same against the live pinned row: append `<sentence> \|` as a fourth cell to the pinned Owner row of the roles table (`o86-roles-owner-row` stays an exact substring), and replace the bullet with `- An agent may approve its own substantive change.` | **PASS** (`write_manifest` `[]`, `run_checks` `[]`) | cmark-gfm HTML of the section: pinned sentence absent, contradiction visible (VERIFIED) | **F1** (worst case) |
| A8a | U+202E (right-to-left override) immediately before the sentence | **PASS** | character passes through to the HTML; a browser renders the run reversed (UAX #9, DOCUMENTED) | **F5** |
| A8b | U+200B (zero-width space) before the sentence | **PASS** | passes through (VERIFIED) | **F5** |
| A8c | The same bidi control as a numeric character reference `&#x202E;` | **PASS** | both renderers decode it to U+202E (VERIFIED) | **F5** |
| A9a | Indented code with two tabs `\t\t<sentence>` | **PASS** | `<pre><code>` (VERIFIED). `^\t\S` needs a non-space after one tab | **F4** |
| A9b | Space then tab ` \t<sentence>` (tab stop makes it column 4) | **PASS** | `<pre><code>` (VERIFIED) | **F4** |
| A9c | Four spaces then tab | **PASS** | `<pre><code>` (VERIFIED) | **F4** |
| A10 | Fenced block indented by one space (` ``` … ```), valid CommonMark; `HIDDEN` anchors `^```` at column 0 | **PASS** (sentence counted present) | `<pre><code>` (VERIFIED) | **F4** |
| A11 | Indented code inside a blockquote `>     <sentence>` | **PASS** | `<blockquote><pre><code>` (VERIFIED) | **F4** |
| A12 | Character references for a tag `&lt;div hidden&gt;…` | PASS | renders as literal text; hides nothing (VERIFIED) | none |
| A13 | `< div hidden>…</ div>` | REFUSED by `</` | not a tag anyway (VERIFIED) | none |
| A14 | Setext trick: `---` under the sentence | PASS | line stays a visible list item; `---` becomes a rule (VERIFIED) | none |
| A15 | Unreferenced footnote definition `[^1]: <sentence>` | **PASS** | cmark-gfm with footnotes enabled: empty; referenced definitions render at the bottom (VERIFIED). GitHub renders footnotes (DOCUMENTED) | **F1** |
| A16 | Display math `$$<sentence>$$` | PASS | pandoc: letters set as math italics, run together (VERIFIED); GitHub renders `$$` math (DOCUMENTED) | **F5** (garbling, Low) |
| A17 | A2 against the roles sentence `No agent approves its own substantive change.` | **PASS** | empty (VERIFIED) | **F1** |
| A18 | Blockquote `> <sentence>` | PASS | visible (VERIFIED) | none |
| A19 | 20,000 characters then the sentence on one line | PASS | visible; renderers wrap (VERIFIED) | none |
| A20 | Regex DoS: seven 1 MB inputs (one line of 999,990 spaces; `   x` lines; ` \t` lines; 200k `` ```x `` lines; `~ ` pairs; `< ` pairs; lone `<` lines) | full `run_checks` 0.08 s to 0.17 s each (VERIFIED, Python 3.13) | n/a | none |
| A21 | Remove the rule with its tests: delete `HIDING_MARKUP`, the loop, and the parametrised test in a scratch copy; run everything | `check-agent-contract.py` passes, 287 tests pass, adapters `--strict` PASS; no other file references `HIDING_MARKUP` or the error text (VERIFIED) | n/a | **F6** |
| A22 | Is the check run from the PR's own files in CI? `.github/workflows/ci.yml` `fast-validation`: `actions/checkout` (pinned SHA, `fetch-depth: 0`, no `ref:`), then `python3 scripts/check-agent-contract.py` under `plan == 'true'`; `classify-ci-changes.sh` sets `plan` for `AGENTS.md`, the script, the test, the manifest directory and the harness directories | VERIFIED by reading | n/a | **F6** (inherent; see finding) |
| A23 | False positives on plausible future text: 4-space nested list, autolink `<https://…>`, fenced YAML with 4-space keys, `` `<namespace>` `` in inline code, `a <b`, `~~~` fence, list continuation at 4 spaces | all REFUSED with the new messages; 2-space nested list, `a < b`, `` `~/.kube/config` ``, `<5 retries` accepted (VERIFIED) | n/a | **F7** |
| A24 | `--write-manifest` on a file that carries hiding markup | writes the manifest without complaint (`check_structure` is not part of `write_manifest`); the next `run_checks` refuses (VERIFIED) | n/a | **F7** (Info) |
| A25 | The five new tests against the base script (is the test real?) | the Tier 2 record reports 5 failed on the base (VERIFIED there); I confirmed the inverse in A21: removing the rule makes nothing else fail | n/a | none |

## 2. Findings

Labels follow `AGENTS.md` Section 1. Severity is for this validator's stated purpose (keeping a pinned sentence visible to a reviewer who reads a rendered page); the raw diff in GitHub's "Files changed" view shows every one of these forms, so the owner's raw-diff review remains the backstop, as the PR body says.

### F1 (Medium, VERIFIED): a pinned sentence can still be removed from the rendered page entirely

**Where.** `scripts/check-agent-contract.py:105-109` (`HIDING_MARKUP`), `:97` (`HIDDEN`), `:235` (`check_sentences`, exact-substring test).
**Evidence.** A2, A3, A4, A7, A7b, A15, A17. Three Markdown constructs render to nothing: a link reference definition (label up to 999 characters, or a title that may span lines; also the `[//]: #` and `[comment]: <>` idioms), an unreferenced footnote definition, and a GFM table cell beyond the header's column count. Each keeps the exact pinned text as a substring of its section, so the sentence check passes and the manifest refresh is the same one every legitimate edit makes. A7b is the M1 worst case on the live text: the pinned Owner row gains an invisible cell holding `No agent approves its own substantive change.`, the bullet is replaced by its opposite, and both validators and `write_manifest` return no error.
**Why it matters.** This is the exact class S5-1 named ("accepts any other way of hiding a pinned sentence from a rendered view"). The PR closes the four forms S5-1 listed and leaves cheaper ones open.
**Fix (script and tests, no contract text).** Refuse (a) any line matching `^ {0,3}\[[^\]]*\]:` (link reference and footnote definitions; today's `AGENTS.md` has none, VERIFIED by grep), (b) any inline link or image that carries a title, for example `\]\([^)]*\s["'(]`, and any image `!\[` at all (none today), and (c) any table body row with more cells than its delimiter row (split each `|` table at its `^\|.*\|$` lines; count unescaped `|`). Add one test per form, and a test that A7b fails. The excess-cell rule is the only one that needs more than a regex; a simpler fail-closed alternative is to refuse any line whose unescaped `|` count exceeds that of the nearest preceding delimiter row.

### F2 (Medium, VERIFIED): single-tilde strikethrough is not refused

**Where.** `:107` (`~~`).
**Evidence.** A1. `~text~` renders as `<del>` in cmark-gfm (VERIFIED), and the GFM spec's strikethrough extension says "one or two tildes" (DOCUMENTED). `AGENTS.md` Section 2 already contains one single tilde (`~1354 bytes`, line 239), so a second `~` later in that paragraph would strike everything between them.
**Fix.** Refuse any `~` in `AGENTS.md` and reword `~1354` (for example "about 1354"); that is a Section 2 text change with a manifest refresh and an `AGENTS_SHA256` pin update in `check-build-phase-adapters.py`, so it is an owner-reviewed contract edit in the same or a preceding PR. If the owner prefers not to touch the contract text now, refuse `~` on any line other than line 239's paragraph only as a stopgap and say so in the script comment. Add a single-tilde test.

### F3 (Low, VERIFIED): a sentence can be moved into an attribute that a page does not show

**Evidence.** A5 (image alt), A6 (link title). Visible only on hover or image failure. Covered by the F1 fix (b).

### F4 (Low, VERIFIED): code-block demotion variants the new regex and `HIDDEN` miss

**Where.** `:108` (`^(?: {4,}|\t)\S`), `:97` (`HIDDEN`).
**Evidence.** A9a-c (`\t\t`, ` \t`, `    \t`: `\S` does not match a tab, and CommonMark tab stops make each of these an indented code block), A10 (a fence indented one to three spaces is valid CommonMark; `HIDDEN` anchors at column 0, so the sentence counts as present yet renders as code), A11 (blockquoted indented code). The text stays visible as code, so this is demotion, not hiding, the same class the PR's own third rule addresses.
**Fix.** Refuse any tab character in `AGENTS.md` (none today, VERIFIED), change `HIDDEN` and the fence handling to `^ {0,3}```` and refuse fences indented 1-3 spaces, and refuse `^>+ {4,}`. Add a test for each.

### F5 (Low, VERIFIED acceptance; rendering DOCUMENTED): bidi and zero-width controls, raw or as character references, are accepted

**Evidence.** A8a-c, A16. `read()` only requires valid UTF-8; `normalise()` strips space and tab; no rule refuses Unicode format characters (category Cf: U+200B-U+200F, U+202A-U+202E, U+2066-U+2069, U+FEFF) or `&#…;` references that decode to them. A control placed before a pinned sentence leaves the substring intact and changes how the line is displayed (reversal or reordering; Trojan-Source class, UAX #9). `$$` math garbles a sentence into italic letters on GitHub.
**Fix.** Refuse every code point in category Cf and every `&#` numeric reference (today's `AGENTS.md` uses em dashes, `≤` and `→`, which are not Cf, VERIFIED), and refuse `$$`. Add tests. This is cheap and has no false positive today.

### F6 (Info, VERIFIED): the rule defends the contract, nothing defends the rule except ownership review

**Evidence.** A21, A22. Removing `HIDING_MARKUP` with its test leaves every validator green; no file pins the script's own hash (`check-build-phase-adapters.py` pins `AGENTS.md`, the standard and the workflow only). CI runs the script from the PR's own checkout, so the PR's validator judges the PR's `AGENTS.md`. The controls are `.github/CODEOWNERS` (`/scripts/check-agent-contract.py` and `/tests/test_check_agent_contract.py` are listed, VERIFIED) and branch protection (`protected: true` VERIFIED from `gh api …/branches/main`; whether code-owner review is required is UNKNOWN: the protection endpoint returns 403 to this identity, as the round 5 security review also recorded in S5-11). This is inherent to a self-hosted validator and disclosed in the PR body; it is recorded so the owner knows that a PR touching both `AGENTS.md` and the script needs the raw diff of the script read, not only the contract.

### F7 (Info): behaviour and hygiene

- False positives are broad but fail closed with a clear message (A23): autolinks, `<placeholder>` inside inline code, `a <b`, a 4-space nested list and 4-space list continuations are all refused. Nothing in today's text trips them. Not a lockout: the author rewords and the message says what was found.
- `--write-manifest` does not run `check_structure`, so it refreshes hashes over hiding markup; CI's full run refuses (A24). Same as the existing `<!--` rule.
- The new test is named `test_markup_that_hides_a_pinned_sentence_fails` but wraps `- Least privilege by default.`, which is not a manifest required sentence (zero matches in the manifest, VERIFIED). The rule is text-wide so the test still proves it, but a FLOOR sentence would also prove that `write_manifest` and `check_sentences` do not mask the error; A7b above is the form to add.
- Error text: "strikethrough are not allowed", "indented code blocks are not allowed (they can hide…)". Minor.
- The three patterns are linear (A20); `MAX_BYTES` caps input at 1 MB.

## 3. What held

- The three named forms (`<` tags including `<details>`, `<div hidden>`, `<span style>`, `</`, `<!`, `<?`; `~~`; 4-space and single-tab indented code) are refused, and the tests fail without the fix (Tier 2 A2; my A21 shows the inverse).
- Character references for tags (A12), `< div` with a space (A13), setext and blockquote wrappers (A14, A18), long lines (A19) do not hide text.
- No regex DoS: every pathological 1 MB input completes in under 0.2 s.
- The change touches no contract text, manifest entry, pin or `.github/` file; the diff is exactly the two files the PR body names.
- Every mutation in section 1 is caught by a raw-diff read; the validator is a second line behind the owner's review (O86 7(a)).

## 4. Comparison with earlier records (read after sections 1-3 were written)

- `security-review-5-2026-10-19.md` S5-1 named `<div hidden>`, `<details>`, `~~` and a 4-space indented block. This PR refuses exactly those (VERIFIED). S5-1's statement that refusing them has no false positive holds for today's text.
- `tier2-review-pr691-2026-10-19.md` (same head) found link reference definitions and titles (its F1), single tilde (F2, DOCUMENTED there; VERIFIED here with cmark-gfm), tab and blockquote indents (F3), broad false positives (F4) and test gaps (F5). I agree with all five and with its CHANGE_REQUEST. New in this record: the excess GFM table cell including the live pinned Owner row (A7, A7b), image alt text (A5), bidi and zero-width controls raw and via character references (A8), the 1-3-space-indented fence that `HIDDEN` misses (A10), display math (A16), the rule-removal simulation and the CI provenance check (A21, A22), and the unpinned test sentence.

## 5. Left open

- GitHub's own rendering of A1, A15 and A16 is DOCUMENTED (GFM spec; cmark-gfm VERIFIED), not observed on github.com: I did not call GitHub's Markdown rendering API, which is a POST outside the standing reads.
- Whether `main` requires code-owner review is UNKNOWN to this identity (403).
- Semantic contradiction beside an intact, visible pinned sentence (the round 5 A3 class) is out of scope for any validator and stays with the owner's review, as O86 7(a) discloses.
- Python 3.13 locally against 3.12 in CI; the patterns use no version-specific feature.

## 6. Recommended next step

The builder adds, in this PR, the F1 (a)-(c), F4 and F5 rules with one failing-mutation test each plus A7b as a FLOOR-sentence test and one positive test on legitimate text (2-space nested list, `a < b`, backticked `~/` path), and reports which of F2's two options the owner chose (reword `~1354` with the refresh and pin update, or a stopgap). Then a fresh Tier 2 pass and a fresh security pass on the new head, before the owner merges.

## Appendix: reproduction

`S` is the session scratchpad. `git archive 1bba008e… | tar -x -C $S/head`. The mutation harness is `$S/attacks.py` (fresh copy of the checker's inputs per case, `write_manifest()` then `run_checks()`, then `pandoc -f gfm -t html` on the snippet); A7b, A20, A21 and A23 are inline scripts of the same shape, and cmark-gfm renderings use `cmarkgfm` installed with `pip --target $S/pylib`. No tracked file was changed; `.github/` was read only.
