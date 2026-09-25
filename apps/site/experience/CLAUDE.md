# Veridex local website (apps/site/experience): Website Build Playbook rules

The repository contract (`.claude/CLAUDE.md`) takes precedence. This file only
adds UI rules for this app and never weakens that contract.

## Scope: local only
This website is built, tested and reviewed on the user's machine. Nothing
here is deployed. Never push, open a pull request, build an image or touch
`gitops/` or `kubernetes/` unless the user asks. Going live is a separate
decision (pull request, CI, new image, GitOps), outside this playbook.

## Stack (verified in apps/site/package.json and experience/vite.config.ts)
React 19, React Router 7, Vite 6, TypeScript, plain CSS (no Tailwind).
Run every command from `apps/site`:
- Dev server: `npm run dev:website` on http://127.0.0.1:4174
- Production build: `npm run build:website`, output in `experience/dist/`
- Preview the build: `npx vite preview --config experience/vite.config.ts` (port 4174)
- Tests and checks: `npm run verify:website` (typecheck, lint, tests, build)
- Raw design values: `npm run check:tokens:website`

## Invariants (enforced by experience/src/website.test.tsx; keep them green)
This list was written from main on 2026-09-25. The test file is the source
of truth: if it disagrees with this list (the user may be changing it), stop
and ask the user which is intended. Never edit the user's tests or work in
progress to make this list true.
- Exactly the 60 planned pages from `routeRegistry.ts`, each with its own URL.
  Never add routes for mockups or experiments.
- Pages only link to registered local pages. No external links.
- A missing backend is never shown as a working action; pending dependencies
  stay unlinked. Sample account, tenant, document or service data is
  allowed only when clearly labelled: every screen that shows it carries a
  visible "Sample data" label (tested for data from src/mock.ts).
- Page titles read `<label> · Veridex <area name>` (e.g. "Documents ·
  Veridex Workspace"); the skip link and `main#main` stay.
- `../../src/data/*` belongs to the public site (apps/site/src). Read it, but
  change it only with the user's approval, and then `npm run verify` must pass.

## Read before any UI work
- design/brief.md, design/copy.md, design/direction.md
- design/references/notes.md (study the principles, never copy a layout)
- design/state.md (where we are) and design/PLAYBOOK.md (how we work)

## Rules
- Use tokens only: CSS custom properties in `experience/src/tokens.css`. No raw
  hex, px font sizes or ad-hoc spacing anywhere else.
- Mobile first. Check 375, 768 and 1440 px widths.
- Semantic HTML, visible focus states, WCAG 2.2 AA contrast.
- Real copy from design/copy.md. No lorem ipsum, no stock "Unlock your potential" lines.
- Animate only transform and opacity. Never animate width, height,
  margin, padding or top/left. Respect prefers-reduced-motion.
- Avoid: purple-blue gradients, glassmorphism by default, emoji icons,
  identical three-card rows, centered-everything layouts.
- No new runtime dependency without the user's approval. Dev dependencies
  for testing (Playwright, axe) may be added with exact versions.

## Visual loop (mandatory)
After every section: screenshot at 375/768/1440 with Playwright and
check the console and DOM. List 3 concrete flaws, fix them. In later
rounds, re-screenshot only the widths that failed. Max 3 rounds.
Save screenshots to design/screenshots/ (ignored by Git, local evidence).

## Commits
Work on a branch, never on main. Commit after every step that passes
`npm run verify:website`, so there is always a last good state to revert
to. Message format: "site(experience): phase N: what passed". Do not push.

## Bail-out (3 failed rounds)
1. Revert to the last good commit.
2. Hero or key sections: stop and ask the user.
   Other sections: simplify the layout, keeping direction.md intact.
3. Log what failed and why in design/known-limitations.md.
4. Move on.

## Done means
`npm run verify:website` passes; Lighthouse >= 95 performance, 100
accessibility; axe: 0 violations; no console errors; full keyboard access;
`npm run check:tokens:website` passes; design-critic scores >= 4 on every
rubric line.
