# Playbook state
Phase: 0 - Preflight (existing site)
Step: 0.6 (waiting on user)
Decisions:
- 2026-09-25: page titles are `<label> · Veridex <area name>`, as in the
  tests and ui.tsx; experience/CLAUDE.md updated to match.
Next action: ask the user step 0.6 (keep the current look or redesign).
Open conflict, needs a user decision before any page work: the site
shows simulated data from src/mock.ts, but experience/CLAUDE.md forbids
simulated account, tenant, document or service data (design/audit.md
item 1).

## Progress so far (this session)
- Confirmed branch `site/experience-playbook` (not main), working tree
  clean at start (step 0.1 pass).
- `node_modules` existed but was stale/incomplete (missing `typescript`);
  ran `npm ci` from apps/site to fix it, then `npm run verify:website`
  passed clean (typecheck, lint - 2 pre-existing warnings in src/ui.tsx
  only, no errors -, 6 tests, build) (step 0.2 pass).
- Dev server started in background on http://127.0.0.1:4174, confirmed
  responding 200 (step 0.3 pass).
- Step 0.4 (Playwright screenshot proof) blocked in the first session: no
  playwright MCP tools.
- 2026-09-25 (session 2): Playwright MCP connected. Home page captured at
  375 px: design/screenshots/phase0-home-375.png (step 0.4 pass).
  Notes for the 0.5 audit: page scrolls sideways at 375 px; the header
  nav stacks into a tall column; the header shows a named person
  ("Amara Osei") from src/mock.ts; console has one error, a 404 for
  /favicon.ico.
- Step 0.5 audit done: 8 areas x 3 widths screenshotted
  (design/screenshots/audit-*), findings in design/audit.md,
  check:tokens:website exits 1 with 51 flagged lines (step 0.5 pass).

## Existing site
This site existed before the playbook. Its current look lives in
experience/src/styles.css; the page structure is in App.tsx and
routeRegistry.ts. Never delete or rewrite existing pages or content
without the user's approval.
