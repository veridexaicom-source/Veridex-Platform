# Playbook state
Phase: 1 - Discover
Step: 1.1 brief interview (question 1: audience)
Decisions:
- 2026-09-25: page titles are `<label> · Veridex <area name>`, as in the
  tests and ui.tsx; experience/CLAUDE.md updated to match.
- 2026-09-25: sample data (src/mock.ts) stays, clearly labelled. Every
  page shows a visible "Sample data" badge in the page head (the header
  account is sample data on every page). The "77,369 documents governed"
  and "99.97% uptime" claims are removed from the home page. The rule in
  experience/CLAUDE.md now allows labelled sample data only, and
  website.test.tsx fails if mock.ts data appears without the label.
- 2026-09-25 (step 0.6): keep the current look. Phase 3.1 extracts tokens
  from styles.css; Phase 2 is skipped.
- 2026-09-25: the "4.1 M fields verified" and "312 K decisions traced"
  home stats are removed too; the home page has no stats row now.
- 2026-09-25: experience/CLAUDE.md says 70 planned pages, matching
  website.test.tsx. PLAYBOOK.md still says 60 (lines 56, 77, 118); not
  changed, the user asked for CLAUDE.md only.
- Step 0.7 (logo, brand colours or fonts, copy, photos, Figma or Canva):
  not asked; the user said to continue to Phase 1. Cover it in the 1.1
  interview under constraints.
Next action: Phase 1.1 brief interview, one question at a time. Q1 asked:
who visits the site and what they believe. Write answers to
design/brief.md as they come in.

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
- Sample-data change: test attacked by removing, hiding (aria-hidden),
  moving the label out of main and renaming it; each failed the test.
  With the header user removed too, the test still caught /features, and
  form-field values alone caught /login. Nav names that also appear in
  mock.ts (e.g. "Tenant admin") are excluded. Playwright: label visible on
  all 70 pages at 375/768/1440; verify passes; raw values unchanged (51).

## Existing site
This site existed before the playbook. Its current look lives in
experience/src/styles.css; the page structure is in App.tsx and
routeRegistry.ts. Never delete or rewrite existing pages or content
without the user's approval.
