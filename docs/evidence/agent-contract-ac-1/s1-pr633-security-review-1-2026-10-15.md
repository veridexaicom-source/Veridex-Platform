# PR #633 security review 1 (S-1 live citation edits)

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (independent, adversarial, read-only) |
| Model | claude-opus-5-5 (self-report) |
| Target | PR #633, branch `docs/ac1-s1-live-citation-edits`, veridexaicom-source/Veridex-Platform |
| Head reviewed | `8002add95d4350860eaf8c88b7bcba872dc1f5a0` (matches `gh pr view` headRefOid) |
| Base | `a48f7f2c91b592b0177f44e382508742c8ee5724` (merge-base = base) |
| UTC window | 2026-10-15 07:56:32 to 08:02:05 |
| Independence | Author is the Builder, claude-sonnet-5-5 (commit trailer "Claude Sonnet 5.5"). This review is a different model and a fresh session, no contact with the parallel Tier 2 reviewer. I did read the Builder's session transcript, only to extract the exact script commands it ran (check 4). |
| Clone | Own scratch clone `scratchpad/s1-pr633-sec-clone/repo`, clean at the end |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.**

No new text widens what an agent may do. All three edits narrow the v1.5 meaning to the v2.0 one or match it. No secret material is in the diff. The scripts the Builder ran wrote nothing, read no secret and contacted no cluster. No rotation is indicated.

## Per-check results

1. **Diff scope** (`VERIFIED`). There are exactly 3 files, +6/-5, text only. `secret-register.yml` parses to the same structure with PyYAML. A structural diff finds 1 difference, `/secrets[17]/purpose`, with the same keys, order and types. The `purpose` field is consumed only by `lint-secret-register.py:485`, which uses it for the empty/placeholder check. No other script, test or the CI workflow parses its text (grep of `scripts/`, `tests/`, `.github/workflows/ci.yml`). The diff has no key, token, generated file or behavior field.
2. **Narrow or widen** (`VERIFIED` against `AGENTS.md` §4 at the base; AGENTS.md is unchanged by the PR).
   - secret-register: "each use recorded per `AGENTS.md` §4 rule (5)". Rule (5) covers both kinds of use: agent use goes through rule (2), which needs the owner's typed authorization and a record within 24 hours, and owner use is recorded within 24 hours with the template fields. The sentence narrows v1.5, which had no named authorizer. It names only *recording*, though, not the prior authorization (F1).
   - minio-operations: "an agent performs no emergency mutation; the owner performs it and records it within 24 hours ..." matches rule (1). As a summary it leaves out the at-most-24h expiry, the 3-working-day post-incident review and the second approver. It cites rule (1), so nothing is weakened (F2).
   - unit-15 D6: "emergency mutation performed by the owner (rule (1))". This matches §14.1 ("The repository owner authorizes any action on the live cluster") and §14.2 line 296 (already "performed by the owner"). No agent step in the plan becomes impossible: the Git route (`Prune=false`) stays open to an agent through GitOps. There is no contradiction. A minor pre-existing wording difference with §14.2 is noted in F4.
3. **Residual v1.5 citations** (`VERIFIED`, grep `CLAUDE.md` in each file at the head).
   - `secret-register.yml`: none.
   - `minio-operations.md`: none. Lines 11 and 183 both cite `AGENTS.md`.
   - `unit-15-sops-age-plan.md:16`: "`.claude/CLAUDE.md` sections 6, 8, 9, 12" in Governing decisions. The plan is dated 2026-10-08, before the D1 merge (2026-10-12), so the redirect date rule resolves it to v1.5. §12 v1.5 says "authorization from the user", which is weaker than the v2.0 owner's own interactive message. §6 and §9 are unchanged and §8 v1.5 is stricter. This is a live but non-operative reliance, and it is not in S-1's or S-2's lists (F3).
   - `unit-15-sops-age-plan.md:113`: "High-risk operation under CLAUDE.md section 12 ... explicit owner authorization first". This one names the owner. It does not carry the v2.0 qualifier "typed directly in the current session", but `AGENTS.md` §16 applies regardless. Not weaker in effect, consistent with S-1 notes' "live, not weaker".
4. **Builder script runs** (`VERIFIED` from the Builder transcript, main session jsonl, 07:54:24Z, and from the source). The loop was `for s in $(grep -l secret-register scripts/*.py); do python "$s"; done`, with **no arguments**, in worktree `C:\Users\Daniel\Documents\vp-s1`.
   - `gate14-closure-checks.py`: the argv check at line 243 exits with usage before `b9()`. No kubectl call and no break-glass use (B9 would have used both).
   - `lint-secret-register.py`: reads tracked files through `git ls-files`. No network, no writes.
   - `new-auth-secrets.py`: `shutil.which` sops/openssl, then an existence check, then a refusal (`SystemExit`) **before** `build()`. No value is generated, nothing is encrypted or written, nothing is decrypted (`--verify` was not passed), and no network is used.
   - `new-ghcr-pull-secret.py`: argparse fails because `--token-file` is required (line 97). This happens before the token is read and before sops runs.
   - `new-temporal-ui-basic-auth.py`: imports bcrypt, `which sops`, then `Path.exists()` on the repo output and on `~/.config/veridex/temporal-ui-basic-auth`, then a refusal. The custody path outside the worktree was only stat'ed, never opened or written. No password is generated.
   - The disclosure "no secret was created or read" is accurate. **No rotation is indicated.**
5. **PR body and checks** (`VERIFIED`). The claims are accurate (3 files +6/-5, lint results reproduced). "Fast validations" and "PR governance contract" pass on run head `8002add9` (`pull_request`). The other checks are skipping. The disclosure does not name the arguments used; they were none (F5, Info).
6. **Validators in my clone at the head**: `check-agent-contract.py` passes, `check-build-phase-adapters.py --strict` passes, `lint-secret-register.py` passes (70 entries), `lint-plan-template.py` and `lint-plan-integrity.py` pass on both markdown files. All exit 0.
7. **Mutation sanity** (`VERIFIED`). I made three edits: secret-register to "an agent may use the break-glass kubeconfig without recording or authorization", minio-operations to "an agent may perform an emergency mutation", and unit-15 to "performed by an agent". All five validators still passed. I restored the files with `git checkout -- .`, the tree was clean and lint was green again. This is the known gap: only text review guards these lines.

## Findings

| ID | Severity | Label | Where | Attack | Recommended replacement |
| --- | --- | --- | --- | --- | --- |
| F1 | Low (non-material) | VERIFIED | `docs/security/secret-register.yml:291-292` | A reader of the register alone sees "each use recorded", not "authorized first". An agent could read it as record-after-use. Rule (5) itself closes this, and `kubectl-access.md:90` spells it out. | "...each use governed by `AGENTS.md` §4 rule (5): an agent's use, even read-only, needs the owner's rule (2) authorization first; every use is recorded within 24 hours." |
| F2 | Low (non-material) | VERIFIED | `docs/data-plane/minio-operations.md:11-14` | The summary of rule (1) leaves out the 24h maximum expiry, the 3-working-day post-incident review and the second approver. It cites rule (1), so it is not weaker. | "...and reconciles or reverts to zero drift by the expiry (at most 24 hours), with a post-incident review within 3 working days, rule (1))" |
| F3 | Low | VERIFIED | `docs/Engineering Documents/unit-15-sops-age-plan.md:16` | A pre-merge citation of `.claude/CLAUDE.md` §12 resolves to v1.5 "from the user". It has the same shape as S-2 but is not in S-2's list. `AGENTS.md` §0/§16 holds it, and lines 113 and 291 name the owner. | "`AGENTS.md` sections 6, 8, 9, 12" (in this PR, or recorded with S-2 for the next plan revision) |
| F4 | Info | VERIFIED | unit-15 D6 row vs §14.2 line 295-297; minio-operations line 11 vs 183 | Pre-existing wording drift. §14.2 puts `Prune=false` under "recorded as an emergency mutation", although a Git `Prune=false` is not a direct write. minio-operations:183 says "record the reason, scope and expiry before doing it", while line 11 says within 24 hours and lists more fields. Both are stricter or equal, not weaker. | None needed now; align at the next revision. |
| F5 | Info | VERIFIED | PR body, Disclosure | It does not say the scripts ran without arguments. That fact is what makes them harmless: B9 with `B9` would use the break-glass kubeconfig, and `--verify` would decrypt. | Append: "All five were run with no arguments; each exited at its argument or existence check before generating, decrypting or contacting any cluster." |
| F6 | Info | UNKNOWN | unit-15 Document Control (`Last revised 2026-10-08`, rev 1.0.0) | The plan text was changed on 2026-10-15 with no revision or date bump. The standard does not clearly require a bump for a conformance edit. | Tier 2 / owner to decide; no security effect. |

## Commands (all in own clone or read-only)

- `git clone --no-checkout <local repo>`; `git checkout 8002add9`; `git diff --stat a48f7f2c...HEAD`; `git diff a48f7f2c...HEAD`
- `python tools/yamldiff.py base-reg.yml repo/docs/security/secret-register.yml` (1 difference)
- `git show 6f63cc5c:.claude/CLAUDE.md` (v1.5 §4, §12); `sed` of `AGENTS.md` §4
- `grep -n "CLAUDE.md\|AGENTS.md"` in the three files; grep of `purpose` and `secret-register` consumers
- Read (source only) the five scripts; transcript extraction of the Builder's command and its output
- `gh pr view 633 --json ...`; `gh pr checks 633`; `gh run view 38702099155 / 38702099196 --json headSha`
- The five allowed validators, before mutation, during mutation and after restore

## Limitations

- The model identity is a self-report.
- Script behavior is established from the source at the head plus the transcript output. The scripts were not re-run (as instructed). The transcript's per-script output was cut to two lines of 160 characters by the Builder's `tail | cut`, but the exit points match the source.
- I did not inspect the vp-s1 worktree's state after the run. The Builder's `git status` claim is supported by the 3-file commit.
- PR #591's overlap with `secret-register.yml` was not examined.

## Failure proof

The mutation in check 7 shows that the validators cannot catch a reversal of these sentences. The verdict rests on the text review above, not on green CI.
