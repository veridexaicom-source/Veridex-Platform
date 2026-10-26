# AUTH-ROLE-1 revision 3 plan review: confirm passes

- **PR:** 763, revision 3 at `943fb9c529b475912864c2cceb781aea9a07c180`
- **Date:** 2026-10-26
- **Passes:** pass 1 on `46b0a3c2`, confirm on `6d97f0ff` (revision 2), and one more confirm per role on `943fb9c5` on the owner's typed reason (PR 763 comment, 2026-10-26T22:17Z). The plan file is unchanged after `943fb9c5`; later commits add review records only.

## Verdicts on revision 3

| Role | Verdict | Closed |
| --- | --- | --- |
| Reviewer | APPROVE | AR-C1 to AR-C4 |
| Security Reviewer | APPROVE | AR-Q10 to AR-Q12 |

No material finding is open (2A.6). Checked: every seeded and test permission passes the new field rules; every existing assignment test is same-tenant or uses a system `is_system` role; the derived platform-scope-name list matches every user-token and service-token scope; no separator a backend might split on survives the rules.

## Carried to the build

The build must meet each item; the build review checks them.

| ID | Severity | Requirement |
| --- | --- | --- |
| AR-Q13, AR-C8 | Low | Legacy permission rows that break R2's rules still reach `X-Roles`. ForwardAuth drops any element whose resource or action fails the two rules, and S1's count of such rows is reported before deploy; a non-zero count gets a forward data fix the owner decides. |
| AR-Q14, AR-C6 | Low | The normalization function removes Default_Ignorable code points (including U+200C and U+200D) before comparing names; stored names keep them. One test: `tenant` + U+200D + `-admin` is refused. |
| AR-Q15, AR-C5 | Low | `EnsureState` resets `changed` at the start of each `decide` call (or returns it per attempt), and `decide` has no side effects; a retry test asserts `changed`. |
| AR-C7 | Info | The shared normalization also widens AUTH-D98's ingestion block (a fullwidth reserved name now blocks exchange): intended. S1 counts with the new function; the implementer adds a case. |
| AR-C8 | Info | The rewritten AD-G4 case seeds the cross-tenant non-system role with raw SQL, since R3 refuses it through the API. |
| AR-Q10 | Info | Contract recorded: a backend splits an `X-Roles` element at the first `:` (seeded `gate:1:approve` needs it). |
| AR-Q16 | Info | Temporal reads its own `permissions` claim under a separate audience; that it ignores `X-Roles` and auth-audience tokens is ASSUMED (configured outside this repository). |

## Plan file location

The plan moved from `docs/plans/auth-role-1.md` to `docs/evidence/auth-role-1/plan.md` after the confirm, because `scripts/lint-plan-template.py` holds `docs/plans/` to the standard's full scaffold, which lean guide 2A plans do not use (the AUTH-D98 plan lives in its evidence folder for the same reason). The content is unchanged: the file's git blob is `f928dcd7b508e3912878d66f1aefac3b28446f9a` at `943fb9c5` and after the move.
