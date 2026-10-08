# Autonomous Agent Activation

Neither integration is activated by repository documentation. App installation,
credentials, and live settings require a separate administrator action and
retained verification.

## Claude Code

1. Install the official Claude GitHub App for this repository.
2. Prefer Anthropic workload identity federation when available; otherwise add
   `ANTHROPIC_API_KEY` as a repository or environment secret.
3. Start from the official `anthropics/claude-code-action` workflow, pin the
   Action to a reviewed immutable commit, and constrain triggers to users with
   repository write access.
4. Review every requested write permission. Do not expose credentials to
   untrusted pull-request code or use `pull_request_target` to execute it.
5. Require an independent review of the workflow and a non-production test
   before enabling `@claude`.

## Codex review

Codex code review is enabled through the official Codex/ChatGPT GitHub
connection and workspace controls, not through a repository API-key workflow.
An administrator must connect this repository, restrict repository access, and
enable review in the applicable Codex workspace. Review generated findings
before submitting comments or changes. Record the connection and a successful
test review; do not infer activation from this document.

## Required activation evidence

- Repository and App identity, acting administrator, and UTC observation time.
- Granted permissions and credential mechanism, without recording secrets.
- Workflow or review URL, tested revision, result, and limitations.
- Deactivation procedure and an owner.
