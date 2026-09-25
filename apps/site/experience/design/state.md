# Playbook state
Phase: 0 - Preflight (existing site)
Step: 0.4 (blocked)
Decisions: none yet
Next action: Playwright MCP tools are not configured for this session.
Run these two commands once, then restart Claude Code in
apps/site/experience to resume at step 0.4:
  claude mcp add playwright -- npx @playwright/mcp@0.0.82 --browser chromium
  npx --yes -p @playwright/mcp@0.0.82 playwright install chromium

## Progress so far (this session)
- Confirmed branch `site/experience-playbook` (not main), working tree
  clean at start (step 0.1 pass).
- `node_modules` existed but was stale/incomplete (missing `typescript`);
  ran `npm ci` from apps/site to fix it, then `npm run verify:website`
  passed clean (typecheck, lint - 2 pre-existing warnings in src/ui.tsx
  only, no errors -, 6 tests, build) (step 0.2 pass).
- Dev server started in background on http://127.0.0.1:4174, confirmed
  responding 200 (step 0.3 pass).
- Step 0.4 (Playwright screenshot proof) blocked: no playwright MCP tools
  available this session.

## Existing site
This site existed before the playbook. Its current look lives in
experience/src/styles.css; the page structure is in App.tsx and
routeRegistry.ts. Never delete or rewrite existing pages or content
without the user's approval.

## Existing site
This site existed before the playbook. Its current look lives in
experience/src/styles.css; the page structure is in App.tsx and
routeRegistry.ts. Never delete or rewrite existing pages or content
without the user's approval.
