# AOG-1 adoption source table

Stage 2 evidence for plan `AOG-1` (`plan.md` in this folder), section "Adoption gate", items 1 to 3.
Written by the Coder function of the Stage 2 build. It records what the Coder compared. It approves
nothing and authorizes nothing. A Reviewer must re-check it, not trust it.

- Base: `origin/main` at `0fe521c7` (2026-11-01). The approved text is `docs/agents-operating-guide-draft.md`
  version 0.4 at commit `4b306f9d19456135bc2103fe23f5260fed783627` (unchanged on the base).
- Old texts compared: `AGENTS.md` 2.1 and `docs/operating-guide.md` 1.3, both as on the base (restore path:
  `git show 0fe521c7:AGENTS.md` and `git show 0fe521c7:docs/operating-guide.md`).
- Labels: **Same** (same rule, same force), **Restated** (same rule, shorter or reworded), **Changed**
  (differs; the draft's Annex B item or the owner decision is named), **Removed** (not carried; the Annex B
  item is named), **Gap** (not carried and not listed in draft Annex B; see section 6, F-items).
  Annex B means the draft's Annex B; it is not in the installed guide. B.n is item n.
- Point numbers in sections 1 to 8 are those of guide v0.4, the text installed by PR 785. The install PR puts v0.6 at
  `AGENTS.md`; section 0 maps every v0.4 point number to its v0.6 number. Read the other sections through it.

## 0. Guide v0.4 to v0.6 point numbers (install PR)

Written by the Coder function of the install build. The install PR puts guide v0.6 (`guide-v0.6-draft.md`, with the
`[changed]` tags, the banner and the 10.16 placeholder removed) at `AGENTS.md`. Sections 1 to 8 below still map the
old texts to v0.4 point numbers. This section gives the v0.6 number of every v0.4 point whose number or place moved.
A v0.4 point not named here keeps its number, and its rule is the v0.6 point of that number except where the line
"Rule changed in v0.6" applies (the full list of reworded rules is `install-required-points.md`, section 2, and
`change-log.md`, B.35 to B.62). I did not rewrite sections 1 to 8: a mapping table plus a check that every cited number
exists was enough.

| v0.4 point | v0.6 point | Note |
|---|---|---|
| 2.3.3 | 2.9 | Duration of an authorization |
| 2.3.4 | 2.11, 6.22 | Plan approval is a record that authorizes no action; the loop confirmation half dropped with A.30 |
| 2.7 | 2.7.2 | New 2.7 is the general recording rule |
| 3.3.1 to 3.3.5 | `closed-plan-loop.md` A.3, A.4, A.6, A.8; 3.3 | Loop duties of the Orchestrator moved to the loop file |
| 3.3.6, 3.3.7 | 3.3.1, 3.3.2 | |
| 3.12 | 3.12, 3.12.1 | Tier A reviewers are started only by the Orchestrator or the owner |
| 6.1 | 6.5, 7.11 | Rule changed in v0.6: Section 6 was rewritten |
| 6.2, 6.3, 6.5 | 6.6, 6.7 and the Section 6 table | Tier C and Tier B reviews |
| 6.4 | 6.7, 6.7.1 | Security relevance |
| 6.6, 6.7 | 6.4, 6.8 | Tier A plan and build reviews |
| 6.8 | removed; 6.9 | The automatic third pass is gone (B.36) |
| 6.9 | 6.9 | |
| 6.15 | 6.11.5 | |
| 6.16 | 6.15 | |
| 6.17 | 6.16 | |
| 6.18 | 6.17 | |
| 6.19 | 6.18 | |
| 6.20 | 6.19 | New 6.20 is the plan version label |
| 7.2 to 7.4, 7.6 | removed; 7.5 | Test roles are no longer separate (B.38, R-02, S-07) |
| 7.5 | 7.5 | Rule changed in v0.6: the Coder may write protected tests |
| 7.7 to 7.9 | 7.3, 7.6 | |
| 7.10 | 7.8 | Validation order |
| 7.11 | 7.3, 7.7.2 | Rule changed in v0.6: adversarial tests are required for Tier A only |
| 7.12 | 7.13 | Released migrations are immutable |
| 7.13 | 7.14 | Pin versions |
| 9.4.1 to 9.4.13 | `app-lane-procedures.md` section 1 | Text carried verbatim (checked below) |
| 9.11.2 to 9.11.4 | `app-lane-procedures.md` section 2 | Verbatim |
| 9.12.4.1 to 9.12.4.5 | `app-lane-tests.md` | One table row per lane folder |
| 9.16.4 to 9.16.6 | `app-lane-procedures.md` section 3 | Verbatim |
| 9.17.1 to 9.17.7 | `app-lane-procedures.md` section 4 | Verbatim |
| 10.12.6, 10.12.7 | 10.12 | Folded in |
| 12.14.1 to 12.14.5 | 12.14 | One sentence |
| 15.1 to 15.6, 15.9, 15.10 | 15.1 and `docs/platform-facts.md` | Platform facts moved to a Tier B file |
| 15.7 | 15.3 | |
| 15.8 | 15.4 | |
| 15.11 | 15.5 | |
| A.2, A.3, A.6 to A.18, A.31 to A.35 | A.1 and `closed-plan-loop.md` A.2 to A.9 | Loop rules shortened and moved (B.40, B.61) |
| A.4, A.5 | A.1, 2.8 | |
| A.19 to A.29 | `closed-plan-loop.md` A.10 | The bypass tests, exercises and checker script (A.20 to A.29) are no longer required; the checker is optional |
| A.30 | removed | No standing grant of the loop: each use needs a scoped authorization (A.1, 2.8) |

The rules new in v0.6 have no v0.4 number: 2.7.1, 2.8 to 2.8.4, 2.10, 3.12.1, 3.15.1, 3.15.2, 3.16, 4.12 to 4.12.3,
5.3.1, 5.6.1, 6.1.1, 6.7.1, 6.11.1 to 6.11.5, 6.20, 7.7.1 to 7.7.4, 7.14, 8.11, 9.15.1, 13.9, 16.12, 18.10, 19.17.

Reproducible checks (Python, repository root). Check 1: every `AGENTS.md` point cited in the "v0.6 point" column
above exists. Check 2: the lane review duties and the other moved lines of the v0.4 text appear verbatim in
`docs/governance/app-lane-procedures.md`. The Coder ran both on the install head; both passed.

    import re
    guide = open("AGENTS.md", encoding="utf-8").read()
    ids = set(re.findall(r"^ *- \*\*([0-9A][0-9A-Za-z.]*)\*\*", guide, re.M))
    me = open("docs/evidence/agents-operating-guide/adoption-source-table.md", encoding="utf-8").read()
    section0 = me[me.index("## 0. "):me.index("\n## 1. ")]
    cited = set()
    for row in re.findall(r"^\| [^|]+ \| ([^|]+) \|", section0, re.M):
        loop_file = "closed-plan-loop.md" in row  # its A.n numbers belong to that file, not to the guide
        row = re.sub(r"`[^`]*`( (?:section [0-9]|A[.][0-9]+ to A[.][0-9]+)| A[.][0-9, A.]+)?", "", row)
        for part in re.split(r",|;| and ", row):
            part = part.strip()
            if re.fullmatch(r"[0-9A][0-9A-Za-z.]*", part) and not (loop_file and part.startswith("A.") and part != "A.1"):
                cited.add(part)
    missing = sorted(c for c in cited if c not in ids)
    assert not missing, missing

## 1. What the install changed in the draft text

`AGENTS.md` equals the draft at `4b306f9d` from the line `## Contents` to the end, except that the draft's
**[changed]** tags (51 of them) and the whole of Annex B and its contents line are removed, as Annex B itself
says ("It is removed at adoption"). The header (title, status, "In force", sources) is rewritten for the
adopted guide. 414 of the 416 point lines are byte-identical; points 2.7 and 10.11 were changed after review
pass 1 (section 8). Reproduce (Python, from the repository root):

    d = open("docs/agents-operating-guide-draft.md", encoding="utf-8").read()
    body = d[:d.index("## Annex B.")].rstrip("\n").removesuffix("---").rstrip("\n").replace(" **[changed]**", "")
    body = body[body.index("## Contents"):]
    body = "\n".join(l for l in body.split("\n") if not l.startswith("- [Annex B."))
    a = open("AGENTS.md", encoding="utf-8").read()
    for old, new in CHANGES_AFTER_PASS_1:  # the two pairs listed in section 8
        body = body.replace(old, new)
    assert body.rstrip("\n") == a[a.index("## Contents"):].rstrip("\n")

The draft file itself is kept unchanged as the approved record. The Coder ran this check on the Stage 2 head.
The `[changed]` tag cannot be kept in the installed guide: the contract check refuses a `[` that does not start
a plain link. Changes to approved text are therefore listed in section 8, not marked in `AGENTS.md`.

## 2. AGENTS.md 2.1 mapped to the guide

| Old rule (AGENTS.md 2.1) | Guide point | Label |
|---|---|---|
| Header: version 2.1 draft, supersession history, scope | Header, 1.1, 1.1.1 | Removed (B.1, version histories) |
| Plans and Phases: every plan follows the plan standard and its scaffold; building follows the standard | 5.1 to 5.8, 1.2 (standard applies where the guide is silent) | Changed (B.1, B.8) |
| Plans and Phases: store new plans in `docs/plans/` | 5.2 (multi-PR unit plan at `docs/evidence/<unit>/plan.md`, never `docs/plans/`) | Changed |
| Plans and Phases: six cumulative maturity states; Reconciled, Running, Verified never inferred from files | 12.3, 12.4, 12.7 | Same |
| Plans and Phases: do not reformat immutable historical evidence to adopt a template | none | Gap (F-07) |
| Plans and Phases: lean guide paragraph (exception, Tier A and process-document rules, expiry 2027-01-31) | 4.6, 9.1.1, 1.1.1 | Changed (B.33: no expiry) |
| Agent Roles: roles are repository roles, not vendors; planner runs on Claude Opus 5.5 | 3.2; 5.9 (any approved model) | Changed (B.1, Opus-only planner rule) |
| Agent Roles: table of seven roles | 3.1 to 3.8, 2.1 (owner) | Restated (B.2) |
| Agent Roles: orchestrator sets tier, starts sessions, runs the loop; builds, reviews and approves nothing; grants and relays no authorization | 3.3, 3.3.2, 3.3.6, 3.12 | Same |
| Agent Roles: documenter writes PR description, evidence, register row, ledger file; edits no code | 3.6 | Same |
| Agent Roles: planner inspects the repo and follows the standard | 3.4, 5.1 to 5.3 | Restated |
| Agent Roles: builder builds exactly one phase or unit under `docs/build-workflow.md` | 3.5 | Removed (B.25: Universal Build Phase rule dropped; the workflow file is kept below the guide) |
| Agent Roles: reviewer attacks the plan (Tier A and B) and reports each attack | 3.7, 6.6, 6.18 | Same |
| Agent Roles: security reviewer attempts bypasses of the paths in Section 14, reads the repo itself | 3.8, 6.6, 6.7, 4.3 | Same |
| Agent Roles: roles identify themselves; planner records its model | 6.18 (role and session ID in verdict) | Removed (B.1, planner model) |
| Agent Roles: no session approves its own change; merge is not an approval; reviewer and security reviewer fresh and separate from the builder | 3.13, 3.9, 3.10, 8.3 | Same |
| Agent Roles: only the owner authorizes; no role grants, carries or relays an authorization | 2.1, 2.2, 3.3.2 | Changed (owner decisions D-05, D-08: a yes-reply to one A-item counts, 2.3.2) |
| Agent Roles: adapters reference the policy; a new role needs a binding ledger decision | 1.2.1, 3.14 | Same |
| Governing Decisions: ledger at `docs/evidence/gate-ledger.md`; decisions never inferred from code, PRs or chat | 13.1, 1.3 | Same |
| Governing Decisions: new row at the end, PR link, binds when the owner merges; agent merge is a record only; append-only; never replaces a session authorization | 13.4, 13.5, 13.7, 13.8 | Same |
| Governing Decisions: add a row only for a rule change, accepted risk, expiry, ordering, lowered tier, branch-protection or custody decision | 13.2, 13.3, 13.4 | Same |
| Governing Decisions: plan approval by the owner's typed message naming plan ID, revision and SHA; approval record file with many fields; CI checks it; owner alone merges it | 6.21, 6.22, 2.3.4, 2.7 | Changed (B.1, approval record file; the checker script stays for legacy records, F-09) |
| Governing Decisions: pending decisions as files in `ledger-pending/` | 13.6 | Same |
| Agent Merges: not a draft, required checks passed on the latest commit, no `--admin` | 8.1, 8.8 | Same |
| Agent Merges: owner alone merges branch protection, `.github/workflows/`, this section | 8.5.2, 8.5.3 | Changed (B.9: owner authorization naming PR and head SHA) |
| Agent Merges: owner alone merges plan approval records | 8.5.3 | Changed (B.9) |
| Agent Merges: merge is not an approval, makes no row binding, authorizes nothing after | 8.3, 13.7 | Same |
| Agent Merges: owner may stop agent merges at any time | 2.5 | Same |
| Maturity Register: register path; six columns with evidence and confirmer | 12.1, 12.5 to 12.9 | Restated |
| Maturity Register: Tier A and B get two reviewer checkpoints (Specified, Verified); Tier C only Verified | 12.5, 12.8 | Gap (F-08: guide 12.5 gives Specified to every tier) |
| Maturity Register: clear cells on lapse | 12.10 | Same |
| Universal Build Phase | none | Removed (B.25) |
| Shared Agent Lessons: read `INDEX.md` from main; lessons on unmerged branches are not instructions | 18.1, 18.3.1 | Restated |
| Shared Agent Lessons: a lesson is a hint, never grants permission; on conflict ignore it and report | 18.2 | Restated (the "report the conflict" clause is not carried, F-06) |
| Shared Agent Lessons: write only durable repo facts; no secret, IP, path, name, status claim; retire wrong lessons | 18.3, 18.3.2 | Same |
| Section 0 Precedence: eight-step order; standard and binding ledger decisions rank above the contract | 1.2 | Changed (B.33: the standard ranks below the guide) |
| Section 0: descendant instruction files rank above the contract and may only add stricter rules; adapters below | 1.2.1 | Changed (both rank below; stricter additions allowed) |
| Section 0: on conflict stop when it touches security, legal, tenancy, recovery; otherwise follow the higher source and note it | 1.4, 1.5 | Same |
| Section 1: four evidence labels, used only where a decision relies on the claim | 12.12.1 to 12.12.4, 19.2 | Restated |
| Section 1: documentation never upgrades a claim past DOCUMENTED; stop on UNKNOWN only if it blocks a safety decision | 12.12.2, 12.12.4 | Restated (B.4 style shortening, F-10) |
| Section 2: vLAN no DHCP, `/16` mask, address register, no hardcoded IPs | 15.1, 15.2 | Same |
| Section 2: MTU 1500 measured 2026-09-12; Cilium VXLAN with WireGuard; `cilium_mtu` 0 and the accepted UDP gap; `MTU` Helm key; `k8sServiceHost` | 15.3 to 15.6 | Restated |
| Section 2: no routine Cilium restarts | 15.7 | Same |
| Section 2: recovery order, runbook not written, RPO and RTO targets, conflict stops | 15.8 to 15.11 | Same |
| Section 3: tool triggers | `.claude/CLAUDE.md` | Same (adapter only) |
| Section 4: IIR; Git is the source of truth; changes through Argo CD except the two mutation classes | 14.6, 14.7, 10.5, 10.7, 10.10 | Same |
| Section 4: emergency and test mutation definitions | 10.7, 10.10 | Same |
| Section 4 rule (1): emergency mutation owner-only, record in 24 hours, revert by expiry, review in 3 working days, second approver | 10.8, 10.9, 10.9.1, 10.12.1 to 10.12.5 | Same |
| Section 4 rule (2): test mutation needs the owner's message naming commands, namespaces, kinds, identity, expiry of at most 24 hours; relayed text never counts; agent stays in scope and records it | 10.11, 10.12, 10.12.3, 10.12.6, 10.12.7, 2.2, 2.3 | Changed (B.6, 10.11 follows Section 2). The old clause naming the host or resource kind for host-scoped or cluster-scoped writes is restored in 10.11 after review pass 1 (F-05) |
| Section 4 rule (3): unsure class is an emergency mutation; open-risk definition and Closeout rule; direct write to an affected system is an emergency mutation | 10.13, 10.16, 10.16.1, 10.16.2, 10.17 | Restated. The clauses about `open-remediation-register.md` and the D7 review are not carried (F-16) |
| Section 4 rule (4): an agent-performed emergency mutation is unauthorized drift | 10.8, 10.12.7 | Restated (the label is not carried, F-16) |
| Section 4 rule (5): agent use of the break-glass kubeconfig follows rule (2); the owner records their own use in 24 hours | 10.14, 10.18 | Same |
| Section 4: released migrations immutable | 7.12, 18.8 | Same |
| Section 5: change the most upstream layer; Ansible, ArgoCD, manifests, app code | 14.1 to 14.5 | Restated (MTU example not carried) |
| Section 6: approved stack, Traefik only host-port publisher, SOPS and age, native backups to B2, changes need a decision | 16.1 to 16.6 | Restated (B.4 wording) |
| Section 7: CNPG transactional only, Temporal's own cluster, NATS idempotent consumers, MinIO and Redis limits | 16.7 to 16.11 | Restated |
| Section 8: least privilege, no cluster-admin outside two cases, RLS with production-equivalent tests, adversarial tests, never weaken a control | 17.1, 17.2, 17.3, 10.15, 7.7, 7.8, 7.9 | Same |
| Section 9: backups, restore and an exercised recovery test; one restore mechanism per data set; PITR needs base backup plus WAL; never restore the same PVC both ways | 17.4, 17.5, 17.6, 16.5 | Same |
| Section 9: no routine Cilium restarts | 15.7 | Same |
| Section 10: status ladder; merged to recovery verified, no skipping | 12.11 | Same |
| Section 11: read first, identify the layer, label known and unknown | 14.8, 14.1 | Same |
| Section 11: small nearby fixes only if listed; bigger extras need the owner; never in trigger or security paths | 14.9, 14.10 | Changed (B.14: v2.1 draft wording) |
| Section 11: validation order; adversarial for A and B; recovery for stateful and triggers; pin versions | 7.10, 7.11, 7.13 | Same |
| Section 11: update code, tests and docs together; no dead code; test the real invariant | 7.7 (adversarial cases) | Gap (F-10, wording rules not carried) |
| Section 11: completion needs passing tests, stated rollback, disclosed risks | 12.13, 12.14 | Same |
| Section 12: triggers | 10.1 | Same |
| Section 12: required before proceeding (five items plus owner authorization); applies to authoring, merging, deploying, mutations, credentialed and tenant reads | 10.2, 10.3 | Same |
| Section 12: app lane paragraph (no authorization to author or merge a lane PR) | 10.4, Section 9 | Same |
| Section 12: mutation definition; branch push and PR are not mutations; workflow and `.github/` exception | 10.5, 10.6 | Same |
| Section 12: credentialed reads and tenant-data reads need authorization | 11.4, 11.4.1 to 11.4.3 | Same |
| Section 12: tenant-data scope (named namespaces and any namespace not on the allowlist) | 11.3 | Restated. The guide says "every `veridex-*` namespace except `veridex-policy-test`, and `monitoring`"; the old named list and "until the owner lists them" are not carried (F-04) |
| Section 12: platform allowlist; `monitoring` deliberately excluded | 11.2, 11.3 | Restated |
| Section 12: standing reads (six items), vm-readonly GET, Loki conditions | 11.1.1 to 11.1.6, 11.7 | Restated |
| Section 12: stop on discovery | 11.6 | Same |
| Section 12: a follow-up item settles what the read-only identity can read | none | Removed (closed by O77) |
| Section 12: read-only inspection needs no authorization only when it is a standing read | 11.1, 11.7 | Same |
| Section 13: namespace owner, purpose, one ArgoCD path; prefer namespace-scoped | 17.7, 17.8 | Same |
| Section 14: Tier A proposals state summary, risks, rollback, next step | 19.9, 12.14 | Restated |
| Section 14: lead with the outcome; label uncertainty; ask only when blocked; code blocks only for code | 19.1, 19.2, 14.11 | Restated (B.28; the code-block rule is not carried, F-10) |
| Section 14: plain explanations; end every reply with the next step | 19.1 | Changed (B.28) |
| Section 14: harden a coding recommendation first (hardening loop, round limits, independent security pass) | none | Removed (B.1) |
| Section 14: security-controlling paths list | 4.3 | Same |
| Section 15: nine prohibitions | 17.3, 18.4 to 18.9, 15.7, 17.6 | Same |
| Section 16: IIR, user versus owner, owner-authorization form, RPO and RTO, term definitions | 14.7, 2.1 to 2.4, 15.9 | Changed (2.3, 2.4) for authorization form; term definitions removed (B.1 style) |
| Governing Principle | none | Removed (B.1) |

## 3. Lean operating guide 1.3 mapped to the guide

| Old rule (lean guide 1.3) | Guide point | Label |
|---|---|---|
| 1 Tiers A, B, C; reviewer raises, never lowers; splitting cannot lower | 4.1 to 4.8 | Same |
| 1 Process document stays Tier A when it touches listed contract sections, standard Sections 7, 10, 12, `scripts/`, `.github/`, manifest, a pin, a live control | 4.6 | Changed (names guide Sections 1, 2, 8, 10, 11, the checklist, the build workflow and the ledger) |
| 1 Document tier table | 4.5, 4.9, 4.10, 4.11 | Same |
| 1 Comment-only edits may be Tier B with a security review | none | Gap (F-07) |
| 1 Wrongly tiered work is redone | none | Gap (F-07) |
| 1 App code touching auth, tenancy, RLS or migrations stays Tier A, lighter lane | 9.1 | Same |
| 1A Five functions and their limits | 3.1 to 3.8 | Same |
| 1A Sessions: one session for planner, coder, documenter in Tier B and C; coder may start reviewers; Ready, Collect, Return, pass-cap check, Close by a non-author session | 3.11, 3.12, 6.20 (checklist Section 7) | Restated |
| 1A Start note, Close report and IDs are self-attestation | 6.18, 9.18, checklist Section 7 | Restated |
| 1A Merging: orchestrator merges Tier B, C and lane PRs; never Tier A outside the lane or a deploy PR | 8.2, 8.4, 8.5 | Changed (B.9, row O144 and O145 superseded) |
| 1A Stalled reviewer: two hours, owner may mark it failed, one replacement | 3.15 | Changed (B.7: 45 minutes; the stalled session is stopped; a late verdict stays on record) |
| 1A Terms and adding roles | 3.5, 3.14 | Same |
| 2.1 Short plan in the PR description; multi-PR unit plan at `docs/evidence/<unit>/plan.md` | 5.1 to 5.3, 5.8 | Same |
| 2.2 Ask the owner only what the contract reserves; record the answer by quoting the owner's message | 14.10, 2.7 | Changed (2.7 records the agent message and the reply) |
| 2.3 Tier B and C review: checks first, one independent review, security review when relevant, builder fixes once, Specified at plan confirmation | 6.1 to 6.5, 6.18, 12.5 | Same |
| 2.4 Merge conditions; owner alone merges `.github/`, `scripts/lint-*`, `scripts/check-*`, manifest, CODEOWNERS, branch protection and guide changes | 8.1, 8.4, 8.5.2, 8.5.3 | Changed (B.9) |
| 2.5 One evidence file and register row per unit | 12.1, 12.2, 12.7 | Same |
| 2A.1 Tier A short plan content, at most two pages | 5.4 to 5.7 | Same |
| 2A.2 Plan review: two fresh sessions, same commit, at most two passes per role | 6.6 | Same |
| 2A.3 Owner approval: typed message naming the plan and 40-character SHA | 6.21, 6.22 | Changed (B.19, 2.3.2) |
| 2A.4 Protected gates: three independent roles; builder never writes them | 7.1 to 7.6, 6.10 | Same (7.6 has the lane exception) |
| 2A.5 Build review: first, final and a further pass on a material finding or a fix to a gate or control; more needs the owner's typed reason; merge at a reviewed head | 6.7 to 6.9, 6.19 | Changed (6.8: B.20; 6.9: authorization form) |
| 2A.6 Findings: severities, only material findings block, UNCONFIRMED rule, security findings at least medium, open finding goes to the owner, acceptance row in the same PR | 6.11 to 6.17 | Restated ("in the same pull request" not carried, F-07) |
| 2A.7 Evidence and verdict contents | 6.18, 12.1, 12.2 | Same |
| 2A.8 Kept for Tier A (security pass, fresh final pass, gate independence, adversarial and recovery tests, authorizations, reads, labels, ladder, six states, GitOps, checks, owner-only merges) | 7.7 to 7.11, 8.5.1, 10, 11, 12 | Changed for the owner-only merge only (B.9) |
| 2B.1 Covered paths and excluded paths | 9.2, 9.3, and the script | See section 4 |
| 2B.2 Not in the lane (thirteen groups) | 9.4.1 to 9.4.13 | See section 4 |
| 2B.3 PR description and the marker line; migrations up, down, up; no plan file | 9.6, 9.7, 9.8 | Same |
| 2B.4 Build and protected tests: Reviewer is specification owner, O141 implementer, trailer, Security Reviewer approves | 9.9, 9.10, 7.5, 7.6 | Changed (B.11: only when a gate is touched). The `Gate-Test-Implementer` commit trailer is not carried (F-03) |
| 2B.5 Review: fresh non-fork starters, brief contents, two passes, security reviewer reads protected tests, operator-tool packages, harness code, CI code; a started session without a verdict uses up the pass | 9.11, 9.11.1 to 9.11.5, 3.15 | Changed (B.11 third pass). "A started session that posts no verdict uses up that role's pass and blocks an agent merge" is covered only by 3.15 (F-03) |
| 2B.6 Verdicts; a material finding closes only by a fix and a later pass; acceptance in its own row PR, owner merges, owner merges the lane PR | 6.16, 6.18, 9.13 | Changed (B.11: an agent may merge after the owner merged the acceptance row) |
| 2B.7 Lane merge: main-copy path check, governance lane check, checks green, per-folder test job, verdicts name the head, no material finding, `--match-head-commit` | 9.12.1 to 9.12.6, 8.8 | Changed (B.12: required checks only) |
| 2B.8 Deploy: only digests change; fresh Security Reviewer; revision label base; owner merges the deploy PR | 8.5.4, 9.15, 9.16.1 to 9.16.6 | Changed (B.12: Security Reviewer only for migrations or auth, tenancy, TLS, token, secrets paths; agent may merge with authorization) |
| 2B.9 Deploy note and register row after deploy | 9.17, 9.17.1 to 9.17.8 | Changed (the deploy-note PR is Tier B, B.20) |
| 2B.10 No ledger row for building, merging or deploying | 13.3, 9.17 | Same |
| 2B Accepted residual (one GitHub account); the stricter reading controls | 9.18 | Same. "Where this section and row O142 differ, the stricter reading controls" is not carried (F-03) |
| 3 What does not change (contract sections, Tier A controls, GitOps, six states); plans approved earlier keep their approval | 1.1, 1.2, 10, 11, 12.3 | Restated. The transition rule for plans in flight is not carried (F-07) |
| 4 Ledger rows only for decisions | 13.2, 13.3 | Same |
| 5 No rule-change freeze; guide pinned by SHA-256; process friction as a `process` issue | 8.5.3 and the manifest | Restated. The `process` issue label is not carried (F-07) |
| 6 Withdrawn and paused work | none | Removed (B.1, withdrawn-work section) |

## 4. Row O141 and `scripts/check-app-lane-paths.py` against Section 9

The Coder compared the script as on the base (456 lines) with lean 2B.1, 2B.2, 2B.7 and draft 9.2 to 9.4,
9.6 and 9.12. Stage 2 changes the script's docstring and two comments only (Section 9 citations). It keeps
the marker string and every pattern. All 214 tests of `tests/test_check_app_lane_paths.py` pass on the Stage 2
head (run by the Coder, 65 s).

### 4.1 Row O141 against 9.10, 7.4 to 7.6

| O141 condition | Guide | Result |
|---|---|---|
| A fresh agent, never a fork | 9.10 says "an implementer meeting row O141"; 3.9 binds the Reviewer only | Kept by reference. O141 stays binding (the adoption row does not list it) |
| Works only from a written brief and the repository | 9.10 by reference | Kept by reference |
| Agent ID, model and gate-test commits recorded in build evidence | 9.6 requires the protected-gate record | Kept by reference |
| Changes only test files; the builder never edits its tests | 7.5 | Same for the builder; "only test files" kept by reference |
| Reviewer and Security Reviewer are other fresh sessions | 7.6, 3.9, 3.10 | Same (7.6 has the lane exception: the Reviewer is the specification owner) |
| Scope: every Tier A build from 2026-10-26 | 7.2 to 7.4, 9.10 | Same |
| Text says "under 2A.4" | 2A.4 is retired; read 7.2 to 7.4 | F-03 |

### 4.2 The script against 9.2 to 9.4, 9.6, 9.12.1

| Script element | Guide | Result |
|---|---|---|
| `MARKER = "App lane (operating guide 2B)"` | 9.6 ("the exact marker line that the script requires") | The text names the retired lean guide. Kept unchanged so PR bodies and the governance job keep working (F-01) |
| `ALLOWED_PREFIXES` `apps/`, `services/`, `schemas/ingestion/` | 9.2 | Same. `tests/` is outside every prefix, as 9.3 says |
| `EXCLUDED` build and dependency inputs (Dockerfile, Containerfile, `.dockerignore`, Makefile, `go.mod`, `go.sum`, `go.work*`, `vendor/`, `package.json`, lock files, requirements, Pipfile, `.npmrc`, `.yarnrc`, nginx, `*.conf`) | 9.3 "Dockerfiles, Makefiles, dependency and lock files" and "every file pattern the script refuses" | Same. Each lean 2B.1 entry has a pattern (checked one by one) |
| `EXCLUDED` build, test and lint configuration (`*.config.*`, `*.workspace.*`, eslint, prettier, rc files, `.pnpmfile*`, version files, `.golangci*`, `tsconfig*.json`, `.gitattributes`, `.gitmodules`, `.env*`, Python test configuration) | 9.3 "CI, build, test and lint config" | Same |
| `EXCLUDED` native code and objects (24 extensions) | 9.3 "native code and objects", 9.4.9 | Same |
| `EXCLUDED` agent instruction files and harness directories (any depth) | 9.3 | Same |
| `EXCLUDED` operator-run tools and packages (`services/*/scripts`, `cmd/hashpw`, `cmd/generate-users`, `cmd/migrate`, `cmd/auditworm`, `internal/wormjob`, `internal/livecheck`, `internal/testutil`), NATS declarations, `schemas/ingestion/auth-claims/` | 9.3 "operator-run tools"; 9.4.13; the two declaration folders and `auth-claims` only through "every pattern the script refuses" | Same |
| `FORBIDDEN_CONTENT` (`GITHUB_ENV`, `GITHUB_PATH`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, `//go:debug`, `//go:linkname`) and `CGO_IMPORT` | 9.4.8, 9.4.9 | Same |
| `object_problems` (symlink, gitlink, binary other than image or font) | 9.3 "symlinks, submodules", 9.4.9 | Same |
| `sql_problems`: existing migration may not change; forbidden statements must already exist at the base | 9.3 "edits to existing migrations", 9.4.2, 9.4.11, B.3 | Same. The keyword list is in the script only (B.3) |
| Quoted (non-ASCII) paths fail | 9.3 by reference | Same |
| `--require-lane` run from the `origin/main` copy | 9.12.1 | Same command |

The guide's 9.12.4 job names exist in the repository workflows (found by `grep`): `auth-service.yml` job
"Test (unit + integration, -race)"; `nats-jetstream.yml` "Test (fmt, vet, unit + embedded-NATS integration)";
`temporal-worker.yml` "Test worker (unit, replay, dev-server integration)"; `ci.yml` job "Fast validations"
with steps "Verify public site" and "Unit-test the plan linters and ingestion contracts".

The script's 9.4 duties that no script checks (widened access, grants in prose, routes outside the auth
middleware, weaker token handling and the rest) are review duties in both the lean guide and the draft.

## 5. Binding ledger rows that name `AGENTS.md`, the lean guide or the review checklist

Found by searching every decision row of `docs/evidence/gate-ledger.md` (144 rows, last `O148`) for
`AGENTS.md`, "operating guide", "operating-guide", "lean guide" and "review-checklist": 56 rows. A second
search of the other 88 rows for owner-merge, agent-merge, orchestrator, documenter, app lane and stall wording
found none that is not already in the list (the word "stall" matched "install" only). Scope of this check: only
those two searches. The Coder did not read all 144 rows in full, and a row that restricts agents without using
any of those words would be missed.

The adoption row (pending file, decision item 1) names O89, O121, items (2) to (4) of O86, item (2) of O132 and
O133, O142, O144, O145 and O146, and adds "every other earlier row or row item that names AGENTS.md, the
lean guide or docs/governance/review-checklist.md ... where it differs from the guide". "Supersede" below means
that clause or the named item. No row below outranks the guide and contradicts it once the adoption row
binds; F-02 lists the rows the Coder would name explicitly.

| Row | What it decides about the old texts | Differs from the guide? | Adoption row |
|---|---|---|---|
| O48 | Ledger location; decisions never inferred; carried as Governing Decisions | No (13.1, 1.3) | Keeps |
| O49, O50 | Contract consolidation; the pinned wording files and rows | No. The contract check keeps pinning them | Keeps |
| O55, O60, O61, O63, O65, O66, O67, O69, O70, O71, O72, O73, O74, O76, O77, O80 | AGENT-CONTRACT-PLAN approvals, closures and residual risks; they cite `AGENTS.md` sections only as references | No | Keeps (history). Old section numbers read through the redirect table |
| O75 | Deleted the SC-1 target-state sentence from Section 4 | No | Keeps |
| O78 | Added the five-role table and the Section 14 security pass; item (2) already superseded by O86 | Yes: roles are now five functions (3.1) | Supersedes where it differs |
| O82, O83, O85, O90, O107, O127, O131 | Standard activation exceptions and duties to update `AGENTS.md`, adapters and pins | No (they bind activation of standards, not the guide) | Keeps |
| O84 | Split of a validator-alignment plan | No | Keeps |
| O86 | Agent merge of ledger rows (items 2 to 4) | Yes (8.4, 13.7) | Names items (2) to (4) |
| O87 | Shared Agent Lessons section | Yes (18 is shorter; F-06) | Supersedes where it differs |
| O88 | Agent merges while the app is built | Yes (8) | Supersedes where it differs; O89 already corrected it |
| O89 | Agent-merge conditions, owner-merged paths, accepted residuals | Yes (8.4, 8.5) | Names O89; keeps its conditions as 8.6 to 8.10 |
| O91 | Ledger rows only for decisions | No (13.2, 13.3) | Keeps |
| O93, O94 | AL-1 review finding and its accepted risk (lesson PRs and agent merge) | No | Keeps. Closure condition "owner-merged list of AGENTS.md" reads as 8.5 |
| O102, O103, O108 | Plan and workflow review-cap exceptions under the old Section 14 | No | Keeps (history) |
| O117 | Owner-merge hold for `docs/verification/units.yaml`, two requirements files and `classify-ci-changes.sh` to 2027-01-31 | No: it is stricter than 8.4 and ranks above the guide (1.2) | Keeps. It stays binding |
| O121 | Where AGENTS.md 2.1 is looser than O89, O89 controls | Yes | Names O121 |
| O126 | Standard 7.0.0 activation; changes Governing Decisions and Agent Merges; adds the approval record template and checker | Yes (5.8, 6.21) | Supersedes where it differs |
| O132 | Lean guide as an exception to the contract; items (1) to (8) | Yes (the guide is now permanent) | Names item (2) only. Items (1), (3), (6) and (7) are caught only by the general clause (F-02) |
| O133 | Ratifies O132, adds Tier A; items (0) to (5) | Yes | Names item (2) only. Items (0), (1), (4) and (5) are caught only by the general clause (F-02) |
| O134, O135, O136, O138 | Ingestion and AUTH-D98 plan acceptances under lean 2A; O136 expires 2027-01-31 "the end of the lean operating guide" | No. O136 keeps its own date | Keeps |
| O141 | Subagent as independent gate-test implementer under lean 2A.4 | No (9.10 uses it) | Keeps (F-03) |
| O142 | App lane; amends O132, O133, O89 and O121 for lane PRs | Yes (Section 9 replaces it) | Names O142 |
| O143 | Standard 9.0.0 activation; item (5): rows O132 and O133 stay in force with the lean guide's end date | Yes | Supersedes item (5) |
| O144, O145, O146 | Orchestrator and documenter roles, checklist tier, Sessions, 45-minute versus two-hour stall, owner-only merges of Tier A, deploy and checklist PRs | Yes (3.15, 8.5) | Names all three |
| O147 | Authorship of ingestion code; "AGENTS.md Section 12 still applies" | No (read as 10 and 11) | Keeps |
| O148 | Ingestion work may proceed under "the app lane of operating guide Section 2B or Section 2A" | No (read as Section 9 and 5 to 7) | Keeps |

## 6. Findings for the Reviewer and the owner (F-items)

Annex B.4 of the approved draft says Sections 10, 11, 15 and 17 "keep every source rule" except 10.11. That claim
is not exact: the rows labelled **Gap** above, F-04, F-05 (now restored), F-10 and F-16 are exceptions. The owner
decides each Gap row (restore it, or accept it by a ledger row, 6.17); the Coder has decided none of them.

These are things the Coder found while building. None is a decision. Each has one recommendation, as 19.6
allows when there is one fix.

- **F-01 Marker text.** `MARKER` in `scripts/check-app-lane-paths.py` still reads "App lane (operating guide 2B)".
  Changing it needs the same change in open PR bodies and in the tests. Recommendation: keep it for now and
  rename it in a later PR together with the PR template.
- **F-02 Adoption row coverage.** The pending row names O132(2) and O133(2) only; O132(1),(3),(6),(7) and
  O133(0),(1),(4),(5) rest on the general clause. Recommendation: name O132 and O133 in full as superseded,
  and name O117 as kept. The pending file is not edited by Stage 2.
- **F-03 O141 and lane details.** O141 cites 2A.4; the `Gate-Test-Implementer` commit trailer, "a started
  session without a verdict blocks an agent merge" and "the stricter reading controls" are not in Section 9.
  Recommendation: add one line to the adoption row saying O141 reads as 7.2 to 7.4 and 9.10, and decide whether
  to restore the trailer.
- **F-04 Tenant-data scope wording.** 11.3 replaces the named namespace list with a rule: every `veridex-*`
  namespace except `veridex-policy-test`, and `monitoring`, hold tenant data. The effect equals the old rule
  (anything not on the allowlist). It drops the "explicit as of `81ff5635`" marker and the line that future
  data-store namespaces stay in scope until the owner lists them. Recommendation: accept.
- **F-05 Host-scoped or cluster-scoped naming clause (restored).** The old rule (2) said that for a
  host-scoped or cluster-scoped test mutation the owner's message names the host or the resource kind instead of
  a namespace. 10.11 lacked it. Restored after review pass 1 (finding S1-04, R1-05) by one added sentence in
  10.11; 10.14 follows 10.11. This is a change to approved text (section 8).
- **F-16 Other Section 4 clauses not carried.** The register and D7 clauses of rule (3) (obsolete), and the
  "unauthorized drift" label of rule (4) for an agent-performed emergency mutation (10.8 still says agents never
  perform one). Decision for the owner (D-01 in the PR): accept, or restore the label.
- **F-06 Lessons.** 18.2 drops "on conflict ignore the lesson and report it". `agent-lessons/README.md` keeps
  the full reading rules. Recommendation: accept.
- **F-07 Minor lean-guide and plan rules not carried.** Comment-only tier rebuttal, "wrongly tiered work is
  redone", acceptance row in the same PR, the transition rule for plans in flight, the `process` issue label,
  and the rule not to reformat historical evidence. Recommendation: accept.
- **F-08 Specified meaning.** 12.5 defines Specified as the reviewer's confirmation for every tier; the standard
  (Section 4) and the old Maturity Register say "present in the architecture", and Tier C had no checkpoint 1.
  The guide ranks above the standard (1.2). The standard validator no longer compares meanings.
  Recommendation: accept.
- **F-09 Approval records.** 5.8 retires the `owner-approval-` record file for short plans, but
  `scripts/check-plan-approval.py` and its CI step stay for the 3 existing records and any full plan.
  Recommendation: keep them until no full plan remains.
- **F-10 Wording-only shortenings** of Sections 1, 5, 6, 11 and 14 (examples, code-block rule, "update code,
  tests and docs together"). Recommendation: accept.
- **F-11 Standard and workflow.** `docs/plan-and-phase-standard.md` and `docs/build-workflow.md` each got a
  precedence note and no other change. The standard still says the Planner runs on Claude Opus 5.5 and still
  requires approval records; the guide wins (1.2, 5.9, 6.21). `docs/build-workflow.md` and the four build-phase
  adapters are kept (B.25 decision: keep). Their pins moved.
- **F-12 `.github/` comments.** `.github/workflows/pr-governance.yml` line 44 and `.github/workflows/ci.yml`
  line 135 are comments that cite the lean guide and "AGENTS.md Governing Decisions". They are not changed, so
  the Stage 2 branch touches nothing under `.github/`. Recommendation: fix in a later PR with the marker.
- **F-13 Old citations.** Other documents cite old section numbers (for example `docs/working-app-build-guide.md`,
  the Engineering Documents plans, the runbooks). They are read through the redirect table in
  `docs/governance/agent-entry-points.md`. Historical evidence is not edited.
- **F-14 Draft file.** `docs/agents-operating-guide-draft.md` stays as the approved record. Recommendation:
  archive or delete it in a follow-up once the adoption row has merged.

- **F-15 Orphan nested item (low).** A 4-space-indented list item with no parent item passes the markdown
  subset, so after a manifest refresh a nested pinned point could sit under a bare heading of its own section.
  It stays visible (it renders as code) and the section hash and the floor still pin its text. Found by the
  gate-test implementer. Recommendation: accept.

## 7. Files changed by Stage 2, against the plan's file list

1. `AGENTS.md` (replaced), `docs/operating-guide.md` (deleted; restore from `0fe521c7`).
2. `scripts/check-agent-contract.py` and `docs/governance/agent-contract-manifest.json` (rewritten; schema 2),
   `scripts/check-build-phase-adapters.py` (guide pin removed, `AGENTS_SHA256`, `WORKFLOW_SHA256`,
   `STANDARD_SHA256`, `BUNDLE_VALIDATOR_SHA256` moved), `scripts/validate-plan-standard-v6.py` (guide strings,
   maturity check, standard pin), `scripts/check-app-lane-paths.py` (docstring and comments only).
3. Named in plan items 5 and 6 and left unchanged because they cite `AGENTS.md` without a section number:
   `docs/governance/artifact-authority.md`, `docs/templates/plan-and-closure-template-v6.md` and
   `docs/governance/agent-team-execution-profile-v6.md`. Comment-only edits: `scripts/check-plan-approval.py` and `scripts/ledger-batch.py` (one citation each). Not changed: `scripts/lint-provider-drift.py`,
   `scripts/lint-agent-lessons.py` (they cite `AGENTS.md` only in comments or as a file name), all four
   build-phase adapters, `.github/` (F-12), `agent-skills/` (vendored; checked, not rewritten).
4. `.claude/CLAUDE.md` (redirect table replaced by a pointer), `.claude/skills/veridex-gate/SKILL.md` (one citation).
5. `docs/governance/review-checklist.md` (links and rules moved to guide points; 45-minute stall),
   `docs/governance/agent-entry-points.md` (citation redirect table), `docs/plan-and-phase-standard.md` and
   `docs/build-workflow.md` (precedence note).
6. `agent-lessons/README.md`, `docs/evidence/ledger-pending/README.md`, `docs/templates/plan-approval-record.md`
   (one citation each).
7. New: this table and `gate-test-spec.md` in this folder.
8. Protected tests (`tests/test_check_agent_contract.py`, `tests/test_build_phase_adapters.py`,
   `tests/test_validate_plan_standard_v6.py` and the other tests that read the changed scripts) are not written
   by the Coder; `gate-test-spec.md` says what they must assert.

## 8. Changes after review pass 1 (Coder, head after 90624f7f)

Pass 1 verdicts: Reviewer R1-01 to R1-11, Security Reviewer S1-01 to S1-08 (PR 785 comments). Each fix is the
smallest the Coder found. Rule text that differs from the approved draft v0.4 is listed here and in the PR
description for the owner; 6.22 says changed approved text needs a new approval.

| Finding | Fix | Rule text changed? |
|---|---|---|
| R1-01, S1-01 (S4-01) | 2.7 now requires the owner's reply verbatim with its UTC time and a statement that it came as a new turn after the agent's turn ended | **Yes: 2.7** |
| R1-05 (part), S1-04 (F-05) | 10.11 gets the host-scoped and cluster-scoped naming sentence | **Yes: 10.11** |
| R1-02 | One fence rule for `split`, `visible_lines` and `mask_fences` (open and close only on an exact line), and a template of at most 8 lines | No |
| R1-02 (follow-up D1, found by the pass-2 test implementer) | A fence-like line inside the template other than the exact closer is refused | No |
| R1-03, S1-02 | The invisible, control, bidi and non-ASCII character rule runs on the whole text, code spans and fence included | No |
| R1-05 (rest) | Owner decisions listed (Gap rows, F-16); Annex B.4 correction stated in section 6 | No |
| S1-03 | Merge order stated as an owner action (the batch PR with the adoption row first or together); 1.1.4 not widened. Alternative for the owner: widen 1.1.4 to every row that names the old texts | No |
| R1-08, S1-05 | PR description refreshed; implementer ID and mutation table added from its report | No |
| R1-09 | F-02 and F-03 stay open: they are edits to the pending ledger file, which Stage 2 does not touch. Proposed text is in the PR | No |
| R1-11, S4-02 | Section 7 names the three unchanged files; section 5 states what was searched | No |
| R1-04, R1-06, R1-07, S1-06 | Test work or accepted lows; see the spec delta in `gate-test-spec.md` section 10 | No |

The two changed lines, as pairs for the reproduction in section 1 (draft text, then installed text):

    OLD 2.7: - **2.7** A record of a 2.3.2 authorization quotes the agent's message verbatim, with its UTC time, next to the owner's reply.
    NEW 2.7: - **2.7** A record of a 2.3.2 authorization quotes the agent's message verbatim and the owner's reply verbatim, each with its UTC time, and states that the reply came as a new turn after the agent's turn ended.
    OLD 10.11: - **10.11** It needs an authorization under Section 2 that names commands, namespaces, resource kinds, identity and an expiry of at most 24 hours.
    NEW 10.11: the old line, then " For a host-scoped or cluster-scoped write it names the host or the resource kind instead of a namespace."
