# Local website audit and repair report

Date: 2026-09-22  
Target: `http://127.0.0.1:4174/`  
Scope: the separate local website in `apps/site/experience/`, using the 60-route sitemap. This is a frontend prototype; no identity, document, review, sharing, or administration service is connected.

## Iterations

| Pass | Adversarial finding | Repair | Verification |
| --- | --- | --- | --- |
| 1 | Parameterized pages only matched sample URLs; direct URLs with other document, gate, review, or share IDs displayed the not-found page. Breadcrumbs could repeat current pages. The stylesheet fetched a remote font. | Match route patterns, resolve breadcrumbs from actual URL segments, preserve URL parameters in local links, and use local system fonts. | Direct URL tests for six parameterized paths; route and breadcrumb tests. |
| 2 | `/review/gates` was misclassified as `/review/:reviewId`, producing a dead breadcrumb. Initial failing tests also left rendered pages mounted and obscured later assertions. | Reserve static prefixes of parameterized routes unless registered as pages. Clean up rendered test pages after each test. | Unknown-path tests and all-page link traversal pass. |
| 3 | The route logic was coupled to the component and generated React Fast Refresh lint warnings. | Move immutable route definitions and matching into `routeRegistry.ts`. | Lint passes without warnings; 60-page route tests pass. |
| 4 | Browser titles were identical for every page and keyboard users had no direct path to main content. | Set a route-specific title and add a focusable skip link. | Accessibility assertions, type check, lint, tests, and build pass. |
| 5 | Rebuild and direct-link regressions were still possible. | Include the local site's type check and build in the standard `npm run verify` gate; keep the separate local bundle outside the public production build. | Full site verification passes. Two successive local builds produced identical SHA-256 hashes for generated assets. Five representative direct URLs returned HTTP 200. |

## Final validation

- Site-map contract: 7 surfaces, 8 connections, 60 routes.
- `npm --prefix apps/site run verify`: passes; 31 tests across seven files, lint, both type checks, both builds.
- Local website tests: all 60 canonical pages render; their local links resolve; arbitrary IDs render without simulated protected content; pending backend items are not active links; unknown paths display the not-found view.
- Direct local requests tested: `/`, `/app/documents/private-123`, `/review/gates/gate-456/decision`, `/platform-admin/security`, `/share/private-token/document`.
- The local build uses immutable sitemap records and a frozen route registry. Rebuilding with unchanged source yields identical asset hashes. Generated assets are ignored by Git, and the same verification gate runs on future builds.

## Remaining scope limits

The local site intentionally shows planned page shells. Its backend actions remain pending because authentication, authorization, tenant data, review workflows, token validation, and API contracts are not connected. The Vite single-page fallback returns the HTML shell with HTTP 200 for unknown URLs; the application renders a not-found view after loading. A production server would need an appropriate fallback/404 policy when these routes are enabled. This audit did not claim browser-level accessibility certification or live backend security validation.
