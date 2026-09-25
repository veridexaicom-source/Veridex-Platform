# Playbook state
Phase: 0 - Preflight (existing site)
Step: 0.1
Decisions: none yet
Next action: confirm the branch, run `npm run verify:website`, start the
dev server and verify Playwright screenshots, then the existing-site audit.

## Existing site
This site existed before the playbook. Its current look lives in
experience/src/styles.css; the page structure is in App.tsx and
routeRegistry.ts. Never delete or rewrite existing pages or content
without the user's approval.
