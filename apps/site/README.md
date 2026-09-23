# Veridex public site

The public site serves Home, Plans, the site map, and the Web Graph. It also serves
60 navigable architecture previews under `/site-map/preview/<surface>/<index>`.
The previews describe planned routes and link to one another. They do not activate
their proposed product URLs, authentication boundaries, or backend operations.

The Web Graph opens on all 60 planned route previews. Blue links open working
preview pages. Amber backend dependencies have no URL until an approved,
verified user-facing destination is registered in
`src/data/backendDestinations.ts`. A missing backend must never be represented
as a working action.

## Local verification

```text
npm ci
npm run verify
docker build -t veridex-site:local .
```

The runtime image serves compiled assets as an unprivileged user on port 8080.
`/healthz` is the readiness and liveness endpoint. Production uses an immutable
registry digest; changing source alone does not update the running image.
