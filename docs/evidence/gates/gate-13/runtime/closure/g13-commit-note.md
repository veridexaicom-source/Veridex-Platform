gate: 13
check: G13-NOTE (evidence-commit retrievability, Tier 1 review finding A3)
captured_utc: 2026-09-28T00:00:00Z
repo_commit: 46ea6d0032e02f43dc8a2312ddfd93a8c98f2021
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: repository github.com/veridexaicom-source/Veridex-Platform
captured_by: agent
command: git rev-parse ca44b65:<path> vs 46ea6d0:<path> for each touched tree; git ls-remote --tags origin
exit_status: 0
proof_class: live
result: PASS
limitations: Proves tree equivalence for the three paths this run's evidence actually touched. Does not prove equivalence for the whole repository at those two commits (unrelated files did change: the rebase moved this branch past Gate 24's re-close).

# Evidence-commit retrievability

`docs/evidence/gates/gate-13/runtime/closure/g13-c1.txt` through `g13-c6.txt`,
`g13-c12.txt`, and `g13-finding-false-quorum-page.md` all cite
`repo_commit: ca44b65...`, the commit this branch was at when
`run-gate13.ps1` ran. This branch was then rebased onto Gate 24's re-close
(`3f795f6`), replacing `ca44b6532b9cec96a6cfe75a37641c13ba32042f` with
`46ea6d0032e02f43dc8a2312ddfd93a8c98f2021`. No ref on `origin` contained
`ca44b65` after the rebase, which is what the skill's evidence standard
means by "a commit the tested state was built from" -- a commit nobody can
retrieve is not evidence.

Found by the Tier 1 review of this closure package, 2026-09-27 (reviewer
and author were the same model; disclosed under skill Sec.6 rather than
claimed as Tier 2).

Fixed by pushing an annotated tag, `gate13-evidence-ca44b65`, pointing at
`ca44b65` -- permanently retrievable from `origin` regardless of what any
branch does next.

Tree equivalence, VERIFIED (`git rev-parse <commit>:<path>` for each path
these evidence files actually exercised):

    tools/gate13-minio-acceptance          same tree at both commits
    scripts/gate13-closure-checks.py       same blob at both commits
    kubernetes/platform/object-storage     same tree at both commits

So every check these evidence files recorded ran against exactly the code
this closure record cites at `46ea6d0`, reached via the immutable tag
instead of a since-superseded branch commit.
