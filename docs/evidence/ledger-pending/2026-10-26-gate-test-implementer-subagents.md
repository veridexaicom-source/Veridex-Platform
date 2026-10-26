# Subagent gate-test implementers count as independent (2A.4)

Status: PENDING. A proposal; it binds only when the owner merges the batch pull request that appends it.
Date: 2026-10-26
Conflict: Lean operating guide 2A.4 requires a gate-test implementer independent of the builder. In the AUTH-D98 builds (pull requests 758 and 761) every gate test was written by a subagent that the builder session spawned. Build review finding R2 on pull request 758 asked the owner whether that is independent enough.
Decision: The owner accepts a subagent spawned by the builder session as an independent gate-test implementer under 2A.4 when all of these hold: it is a fresh agent, never a fork, so it starts without the builder's conversation; it works only from a written brief and the repository; its agent ID, model and gate-test commits are recorded in the build evidence; it changes only test files, and the builder never edits its tests; the Reviewer and the Security Reviewer are other fresh sessions. A build that misses any condition needs an implementer the owner starts. Scope: every Tier A build from 2026-10-26, including the AUTH-D98 builds already done. Rollback: a later row that names this one.
Source: https://github.com/veridexaicom-source/veridex-platform/pull/758
