# Existing-site audit (Phase 0, step 0.5)

Date: 2026-09-25. Branch `site/experience-playbook` at `bff4a71`. Dev server
http://127.0.0.1:4174. Lighthouse and axe come in Phase 6.

Pages checked (one per site area) at 375, 768 and 1440 px:
`/` (Marketing), `/login` (Identity), `/app/documents` (Workspace),
`/review` (Human review), `/app/admin` (Tenant admin), `/platform-admin`
(Platform admin), `/share/sample-link` (Secure sharing), `/governance`
(Governance).

Screenshots: `design/screenshots/audit-<area>-<width>.png` (full page,
ignored by Git).

## What works
- All 8 pages render with one `h1`, a skip link to `main#main`, and titles
  of the form `<label> · Veridex <area name>`.
- No external links on any checked page.
- No console errors or warnings apart from the favicon 404 (below).
- 768 and 1440 px: no sideways scroll. Layout is calm and readable: serif
  headings, a warm cream background, and restrained accent colours.
- The home hero has a clear line ("Every AI answer, backed by evidence.")
  and a real seven-gate pipeline list.
- Colours are already mostly CSS custom properties in `:root` of
  `src/styles.css` (bg, surface, line, ink, accent, blue, gold, ok, warn,
  bad), so tokens can be pulled from them.

## What doesn't work
1. **Simulated data (conflicts with an invariant).** `experience/CLAUDE.md`
   says "No account, tenant, document or service data is simulated". The
   site shows made-up data from `src/mock.ts` (246 lines, 29 data sets):
   the header user "Amara Osei", document names, counts ("1,284 total
   documents"), home metrics ("77,369 documents governed", "99.97% uptime,
   last 90 days"), tenants, jobs, invoices and more. It is used by 6 page
   files in `src/pages/`. The tests pass, so nothing checks this rule.
   The user must decide how to handle it.
2. **Sideways scroll at 375 px on every page.** Page is 467 to 489 px wide
   in a 360 px viewport. Causes: the header's account chip and
   "PROTOTYPE" badge, and wide tables (`/app/documents`, `/review`,
   `/platform-admin`) and panels (`/app/admin`).
3. **Header at 375 px is 319 px tall.** The top nav stacks into a narrow
   column of wrapped two-word links. On a phone, the page content starts
   below the first screen.
4. **Two navs above the content.** The area nav (sidebar at 1440, a wrapped
   pill row at 375/768) plus the top nav plus a page head ("Home",
   `veridexeai.com/`) come before the hero. On the home page the real
   message starts about 300 px down at 1440 and about 450 px down at 768.
5. **Page head repeats the nav.** Every page opens with the label as `h1`
   and the URL as a code chip ("Home", "veridexeai.com/"), so the home
   page's `h1` is "Home", not the hero line.
6. **Identical card rows.** The home page has a four-stat row followed by an
   identical three-card row (Verify/Trace/Control), which the rules say to
   avoid. At 768 px the three cards stack into tall, mostly empty boxes.
7. **Tables squeeze on mobile.** At 375 px, document names wrap to 3 or 4
   lines ("Q3 Board Pack / — / Consolidated").
8. **Favicon 404.** `/favicon.ico` is missing; the only console error.
9. **Fonts.** Georgia plus system sans, nothing loaded. (PLAYBOOK.md 3.1 says
   styles.css names Manrope; it no longer does.) Base size is `15px`.

## Raw values (`npm run check:tokens:website`, exits 1)
51 flagged lines, all in `src/styles.css`:
- Raw hex colours: 48 lines (9 of them hold more than one), mostly `#fff`, tinted badge backgrounds
  (`#28603c14` and similar), hover greys (`#eeeee6`, `#f5f4ec`) and the
  doc viewer (`#ecebe4`, `#cfcfc4`). The `:root` block itself holds the
  base palette.
- Raw px font size: 1 (`body { font-size: 15px }`, line 11).
- Ad-hoc spacing: 1 (`.sidebar nav { gap: 1px }`, line 45).
- Animating layout: 1 (toggle knob `transition: left .15s`, line 234).
