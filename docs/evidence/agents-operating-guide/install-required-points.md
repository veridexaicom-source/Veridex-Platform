# AOG-1 install: required points, old to new

Stage 2 evidence for plan `AOG-1` (`plan.md`). Written by the Coder function of the install build. It records what
the Coder decided and approves nothing. A Reviewer must re-check it against `scripts/check-agent-contract.py` and
`docs/governance/agent-contract-manifest.json`.

## 1. Method and result

- Old set: the 221 required points of the PR 785 floor (guide v0.4 numbering, `AGENTS.md` at `4c934d9d`).
- New set: **249** required points of the installed v0.6 `AGENTS.md`. The manifest lists them and the
  script's `FLOOR` pins each by id, section and SHA-256 of the whole line.
- Each old point was mapped to the v0.6 point that now states its rule (section 2). A point whose line is unchanged
  keeps its id. A point that v0.6 rewrote keeps its id and now pins the v0.6 line. A renumbered point carries its old
  `replaces` list to its new id. A dropped rule is not pinned; the controls it covered are attached to the point that
  took its place, so every one of the 44 `OLD_CONTROLS` and 29 `LEAN_GUIDE_CONTROLS` is still covered (the script
  refuses the manifest otherwise).
- 60 v0.6 points that the old floor did not pin were added (section 3): every point that states an authorization,
  merge, ledger-binding, security-review, tenant-data or secret, mutation, protected-test, precedence or tier rule, and
  the migration, recovery and stack decisions that are new in v0.6.
- Of the 221 old points: 79 same line, 85 reworded under the same id, 51 renumbered or moved
  to another id or file, 6 dropped rules.
- Not pinned as required points (covered by the part hash only, as before): the other v0.6 points, for example roles 3.4
  to 3.7, most of 14, the stack list 16.1 to 16.11 except the points added, and Section 19 except 19.8, 19.12 and 19.13.
- The four Tier A governance files that the guide points to are hashed whole in the manifest `files` list. `docs/platform-facts.md`
  is not hashed: it is Tier B (4.4) and its facts carry last-verified dates.

## 2. Old point to new point

Rules that v0.6 loosened or removed, and that a Reviewer should read first: 1.1.4, 6.8, 7.2 to 7.6, 7.11, 8.7, A.4 and A.30.
All were decided by the owner or accepted in the adoption row; this table only records where they went.

| Old (v0.4) | Disposition | New (v0.6) | Note |
|---|---|---|---|
| p1.1 | same | 1.1 |  |
| p1.1.4 | reworded | 1.1.4 | Old: O89 and O121 bind over looser wording until the adoption row merges. New: from the adoption PR merge the guide prevails where it is looser than a binding row (owner decision B.62; R-01 and S-01 accepted). O141 stays. |
| p1.1.5 | reworded | 1.1.5 | Wording changed in v0.6 (change log); same rule. |
| p1.2 | reworded | 1.2 | Binding rows now rank above the owner message and the guide (except as 1.1.4 provides); the standard applies where the guide does not address the point. |
| p1.2.1 | reworded | 1.2.1 | Same intent: descendant files may only permit less. |
| p1.3 | reworded | 1.3 | Wording changed in v0.6 (change log); same rule. |
| p1.4 | reworded | 1.4 | Wording changed in v0.6 (change log); same rule. |
| p1.5 | reworded | 1.5 | Wording changed in v0.6 (change log); same rule. |
| p2.1 | same | 2.1 |  |
| p2.2 | reworded | 2.2 | Adds the 2.8 exception for the closed plan loop. |
| p2.3 | same | 2.3 |  |
| p2.3.1 | same | 2.3.1 |  |
| p2.3.2 | same | 2.3.2 |  |
| p2.3.3 | renumbered | 2.9 | Same rule, now 2.9 (B.44). |
| p2.3.4 | renumbered | 2.11, 6.22 | Now 2.11 (a plan approval is a record) and 6.22. The loop confirmation half (A.30) is dropped with A.30. |
| p2.4 | same | 2.4 |  |
| p2.5 | reworded | 2.5 | Adds: stopping revokes any open authorization. |
| p2.6 | same | 2.6 |  |
| p2.7 | reworded (rule changed) | 2.7, 2.7.2 | Old 2.7 (record of a 2.3.2 authorization) is now 2.7.2; the new 2.7 is the general recording rule. |
| p3.1 | reworded | 3.1 | Wording changed in v0.6 (change log); same rule. |
| p3.2 | reworded | 3.2 | Wording changed in v0.6 (change log); same rule. |
| p3.3 | reworded | 3.3 | Wording changed in v0.6 (change log); same rule. |
| p3.3.2 | renumbered | 3.3.1 | Old: the orchestrator relays no verdicts and no authorization. Now 3.3.1 (never invents or alters a verdict) and the closed plan loop file; the new 3.3.2 is the briefs rule. |
| p3.9 | reworded | 3.9 | Wording changed in v0.6 (change log); same rule. |
| p3.10 | reworded | 3.10 | Wording changed in v0.6 (change log); same rule. |
| p3.11 | reworded | 3.11 | Wording changed in v0.6 (change log); same rule. |
| p3.12 | reworded (rule changed) | 3.12, 3.12.1 | Old: the Coder may start reviewers but does not rate findings. Now 3.12 (Tier A: only the Orchestrator or the owner starts reviewers) and 3.12.1 (Tier B and C). |
| p3.13 | reworded | 3.13 | Wording changed in v0.6 (change log); same rule. |
| p3.14 | same | 3.14 |  |
| p3.15 | reworded | 3.15 | The stall timer starts at brief issue; the owner-may-mark-failed text is now 3.15.1, and the loop replacement rule is 3.15.2 and A.7. |
| p4.1 | reworded | 4.1 | Wording changed in v0.6 (change log); same rule. |
| p4.2 | reworded | 4.2 | Wording changed in v0.6 (change log); same rule. |
| p4.3 | reworded | 4.3 | Wording changed in v0.6 (change log); same rule. |
| p4.4 | reworded | 4.4 | Wording changed in v0.6 (change log); same rule. |
| p4.5 | reworded | 4.5 | Wording changed in v0.6 (change log); same rule. |
| p4.6 | reworded | 4.6 | Section list replaced by a file list; this guide and the plan standard are Tier A in full (4.9). |
| p4.7 | reworded | 4.7 | Wording changed in v0.6 (change log); same rule. |
| p4.8 | reworded | 4.8 | Wording changed in v0.6 (change log); same rule. |
| p4.9 | same | 4.9 |  |
| p4.10 | same | 4.10 |  |
| p4.11 | reworded | 4.11 | Wording changed in v0.6 (change log); same rule. |
| p5.1 | reworded | 5.1 | Wording changed in v0.6 (change log); same rule. |
| p5.1.1 | same | 5.1.1 |  |
| p5.2 | reworded | 5.2 | Wording changed in v0.6 (change log); same rule. |
| p5.3 | reworded | 5.3 | Wording changed in v0.6 (change log); same rule. |
| p5.4 | same | 5.4 |  |
| p5.5 | same | 5.5 |  |
| p5.6 | reworded | 5.6 | Wording changed in v0.6 (change log); same rule. |
| p5.7 | reworded | 5.7 | Two pages replaced by 1,800 words (Tier A) and 900 words (Tier B). |
| p5.8 | reworded | 5.8 | Wording changed in v0.6 (change log); same rule. |
| p6.1 | renumbered | 6.5 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.2 | renumbered | 6.6 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.3 | renumbered | 6.7 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.4 | renumbered | 6.7, 6.7.1 | Old 6.4 (the Reviewer decides security relevance) is now part of 6.7 and 6.7.1. Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.5 | renumbered | 6.6, 6.7 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.6 | renumbered | 6.4, 6.8 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.7 | renumbered | 6.8 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.8 | dropped | 6.9 (controls only) | Dropped. The automatic third pass is removed; 6.9 says there is no automatic third pass and a further pass needs an A-item. B.36, B.50 |
| p6.9 | reworded (rule changed) | 6.9 |  |
| p6.10 | reworded | 6.10 | Wording changed in v0.6 (change log); same rule. |
| p6.11 | reworded | 6.11 | Wording changed in v0.6 (change log); same rule. |
| p6.12 | reworded | 6.12 | Wording changed in v0.6 (change log); same rule. |
| p6.13 | reworded | 6.13 | Wording changed in v0.6 (change log); same rule. |
| p6.14 | reworded | 6.14 | The "UNCONFIRMED high blocks" half moved to 6.12. |
| p6.15 | renumbered | 6.11.5 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.16 | renumbered | 6.15 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.17 | renumbered | 6.16 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.18 | renumbered | 6.17 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.19 | renumbered | 6.18 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.20 | renumbered | 6.19 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p6.21 | reworded | 6.21 | Wording changed in v0.6 (change log); same rule. |
| p6.22 | reworded | 6.22 | Wording changed in v0.6 (change log); same rule. |
| p7.1 | reworded | 7.1 | Wording changed in v0.6 (change log); same rule. |
| p7.2 | dropped | 7.5 (controls only) | Dropped. The three independent test roles are removed; 7.5 lets the Coder write protected tests and keeps independent authors only where the plan or a binding row (O141) says so. B.38, B.53; adoption row (6) accepts R-02 and S-07 |
| p7.3 | dropped | 7.5 (controls only) | Dropped. See 7.2. B.38, B.53; R-02, S-07 |
| p7.4 | dropped | 7.5 (controls only) | Dropped. See 7.2. B.38, B.53; R-02, S-07 |
| p7.5 | reworded | 7.5 | SAME ID, OPPOSITE RULE. Old: the Coder never writes protected tests. New: the Coder may write them if each is shown failing without its control and the Security Reviewer reads it in full; O141 stays where it applies. The owner accepted R-02 and S-07 (adoption row (6)). |
| p7.6 | dropped | 7.5, 3.13 (controls only) | Dropped. The ban on a test specifier or implementer reviewing the change is now 3.13 (a session that wrote any part of a change cannot review it); the app lane exception is gone. B.45, B.55; R-02 |
| p7.7 | renumbered | 7.3, 7.6 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p7.8 | renumbered | 7.6 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p7.9 | renumbered | 7.6 | Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p7.11 | renumbered | 7.3, 7.7.2 | Old: adversarial tests for Tier A and B, recovery tests for stateful parts and triggers. Now 7.3 (adversarial tests named in the plan, Tier A) and 7.7.2 (recovery test); Tier B has no blanket adversarial-test rule (B.53). The new 7.11 is the required-checks rule. Sections 6 and 7 were renumbered in v0.6 (B.50, B.51, B.53); the old number now holds a different rule. |
| p8.1 | reworded | 8.1 | Wording changed in v0.6 (change log); same rule. |
| p8.2 | reworded | 8.2 | Wording changed in v0.6 (change log); same rule. |
| p8.3 | same | 8.3 |  |
| p8.4 | reworded | 8.4 | An owner-merged row is no longer the only way to accept a material finding (6.16). |
| p8.5 | same | 8.5 |  |
| p8.5.1 | same | 8.5.1 |  |
| p8.5.2 | reworded | 8.5.2 | Wording changed in v0.6 (change log); same rule. |
| p8.5.3 | reworded | 8.5.3 | Wording changed in v0.6 (change log); same rule. |
| p8.5.4 | reworded | 8.5.4 | Wording changed in v0.6 (change log); same rule. |
| p8.6 | reworded | 8.6 | Wording changed in v0.6 (change log); same rule. |
| p8.7 | reworded | 8.7 | Looser: a head that lacks origin/main may merge when the new main commits touch none of the PR files and none of the 4.3 paths. |
| p8.8 | reworded | 8.8 | Wording changed in v0.6 (change log); same rule. |
| p8.9 | reworded | 8.9 | Wording changed in v0.6 (change log); same rule. |
| p8.10 | same | 8.10 |  |
| p9.1 | reworded | 9.1 | Wording changed in v0.6 (change log); same rule. |
| p9.1.1 | reworded | 9.1.1 | Wording changed in v0.6 (change log); same rule. |
| p9.2 | same | 9.2 |  |
| p9.3 | same | 9.3 |  |
| p9.4 | reworded | 9.4 | Wording changed in v0.6 (change log); same rule. |
| p9.4.1 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.2 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.3 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.4 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.5 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.6 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.7 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.8 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.9 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.10 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.11 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.12 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.4.13 | moved | 9.4 | Moved unchanged to section 1 of docs/governance/app-lane-procedures.md (pinned file); guide 9.4 points to it (B.60). |
| p9.5 | same | 9.5 |  |
| p9.6 | same | 9.6 |  |
| p9.7 | reworded | 9.7 | Wording changed in v0.6 (change log); same rule. |
| p9.8 | same | 9.8 |  |
| p9.9 | same | 9.9 |  |
| p9.10 | reworded | 9.10 | Wording changed in v0.6 (change log); same rule. |
| p9.11 | reworded | 9.11 | Third pass removed; follows 6.8 and 6.9. Operator-tool duties moved to the procedures file. |
| p9.11.1 | same | 9.11.1 |  |
| p9.11.2 | moved | 9.11 | Moved unchanged to section 2 of the procedures file (B.60). |
| p9.11.3 | moved | 9.11 | Moved unchanged to section 2 of the procedures file (B.60). |
| p9.11.4 | moved | 9.11 | Moved unchanged to section 2 of the procedures file (B.60). |
| p9.11.5 | same | 9.11.5 |  |
| p9.12 | same | 9.12 |  |
| p9.12.1 | same | 9.12.1 |  |
| p9.12.2 | same | 9.12.2 |  |
| p9.12.3 | same | 9.12.3 |  |
| p9.12.4 | reworded | 9.12.4 | Wording changed in v0.6 (change log); same rule. |
| p9.12.5 | reworded | 9.12.5 | Wording changed in v0.6 (change log); same rule. |
| p9.12.6 | reworded | 9.12.6 | Wording changed in v0.6 (change log); same rule. |
| p9.13 | reworded | 9.13 | Wording changed in v0.6 (change log); same rule. |
| p9.14 | same | 9.14 |  |
| p9.15 | same | 9.15 |  |
| p9.16 | reworded | 9.16 | Wording changed in v0.6 (change log); same rule. |
| p9.16.1 | reworded | 9.16.1 | Security Reviewer needed when the change includes a migration or is security-relevant (6.7.1). |
| p9.16.2 | same | 9.16.2 |  |
| p9.16.3 | same | 9.16.3 |  |
| p9.16.4 | moved | 9.16 | Moved unchanged to section 3 of the procedures file (B.60). |
| p9.16.5 | moved | 9.16 | Moved unchanged to section 3 of the procedures file (B.60). |
| p9.16.6 | moved | 9.16 | Moved unchanged to section 3 of the procedures file (B.60). |
| p9.17 | reworded | 9.17 | Wording changed in v0.6 (change log); same rule. |
| p9.17.1 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.2 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.3 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.4 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.5 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.6 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.7 | moved | 9.17 | Moved unchanged to section 4 of the procedures file (B.60). |
| p9.17.8 | same | 9.17.8 |  |
| p9.18 | same | 9.18 |  |
| p10.1 | same | 10.1 |  |
| p10.2 | reworded | 10.2 | Wording changed in v0.6 (change log); same rule. |
| p10.3 | reworded | 10.3 | Wording changed in v0.6 (change log); same rule. |
| p10.4 | reworded | 10.4 | Wording changed in v0.6 (change log); same rule. |
| p10.5 | reworded | 10.5 | Wording changed in v0.6 (change log); same rule. |
| p10.6 | reworded | 10.6 | Wording changed in v0.6 (change log); same rule. |
| p10.7 | same | 10.7 |  |
| p10.8 | same | 10.8 |  |
| p10.9 | same | 10.9 |  |
| p10.9.1 | same | 10.9.1 |  |
| p10.10 | same | 10.10 |  |
| p10.11 | reworded | 10.11 | Wording changed in v0.6 (change log); same rule. |
| p10.12 | reworded | 10.12 | Absorbs old 10.12.6 and 10.12.7. |
| p10.12.5 | same | 10.12.5 |  |
| p10.12.6 | renumbered | 10.12 | Folded into 10.12 (B.56). |
| p10.12.7 | renumbered | 10.12 | Folded into 10.12 (B.56). |
| p10.13 | same | 10.13 |  |
| p10.14 | same | 10.14 |  |
| p10.15 | same | 10.15 |  |
| p10.16 | reworded | 10.16 | Cut-off set to 2026-11-01 (adoption row, Decision (7)). |
| p10.16.1 | same | 10.16.1 |  |
| p10.16.2 | same | 10.16.2 |  |
| p10.17 | same | 10.17 |  |
| p10.18 | same | 10.18 |  |
| p11.1 | same | 11.1 |  |
| p11.1.1 | reworded | 11.1.1 | Wording changed in v0.6 (change log); same rule. |
| p11.1.2 | same | 11.1.2 |  |
| p11.1.3 | same | 11.1.3 |  |
| p11.1.4 | same | 11.1.4 |  |
| p11.1.5 | same | 11.1.5 |  |
| p11.1.6 | same | 11.1.6 |  |
| p11.2 | reworded | 11.2 | Wording changed in v0.6 (change log); same rule. |
| p11.3 | reworded | 11.3 | Wording changed in v0.6 (change log); same rule. |
| p11.4 | same | 11.4 |  |
| p11.4.1 | same | 11.4.1 |  |
| p11.4.2 | same | 11.4.2 |  |
| p11.4.3 | same | 11.4.3 |  |
| p11.6 | reworded | 11.6 | Wording changed in v0.6 (change log); same rule. |
| p11.7 | same | 11.7 |  |
| p12.1 | same | 12.1 |  |
| p12.2 | reworded | 12.2 | Wording changed in v0.6 (change log); same rule. |
| p12.4 | same | 12.4 |  |
| p12.7 | same | 12.7 |  |
| p13.1 | same | 13.1 |  |
| p13.2 | same | 13.2 |  |
| p13.3 | same | 13.3 |  |
| p13.4 | same | 13.4 |  |
| p13.5 | same | 13.5 |  |
| p13.6 | same | 13.6 |  |
| p13.7 | reworded | 13.7 | Adds the 8.9 attribution line test for an agent merge. |
| p13.8 | reworded | 13.8 | Allows the 2.8 loop continuation only; grants no standing authority. |
| p14.10 | reworded | 14.10 | Wording changed in v0.6 (change log); same rule. |
| p15.7 | renumbered | 15.3 | Same text, renumbered (platform facts moved to docs/platform-facts.md, B.57). |
| p17.1 | same | 17.1 |  |
| p17.2 | same | 17.2 |  |
| p17.3 | same | 17.3 |  |
| p17.4 | reworded | 17.4 | Adds: recovery is stated as unproven until a dated drill exists, and the gap is listed in the maturity register. |
| p17.5 | same | 17.5 |  |
| p17.6 | same | 17.6 |  |
| p18.4 | same | 18.4 |  |
| p18.5 | same | 18.5 |  |
| p18.6 | same | 18.6 |  |
| p18.7 | same | 18.7 |  |
| p18.8 | reworded | 18.8 | Migrations are immutable once merged to main or applied to a shared environment, whichever is first (7.13). |
| p18.9 | same | 18.9 |  |
| pA.4 | renumbered | A.1, 2.8, 2.8.2 | The loop rules moved to docs/governance/closed-plan-loop.md (B.61); the guide keeps A.1 and 2.8. Old A.4 (every orchestrator needs its own authorization) is relaxed by 2.8: a scoped authorization may cover replacement orchestrators. |
| pA.5 | renumbered | A.1 | No agent starts a loop on its own: the owner invokes it (A.1, 2.8). |
| pA.30 | dropped | A.1, 2.8, 2.8.3 (controls only) | Dropped. The standing grant of the loop is gone; each use needs a scoped owner authorization (A.1, 2.8). The SP1, bypass-test and exercise conditions are not carried (A.10 makes the checker optional). B.15, B.40, B.61; plan, Owner authorizations needed, item 3 |

## 3. v0.6 points added to the floor

| Point | Reason |
|---|---|
| p1.1.1 | precedence |
| p1.1.2 | precedence |
| p2.7.1 | authorization record |
| p2.8.1 | authorization |
| p2.8.4 | authorization |
| p2.10 | authorization, merge |
| p3.3.2 | roles |
| p3.8 | security review |
| p3.15.1 | roles |
| p3.15.2 | roles |
| p3.16 | merge |
| p4.12 | tier |
| p4.12.1 | tier |
| p4.12.2 | tier |
| p4.12.3 | tier |
| p5.3.1 | plan approval |
| p5.6.1 | authorization |
| p6.1 | tier |
| p6.1.1 | security review |
| p6.2 | tier |
| p6.11.1 | findings |
| p6.11.2 | findings |
| p6.20 | plan approval |
| p7.2 | protected test, merge |
| p7.4 | protected test |
| p7.7 | tests |
| p7.7.1 | protected test |
| p7.7.3 | protected test |
| p7.7.4 | recovery |
| p7.9 | tests |
| p7.11 | merge, protected test |
| p7.12 | protected test |
| p7.13 | protected test |
| p8.11 | merge |
| p9.15.1 | deploy |
| p10.12.1 | mutation |
| p10.12.2 | mutation |
| p10.12.3 | mutation |
| p10.12.4 | mutation |
| p11.5 | secret |
| p12.3 | maturity |
| p12.4.1 | maturity |
| p12.5 | maturity |
| p12.8 | maturity |
| p12.13 | completion |
| p13.9 | ledger |
| p14.6 | GitOps |
| p14.9 | scope |
| p15.2 | platform |
| p15.5 | platform |
| p16.2 | stack |
| p16.4 | secrets |
| p16.6 | stack |
| p16.12 | stack |
| p18.2 | authorization |
| p18.3.1 | authorization |
| p18.10 | prohibition |
| p19.8 | authorization |
| p19.12 | authorization |
| p19.13 | authorization |

## 4. Changes to `scripts/check-agent-contract.py`

1. `FLOOR` regenerated from the installed text (section 3 and the counts above). `OLD_CONTROLS` and `LEAN_GUIDE_CONTROLS` unchanged.
2. `HASHED_FILES` grew from two to six: the four governance files `app-lane-procedures.md`, `app-lane-tests.md`,
   `closed-plan-loop.md` and `platform-allowlist.md` are hashed whole (guide 4.6, 8.5.2).
3. Point 19.10 holds three one-block templates (D-item, A-item, E-item). The check allowed one fenced block of at most 8
   lines. It now allows at most `FENCE_MAX_BLOCKS = 3` blocks, each still at most 8 lines, plain printable ASCII, opened
   by exactly three backticks and `text`, closed by exactly three backticks, and only in Section 19. Why this and not one
   merged block: it changes one constant and one message, keeps every other fence rule, and leaves the guide text as
   reviewed. A merged block would have needed the 8-line limit raised to 16 and a rewrite of point 19.10.
4. Docstring and comments updated. The manifest `plan` field names the install. Section 7's heading is "## 7. Tests" in
   v0.6 (the manifest part heading changed with it).
5. No other check was changed: structure order, the markdown subset, the placeholder rule, the ledger checks, the pinned
   rows O49 and O50 and `declared_by` are as in PR 785.

