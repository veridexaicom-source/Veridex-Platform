# Unit 15 — step 4 SOPS inventory, and %TEMP% key cleanup
Date: 2026-09-20. No key contents were read, displayed, hashed or copied at any point.

## Step 4 — inventory of existing SOPS-encrypted files

Purpose: decide whether the superseded cluster key must be retained to rewrap existing files
before it can be retired.

Searches over the tracked repository:

| Search | Result |
| --- | --- |
| `git grep -l '"sops":'` | no matches |
| `git grep -l '^sops:'` | no matches |
| `git grep -l 'mac: ENC\['` | no matches |
| `git ls-files \| grep '\.enc\.'` | no tracked `*.enc.*` files |
| `find . -name '*.enc.yaml'` (worktree) | none |

`git grep -l 'AGE-SECRET-KEY'` returns four files, all of which are detection patterns or a
deliberate test fixture, not key material:

- `.claude/commands/secret-management-audit.md` — the audit command's own grep pattern
- `ansible/roles/argocd-bootstrap/tasks/main.yml` — the `assert` that the supplied key looks like a key
- `scripts/lint-ksops-overlay.py` — a negative assertion, plus the `AGE-SECRET-KEY-1LEAK` self-test fixture
- `scripts/lint-secret-register.py` — the leaked-private-key detection regex

Repository validators, both run 2026-09-20:

- `scripts/lint-secret-register.py` — exit 0. 18 register entries; 8 env, 2 file, 3 kubernetes-secret
  consumed; 716 tracked text files scanned; every consumed secret has a registered destination.
- `scripts/lint-ksops-overlay.py` — exit 0, 17/17 checks pass.

**Result: ZERO encrypted files.** No rewrapping is required, so retiring the superseded cluster key
costs no decryption path. Retirement of the OneDrive copy is therefore unblocked on inventory
grounds; it remains an operator action.

## Step 7 — %TEMP% cleanup

Eight `veridex-*` directories were enumerated and reviewed before anything was deleted. They were
not homogeneous, so only those that passed review were removed.

**Deleted (5), each verified to exist and resolve beneath `%TEMP%` before deletion, and verified
absent afterwards:**

| Directory | Why it qualified |
| --- | --- |
| `veridex-argocd-ksops-0c7kjnnj` | throwaway `cluster.key`, `recovery.key`, `stranger.key` + test repo |
| `veridex-argocd-ksops-50pv5lyy` | same |
| `veridex-argocd-ksops-7tyz52m9` | same |
| `veridex-argocd-ksops-aavzktcc` | same |
| `veridex-sops-age-test-cache` | downloaded `age`, `age-keygen`, `sops` binaries only; no key material |

No `.key` file remains anywhere under `%TEMP%` (verified by recursive search after deletion).
No test process was running: no python or k3s process was present.

**Held (3) — review failed, so not deleted:**

`veridex-gate32-admission-check`, `-2`, `-3` are Gate 32 admission-check evidence, not throwaway
test keys, and contain no key material. Their runs are `20260919T225043Z`, `20260919T225137Z` and
`20260919T225225Z`; the committed evidence at
`docs/evidence/gates/gate-32/runtime/20260919T234612Z/` is a **later, different** run whose
`SHA256SUMS.txt` does not match theirs (one of the three has no `SHA256SUMS.txt` at all). They are
therefore the only copies of three earlier runs, and deleting them would destroy evidence rather
than throwaway artifacts. Retention or deletion is an owner decision.

## Consequence for section 11

`docs/security/sops-age.md` section 11 claimed of `scripts/test-argocd-ksops.py` that "Cluster and
keys are destroyed on exit". The four surviving scratch directories contradict the key half of that
claim. The sentence has been corrected in place. The equivalent claim for `scripts/test-sops-age.py`
("throwaway keys deleted on exit") is left as written: no leftover key material from that script was
found, only its tool cache, which holds no keys.
