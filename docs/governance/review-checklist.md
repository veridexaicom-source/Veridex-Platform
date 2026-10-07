# Independent Review Checklist

The reviewer may be a human or any approved review agent. The reviewer must
not approve its own substantive change.

- Confirm the linked issue and canonical plan describe the change.
- Review the diff before relying on the author's summary.
- Check correctness, security, tenant isolation, failure/retry behavior,
  concurrency, idempotency, compatibility, migrations, and performance.
- Confirm tests exercise negative and failure cases, not only happy paths.
- Verify rollback is viable and does not destroy the only durable copy.
- Reject maturity claims that exceed their retained proof class.
- Confirm `Reconciled`, `Running`, and live `Verified` claims identify the
  target, tested revision, UTC window, commands, result, and limitations.
- Record Critical, Important, and Suggestion findings with file/line evidence.
