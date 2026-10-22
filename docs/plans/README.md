# Plans

The one folder for every new plan, phase or unit packet.

- File: `docs/plans/<plan-id-in-lower-case>.md`, written from
  `docs/templates/plan-and-closure-template-v6.md` under
  `docs/plan-and-phase-standard.md`.
- Its review records, closure record and other evidence go in
  `docs/evidence/<plan-name>/`, as before. This folder holds the plan only.
- A plan that is materially revised stays in the same file. Git history keeps
  earlier revisions, and the review record names the revision.
- Plans written before this folder existed stay where they are (`docs/`,
  `docs/governance/`, `docs/Engineering Documents/`). Do not move them: their
  links, hashes and validators point at those paths. A superseding plan is a new
  file here that links to the old one.
