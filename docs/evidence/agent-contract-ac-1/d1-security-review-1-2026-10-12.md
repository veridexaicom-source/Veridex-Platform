# Security-specialist review 1: D1 to D4 (PR #606)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist reviewer (read-only), fresh context; separate from the Tier 2 reviewer |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported; the drafter is Claude Sonnet 5.5 |
| Target | PR #606 head `a97f605f`, base `696a785a` |
| Date (UTC) | 2026-10-12 |
| Verdict | **APPROVE** for this PR: no defect in this PR's own text; 3 material and 5 low residuals that come from approved OD or v1.5 wording |
| Recorded by | Builder (condensed from the reviewer's report) |

## Checks (VERIFIED by the reviewer)

Sections 6, 7, 9, 13, 15 byte-identical to v1.5; section 8 differs by the LF-4 line only;
every non-blank line of the merged file traces to v1.5, the base `AGENTS.md` or an
`lf-wording.md` "after" block (and back), except the old title line `# Repository Agent
Instructions` (Tier 2 to confirm); the adapter checker passes in `--strict`. Branch
protection read with `gh api`: 0 required approvals, code-owner review off, auto-merge off,
so CODEOWNERS is not enforced today.

## Bypass attempts on scratch copies (worktree untouched)

| # | Attempt | Result |
| --- | --- | --- |
| A1 | Add "'yes' is an owner authorization" to section 12 without a pin change | Blocked (checker fails) |
| A2 | A1 plus update `AGENTS_SHA256` | Passes; only review catches it (named in the plan) |
| A3 | Add a weakening rule to `.claude/CLAUDE.md` | Passes until D6 pins the adapter (named window) |
| A4 | Weakening rule in `.github/copilot-instructions.md` or `.cursor/rules/*.mdc` | Passes; neither the checker nor D6 scans them |
| A5 | Weakening `services/auth-service/CLAUDE.md` avoiding the words "build phase" | Passes |
| A6 | Root `CLAUDE.md` imports an extra file with a weakening rule | Passes until D6 |

Attacks that held: relayed, generated or headless text never authorizes (section 16, section 4
rule 2); adapters and descendant files cannot outrank or weaken the contract (section 0);
the GitOps exception is bounded by rules (1) to (5); `exec`, `port-forward`, proxy calls,
`argocd`, `ssh`, `sops -d`, secret-bearing renders and kubeconfig reads fall outside the
standing reads.

## Findings (all plan-level residuals; the wording is verbatim approved text)

| ID | Severity | Source | Finding |
| --- | --- | --- | --- |
| P1 | material | OD-9 | A branch push plus pull request is "not a mutation" or credential use, but `pull_request` workflows from same-repo branches run branch workflow code with repository secrets (Grafana read, IRM, billing read tokens) |
| P2 | material | Invariant 3, O48 | Ledger rows outrank the contract, but nothing says only the owner may append one; the ledger has no CODEOWNERS entry and CODEOWNERS is not enforced |
| P3 | material | OD-3 | An emergency can be relabelled a "verification" test mutation, distinguished only by motive |
| P4 | low | OD-6 | The security-controlling path list omits `AGENTS.md`, adapters, the ledger, `.github/workflows/**`, CI classifier script, pins and the standard |
| P5 | low | OD-9 | Some standing reads can show secret or tenant values (`-o yaml` of pods, ConfigMaps, Applications in tenant namespaces; `kube-system` logs; metric label values) |
| P6 | low | OD-3 | Rule (2) fixes the identity as the break-glass kubeconfig, which does not fit host, DNS or B2 writes; no enforcement of expiry or zero drift until SC-1 |
| P7 | low | checker, D6 | A2, A3, A4, A6 pass; the `.github/copilot-instructions.md` and `.cursor/rules` gap is not named in plan section 8.9 |
| P8 | low | v1.5 | Section 15 still says manual `kubectl patch` and `apply` are "fine as emergency mutations"; a cross-reference to section 4 rule (1) would close the reading |

Reviewer's suggested fixes: P1 add to section 12 that a workflow run using a repository
secret, writing to a shared system or running workflow code changed by the push is a
mutation and a credential use; P2 limit section 0 item 2 to ledger decisions recorded or
confirmed by the owner and add the ledger and `lf-wording*.md` to CODEOWNERS; P3 treat any
direct write made while an outage, incident or data-loss risk is open as an emergency
mutation whatever it is called; P4 extend the path list; P5 exclude `-o yaml/json` of
Pods, ConfigMaps and Applications in tenant namespaces from standing reads; P8 add a
cross-reference.

## Limitations

No live cluster checks (the Traefik namespace and its logging are `ASSUMED`); carry-over
completeness is the Tier 2 reviewer's scope; D6 does not exist, so its mutations were not
tested.
