Security and correctness gaps (fix before cloning)

1. No authorization checks. SessionCheck only confirms a valid session. Any logged-in user can POST /roles, DELETE /roles/:id, call POST /users/:id/roles to make themselves admin, or PATCH /users/:anyId. is_admin is stored and returned at login but never enforced. The template needs an RequireRole("admin") middleware, and ownership checks on /users/:userId.
2. Insecure default credentials. ROOT_USER_PASSWORD defaults to password, and docker-compose.yaml hardcodes the DB password. In production, the app should refuse to start without real values.
3. No login rate limiting. /login allows unlimited password guesses.
4. [x] Hardcoded sslmode=disable in db/db.go. Make it an env var.
5. Expired sessions are never cleaned up. Rows accumulate in sessions. A periodic delete or a cleanup at startup would fix it.
6. rand.Read error is ignored in db/session.go, which would produce a weak token if it ever failed.
7. Dockerfile runs the dev target as root and installs Air with curl | sh. It's fine for dev, but worth noting.

Broken or misleading setup

8. The README's dev proxy doesn't exist. It says /api/* is proxied to the backend, but vite.config.js has no server.proxy, and ui/src/utils/api.js calls /${url} with no /api prefix. Running npm run dev will not reach the API. Either add the proxy or fix the README.
9. No .dockerignore. COPY . . in the builder stage pulls in ui/node_modules, .git, dist/, and tmp/, which slows builds and can leak local files.
10. docker build --target final fails on a clean checkout. The prod stage embeds dist/, but nothing in the Dockerfile builds the UI. Only make build-image does that. The Dockerfile should have a Node stage that builds ui/.
11. make lint references golangci-lint, but no config is committed.
12. Port 8080 is hardcoded in main.go, so it isn't configurable.
13. No graceful shutdown, no DB pool settings, and main returns on errors instead of exiting non-zero.
14. Mixed logging. logger wraps slog, but db/db.go uses stdlib log, and gin's logs go to a different format. Errors are printf-style strings with no structured fields.

Missing for a "good template"

- Tests. There are none, in Go or the UI. At least add handler tests with a test DB and a Vitest setup.
- CI. There's no .github/workflows. A basic workflow would run go vet, go test, npm run build, and a Docker build.
- Lint and format. No ESLint or Prettier on the UI, no .editorconfig, and no .nvmrc.
- Auth flows. No GET /me (the UI uses localStorage for the user object), no password change, no password reset, no logout-everywhere.
- Frontend session expiry. The router only checks whether a token exists locally. A 401 from the API (after the 15-minute timeout) doesn't redirect to login, so the UI can sit in a broken state.
- Health check in Docker. /healthcheck exists but isn't wired into the Dockerfile or compose file.
- Pinned base images. alpine:latest is unpinned.
- Redundant schema. users.is_admin and the admin role both express the same thing. Pick one.
- .env handling. .env.example exists, but nothing loads .env automatically, and compose doesn't reference it.
- A LICENSE file and a clearer README on what's meant to be customized versus kept.

Suggested order

1. Authorization middleware and ownership checks (item 1).
2. Fix the dev proxy and the Docker build path (items 7 and 8).
3. Remove insecure defaults and make the production config explicit (items 2, 4, 10).
4. Add tests, CI, and lint config.

I can start on any of these. Items 1, 7, and 8 are the most concrete, and I'd suggest doing them first. Tell me which ones you want and I'll make the changes.
