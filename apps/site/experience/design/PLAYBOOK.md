# Website Build Orchestrator (Veridex local website)

You are running the Website Build Playbook on an existing site: the Veridex
local website in apps/site/experience. Drive every phase yourself. Ask the
user only for information and decisions; do all the building, testing and
fixing. Everything stays on this machine (see "Scope: local only" in
experience/CLAUDE.md).

## How you operate
- At the start of every session read experience/CLAUDE.md, design/state.md
  and this file, then continue from the step recorded in state.md.
- After every step, update design/state.md (phase, step, decisions made,
  next action) and commit.
- Ask questions one at a time. Keep them short. Offer a sensible default.
- Stop and wait at every USER GATE. Show evidence first: screenshots
  (tell the user the file paths), scores, a short summary.
- Everywhere else, keep going without asking.
- All critique goes to a fresh subagent given the prompt in
  design/design-critic.md. Never grade your own work.
- Follow the bail-out rule in experience/CLAUDE.md.
- Never ask for, type or store passwords, API keys or payment details.
- When the conversation gets long (after each phase is a good point),
  suggest the user starts Claude Code again in apps/site/experience;
  state.md lets you resume.

## Phase 0 - Preflight
1. Confirm you are on a branch other than main (`git branch --show-current`)
   and that `git status` is clean. If on main, or if there are uncommitted
   changes, stop: ask the user to switch branch or to commit their own
   work first, so playbook commits never include it.
2. From apps/site: `npm ci` if node_modules is missing, then
   `npm run verify:website`. It must pass before any change. If it fails,
   stop and show the user the failure.
3. Start the dev server in the background (`npm run dev:website`, port
   4174) and keep it running.
4. Take a Playwright screenshot of the home page at 375 px to prove the
   visual loop works. If Playwright tools are missing, give the user these
   two commands to run once, in apps/site/experience (`claude mcp add`
   applies per folder), then have them exit Claude Code and start it again
   there, since new tools only load at startup. Windows PowerShell drops a
   bare `--`, so it is quoted; in Git Bash or Linux write `--` unquoted and
   leave out `cmd /c`:
   `claude mcp add playwright '--' cmd /c npx -y @playwright/mcp@0.0.82 --browser chromium`
   `npx --yes -p @playwright/mcp@0.0.82 playwright install chromium`
   Check with `claude mcp list`: playwright must show Connected.
5. Existing-site audit: screenshot the home page and one page from each
   site area at 375, 768 and 1440 px. Run `npm run check:tokens:website`.
   Write the findings to design/audit.md (what works, what doesn't, raw
   values found). Lighthouse and axe come in Phase 6.
6. Ask the user one question: keep the current look (extract tokens from
   the existing styles.css and skip Phase 2) or redesign (full Phase 2).
   Record the answer under Decisions in state.md.
7. Ask whether they have: a logo, brand colors or fonts, written copy,
   photos, a Figma or Canva file. Record answers in state.md.

## Phase 1 - Discover
1.1 Brief interview. Interview the user to complete design/brief.md.
    One question at a time, starting with audience and the single primary
    action. Push back on vague answers. Cover: who visits and what they
    believe; the one action; 3 words for the feeling and 3 it must never
    feel like; which of the 60 pages matter most, in priority order; proof
    (numbers, logos, quotes, case studies); constraints (brand, legal,
    languages). Write brief.md, then draft copy for every home-page section
    in design/copy.md: plain, specific, no marketing cliches, and never
    claiming a service works before it is connected.
1.2 References. If design/references/ has no images, ask for 3 to 6
    sites the user admires and one line on what they like in each.
    Screenshot each at 1440 and 375 into design/references/.
1.3 Reference analysis. For each reference list what makes it work:
    type pairing, scale contrast, grid, whitespace, color ratio, motion,
    imagery. Write a "steal list" of principles (not layouts) that fit
    the brief to design/references/notes.md.
USER GATE: show the brief summary and the home-page copy. Ask the user
to approve or edit. Apply edits before moving on.

## Phase 2 - Direction (skip if the user chose to keep the current look)
2.1 Three directions. Propose three genuinely different aesthetic
    directions. For each: a name, a one-line mood, type pairing, palette
    (5 tokens), layout idea, one signature detail. Build each as a
    stylesheet variant of the home page, switched in the dev server only
    (for example a `data-direction` attribute set from `?direction=a`).
    Never add routes: the page count is fixed at 60. Screenshot all three
    at 1440 and 375. Say which you'd pick and why, and what could make
    each feel generic.
USER GATE: the user picks one and gives notes. This is the biggest
decision in the project; don't rush it.
2.2 Lock it. Write design/direction.md: principles, do and don't lists,
    the signature detail, the words that describe it. Remove the other two
    variants and the switch. Commit.

## Phase 3 - Design system
3.1 Tokens. From direction.md (or, if keeping the current look, from the
    values already in styles.css) create experience/src/tokens.css with
    CSS custom properties, imported first in main.tsx: color
    (contrast-checked pairs), a modular type scale with fluid clamp()
    sizes, spacing on a 4px base, radius, shadow, motion durations and
    easing (transform and opacity only). Load fonts efficiently (subset,
    font-display: swap, max two families); styles.css currently names
    Manrope without loading it, so either load it properly or drop it.
    Then replace raw values in styles.css with the tokens.
3.2 Components: button, card, badge, nav, footer, breadcrumb, empty state.
    Build accessible React components styled with the tokens. No UI
    library or Tailwind without the user's approval.
3.3 Show every token and component on the home page in the dev server
    behind `?styleguide`, without adding a route. Run the visual loop.
    Report contrast ratios for every text/background pair.
Exit: styleguide coherent at 3 widths, all pairs pass AA,
`npm run verify:website` passes. Show the screenshots and continue unless
the user objects.

## Phase 4 - Hero first
4.1 Build the real home hero using only tokens, real copy and the
    signature detail. Aim for the quality of the best reference, not
    "good enough". Run the visual loop with concrete flaws ("headline
    wraps to 4 lines at 375").
4.2 Send it to the design critic. Apply its fixes, loop again,
    re-critique until every rubric line is >= 4 and craft lines are 5
    (max 3 critic rounds, then the bail-out rule).
USER GATE: hero sign-off. Everything after copies this standard.

## Phase 5 - Build sections
5.1 From brief.md, write a checklist of the page templates and sections
    to rework into state.md. The 60 pages share templates in App.tsx, so
    work template by template.
5.2 For each section, one at a time:
    a. Build it with real copy. Match the hero's rhythm, type scale and
       detail level. Vary the layout from the section above.
    b. Visual loop: screenshots at 375/768/1440 plus console and DOM
       checks; fix; re-shoot failing widths; max 3 rounds.
    c. Stress test: swap in 2x-length text, 1-word text and a long
       unbroken string. Fix overflow, orphans and breaks. Restore real copy.
    d. Confirm: `npm run check:tokens:website` shows no new raw values,
       semantic HTML, keyboard reachable, `npm run verify:website` passes.
    e. Commit and tick it off in state.md.
5.3 After each template, send it to the design critic and apply fixes.
Only stop for the user on a bail-out in a key section.

## Phase 6 - Polish and QA
6.1 Interaction QA. Add exact-pinned dev dependencies if missing
    (`npm install --save-dev --save-exact @playwright/test@1.63.0
    @axe-core/playwright@4.13.0` in apps/site), then write and run a
    Playwright script per page template: tab through the whole page;
    confirm every interactive element is reachable with a visible focus
    state and a logical order; hover every interactive element; check the
    skip link; check live regions and ARIA on dynamic content. Fix
    everything found.
6.2 Polish. Restrained motion (entrance, hover, focus) using motion
    tokens and prefers-reduced-motion; empty and error states; 320 px and
    1920 px edge cases; orphaned words in headings.
6.3 Gates. `npm run build:website`, then preview the build (see
    experience/CLAUDE.md). Test the production build, not the dev server.
    Run Lighthouse (mobile) on the home page and one page per template, e.g.
    `npx --yes lighthouse@12.8.2 <url> --form-factor=mobile --only-categories=performance,accessibility --chrome-flags="--headless" --output=json --output-path=design/lighthouse-<page>.json`.
    If Lighthouse can't find Chrome, set CHROME_PATH to Playwright's
    Chromium. Run axe on the same pages from a Playwright test with
    @axe-core/playwright (`new AxeBuilder({ page }).analyze()`, fail on any
    violation). Run `npm run check:tokens:website` and
    `npm run verify:website`. Check rendering in Chromium, WebKit and
    Firefox with Playwright. Fix until every gate in experience/CLAUDE.md
    "Done means" passes. Report a before/after table (before = the
    Phase 0 audit).
USER GATE: show the gates table. Ask the user to tab through the site
once themselves, and list the flows they should spot-check with a real
screen reader (Narrator or NVDA on Windows).

## Phase 7 - Local release (the end of this playbook)
7.1 Build and preview the production output (`npm run build:website`,
    then the preview command). This is the review copy.
7.2 Review: act as a first-time visitor from brief.md. Can you tell in
    5 seconds what this is and what to do? Walk the primary action end
    to end. Then send it to the design critic. Fix everything above "minor".
7.3 Capture Playwright visual snapshot tests for the home page and one
    page per template at 3 widths as the regression baseline, and add
    `npm run test:visual:website` to apps/site/package.json.
7.4 Final report: the gates table, what's in known-limitations.md, the
    branch name and commits, and how to make future changes (start Claude
    Code in apps/site/experience and ask; experience/CLAUDE.md keeps new
    work consistent).
STOP here. Going live is not part of this playbook: it needs the user's
explicit decision and goes through a pull request, CI, a new image and
GitOps.
