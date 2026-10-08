# Unit 15 static re-verification, 2026-10-08

New artifact. It supersedes nothing and rewrites no earlier evidence; the earlier records in this folder keep their own dates and revisions.

| Field | Value |
| --- | --- |
| Plan | `docs/Engineering Documents/unit-15-sops-age-plan.md`, revision 1.0.0 (deliverable D2, Exit Gate EG2) |
| Proof class | `static` |
| Tested repository commit | `e5b21755315685ae59b9872d3a8eb1991fe6da53` (branch `claude/awesome-bohr-lqfm2e`, file content identical to `main` for every path checked) |
| Target identity | Not applicable: repository inspection only. This record proves nothing about the cluster. |
| UTC window | 2026-10-08T20:30Z to 2026-10-08T20:50Z |
| Captured by | Claude Code session acting as builder; no secrets read, none retained |
| Result | `PASS` for the three static checks below |

## Commands and results

1. `git ls-files '*.enc.yaml'`, then for every document in each file: parse YAML, read `sops.age[].recipient`, and require `sops.mac`.
   Recipients required: exactly the two in `.sops.yaml` (`age1an645sns...ern0x` and `age1u9zkv6lw...0udv`).
   Result: **34 files, 0 deviations.** Every file carries both recipients and a MAC.
2. `git grep -nIE "AGE-SECRET-KEY-1[A-Z0-9]{50,}"` (a full private-key string).
   Result: **0 matches.** `git grep -nI "AGE-SECRET-KEY-1"` finds six files; every hit line was read: each is a validation pattern, test mutation or prose mention (for example `ansible/roles/argocd-bootstrap/tasks/main.yml:314`), none is key material.
3. `python3 scripts/lint-ksops-overlay.py`: **17 of 17 pass.** `python3 scripts/lint-secret-register.py`: passes (69 entries, 2009 tracked text files scanned).

## What this does not prove

- Not Reconciled, Running or Verified. No cluster was read.
- Not that either private key can decrypt anything. The recovery key has never decrypted a committed file independently (`docs/security/sops-age.md` section 4.5, decision D2).
- `scripts/test-sops-age.py` (isolated Argo CD) was not rerun: this environment has no container runtime. Its last result is the 2026-09-20 record in `sops-age.md` section 11.
- Check 2 covers tracked files only. Untracked files, Git history and other workstations were not searched.
