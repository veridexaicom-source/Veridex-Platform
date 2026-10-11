# Review cap note: plan standard 2.1.0 (PR #600)

The first Tier 2 review of #600 counted five iterations, which is the Section 9 default cap. The three material findings were fixed by the builder, but a further independent review of the fixes needs an owner decision because the default cap is used up. The owner also needs to say whether #600 carries the iteration count of the withdrawn #599 (12 cumulative, see `docs/evidence/plan-standard-3-0-0/` on branch `docs/plan-standard-3-0-0`) or starts at zero as a separate, reduced packet. The builder's reading is that #600 is a new, smaller packet and starts a new count, but this is not recorded as an owner decision. Owner confirmation: PENDING.

## Owner confirmation (2026-10-11)

The owner confirmed in session: "confirm the fresh count and authorise the re-review of #600". Recorded decisions:

1. PR #600 is a new, reduced packet and starts a fresh iteration count; it does not inherit the 12 cumulative iterations of the withdrawn #599.
2. One further fresh Tier 2 review of the builder's fixes (code commit `4f7b310e`) is authorised. The count for #600 is therefore review 1 (5 iterations, findings R1-R3) plus this re-review. Under the Section 9 default of five, any iteration beyond the first review's count is covered only by this authorisation, which is limited to this one re-review.

## Second re-review authorisation (2026-10-11)

After the first re-review returned BLOCKED (N1-N4, `tier2-review-2-2026-10-11.md`) and the builder fixed the findings (code commit `384aeb8d`), the owner wrote: "i authorise one more fresh Tier 2 review of 384aeb8d, with the same reduced scope." This authorises exactly one further fresh review of those fixes. It does not raise the Section 9 default cap generally and does not authorise a further review after it; the count remains cumulative for #600.

## Outcome (appended 2026-10-11)

The authorised review returned BLOCKED (`tier2-review-3-2026-10-11.md`, `BLOCKED_REVIEW_CAP`). The builder fixed M1-M3 and the cheap non-material items, but no further review is authorised. Merging therefore rests on the owner's decision about unreviewed fixes, or on a new authorisation. The standard version is now `3.0.0` (the withdrawn #599 used the same number; #599 is superseded by this PR).
