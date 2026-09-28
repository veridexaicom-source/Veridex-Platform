gate: 13
check: G13-NOTE (evidence-commit retrievability, Tier 1 review finding A3)
captured_utc: 2026-09-28T00:20:00Z
repo_commit: 46ea6d0032e02f43dc8a2312ddfd93a8c98f2021
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: repository github.com/veridexaicom-source/Veridex-Platform
captured_by: agent
command: git rev-parse ca44b65:<path> vs 46ea6d0:<path> for each touched tree; git ls-remote --tags origin
exit_status: 0
proof_class: live
result: PASS
limitations: Proves tree equivalence for three specific paths only, listed below. It does not claim equivalence for the whole repository at those two commits, and — corrected below, per a second, genuinely independent review, 2026-09-27 — it does not claim anything about kubernetes/infrastructure/monitoring/vmalert-deployment.yaml or scripts/gate24-capacity-checks.py, which are not equivalent between the two commits and are not covered by this note.

# Evidence-commit retrievability

`docs/evidence/gates/gate-13/runtime/closure/g13-c1.txt` through `g13-c6.txt`
and `g13-c12.txt` all cite `repo_commit: ca44b65...`, the commit this branch
was at when `run-gate13.ps1` ran. This branch was then rebased onto Gate
24's re-close (`3f795f6`), replacing `ca44b6532b9cec96a6cfe75a37641c13ba32042f`
with `46ea6d0032e02f43dc8a2312ddfd93a8c98f2021`. No ref on `origin` contained
`ca44b65` after the rebase, which is what the skill's evidence standard
means by "a commit the tested state was built from" -- a commit nobody can
retrieve is not evidence.

Found by the Tier 1 review of this closure package, 2026-09-27 (reviewer
and author were the same model; disclosed under skill Sec.6 rather than
claimed as Tier 2).

Fixed by pushing an annotated tag, `gate13-evidence-ca44b65`, pointing at
`ca44b65` -- permanently retrievable from `origin` regardless of what any
branch does next. VERIFIED on origin: `git ls-remote --tags origin` lists
`refs/tags/gate13-evidence-ca44b65` resolving (via `^{}`) to
`ca44b6532b9cec96a6cfe75a37641c13ba32042f`.

## Tree equivalence: exactly three paths, VERIFIED

`git rev-parse <commit>:<path>` for each path C1-C6 and C12 actually
exercised:

    tools/gate13-minio-acceptance          945ce64f... at both commits
    scripts/gate13-closure-checks.py       9a7bedc0... at both commits
    kubernetes/platform/object-storage     422dab7d... at both commits

So the acceptance run's own checks (topology, write/read/delete, multipart,
hard-stop, restore, checksum, audit) ran against exactly the code this
closure record cites at `46ea6d0`, reached via the immutable tag instead of
a since-superseded branch commit.

## What this equivalence does NOT cover -- corrected

A first version of this note said "every check these evidence files
recorded ran against exactly the code this closure record cites at
46ea6d0", listing `g13-finding-false-quorum-page.md` among the covered
files. A second, genuinely independent (different-model) review, 2026-09-27,
caught that this is wrong for that one file: the finding is specifically
about `kubernetes/infrastructure/monitoring/vmalert-deployment.yaml`'s
`MinIOWriteQuorumLost` rule, and that file is **not** tree-identical between
`ca44b65` and `46ea6d0` -- `46ea6d0` carries the fix (PRs #290/#293) that
`ca44b65`'s lineage predates. `scripts/gate24-capacity-checks.py` also
differs for the same reason.

The finding doc's own value does not depend on tree equivalence: it is a
narrative record of what was observed live during the incident, correctly
citing the commit in effect when it was written. What this note's tag
preserves for that file is only its exact citation's retrievability, not a
claim that the surrounding code is unchanged -- it is expected, and known,
to have changed, which is the entire subject of Gate 24's reopen and
re-close (`docs/evidence/gates/gate-24/closure-2026-09-27-reclose.md`).
