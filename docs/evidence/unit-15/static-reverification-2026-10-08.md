# Unit 15 static re-verification, 2026-10-08

New artifact. It supersedes nothing and rewrites no earlier evidence; the earlier records in this folder keep their own dates and revisions.

| Field | Value |
| --- | --- |
| Plan | `docs/Engineering Documents/unit-15-sops-age-plan.md`, revision 1.0.0 (deliverable D2, Exit Gate EG2) |
| Proof class | `static` |
| Tested repository commit | Checks 1 to 3: `e5b21755315685ae59b9872d3a8eb1991fe6da53`. Check 4: `9d86f0cb295fd289764e3d7b3e5afeb8c433a742`, reproduced by Tier 2 reviewers at `c92030e43de7616d9e6720729c10069aa70794d9` and `be9ec836e734730403fc213a9929b8768f47ff28`. Branch `claude/awesome-bohr-lqfm2e`; file content identical to `main` for every path checked |
| Target identity | Not applicable: repository inspection only. This record proves nothing about the cluster. |
| UTC window | Checks 1 to 3: 2026-10-08T20:30Z to 20:50Z. Check 4: about 21:05Z |
| Captured by | Claude Code session acting as builder; no secrets read, none retained. Checks 1 to 3 were run in the 20:30Z window above at `e5b2175`. Check 4 was run by the builder at about 21:05Z at `9d86f0c` after the first Tier 2 review reported it; the same result was reproduced by the Tier 2 reviewers at `c92030e` and `be9ec83`. The check-1 script text was added to this file at about 21:14Z. |
| Result | `PARTIAL`: checks 1 to 3 pass; check 4 (`verify-sops-age.py` static mode) **fails** 11 of 12 |

## Commands and results

Check 1, exact script (run with `python3 -I -`, in the repository root):

```python
import subprocess, yaml
cl = "age1an645sns0sw985nafluqfeeq34a0yyswn94d2tdq675e7fmv65eq2ern0x"
rc = "age1u9zkv6lwmzkrad3lht0lfua9rdhld0sqzfkd5m7n5qnqdfnmgqgqsz0udv"
files = subprocess.check_output(["git", "ls-files", "*.enc.yaml"], text=True).split()
bad = []
for f in files:
    for d in (x for x in yaml.safe_load_all(open(f)) if x):
        s = d.get("sops", {})
        rec = {a["recipient"] for a in s.get("age", [])}
        if rec != {cl, rc} or "mac" not in s:
            bad.append((f, rec))
print(len(files), "files; bad:", bad)
```

1. Result: `34 files; bad: []`. Every file carries both recipients and a MAC.
2. `git grep -nIE "AGE-SECRET-KEY-1[A-Z0-9]{50,}"` returns **0 matches**. `git grep -nI "AGE-SECRET-KEY-1"` finds six files; every hit line was read and is a validation pattern, test mutation or prose mention, none is key material.
3. `python3 scripts/lint-ksops-overlay.py`: 17 of 17 pass. `python3 scripts/lint-secret-register.py`: passes (69 entries, 2009 tracked text files scanned).
4. `python3 scripts/verify-sops-age.py` (static mode): **11 of 12 pass.** Failing check: `no unexpected ksops-enabled Application`, because `gitops/applications/temporal-nats-workers.yaml` and `gitops/applications/temporal-workers.yaml` set `plugin.name: ksops` and are not in `KSOPS_APPLICATIONS` (`scripts/verify-sops-age.py:35`). `python3 -m pytest tests/test_verify_sops_age.py -q`: 12 passed, 1 failed (`KsopsAllowlist::test_repository_matches_the_allowlist_exactly`).
   Found by the Tier 2 review of this PR (finding 1). Both Applications are already on `origin/main`: `temporal-workers.yaml` was created already carrying `plugin.name: ksops` by `1be9092` (2026-10-02, "promote veridex-workers and deploy the T0 worker", PR #350; confirmed from the GitHub commit list for that path, because the local clone is shallow and stops at `806f59b`), and `temporal-nats-workers.yaml` was added by `fd60f95`; this PR touches neither. Checks 1 to 3 summarize the commands' printed results; they were not saved as raw output files.

## What this does not prove

- Not Reconciled, Running or Verified. No cluster was read.
- Not that either private key can decrypt anything. The recovery key has never decrypted a committed file independently (`docs/security/sops-age.md` section 4.5, decision D2).
- Invariant 4 (only reviewed Applications may select `ksops`) does **not** hold today: see check 4.
- `scripts/test-sops-age.py` (isolated Argo CD) was not rerun: this environment has no container runtime. Its last result is the 2026-09-20 record in `sops-age.md` section 11.
- Check 2 covers tracked files only. Untracked files, Git history and other workstations were not searched.
