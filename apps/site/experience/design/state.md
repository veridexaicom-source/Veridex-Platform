# Playbook state
Phase: 0 - Preflight (existing site)
Step: 0.5 (blocked: waiting on user)
Decisions: none yet
Next action: the page-title rule in experience/CLAUDE.md
("<label> · Veridex local website") disagrees with
src/website.test.tsx, which expects "Documents · Veridex Workspace"
(`<label> · Veridex <surface>`, set in src/ui.tsx:55). Per CLAUDE.md,
ask the user which is intended before starting the 0.5 audit.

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

## Existing site
This site existed before the playbook. Its current look lives in
experience/src/styles.css; the page structure is in App.tsx and
routeRegistry.ts. Never delete or rewrite existing pages or content
without the user's approval.
