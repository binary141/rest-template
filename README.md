# rest-template

A full-stack web application template using a Go REST API backend and a Vue 3 frontend.

## Stack

| Layer    | Technology |
|----------|------------|
| Backend  | Go, Gin, sqlx |
| Database | PostgreSQL 17 |
| Frontend | Vue 3, Vite, Pinia, Vue Router |
| Dev      | Docker Compose, Air (live reload) |

## Project structure

```
.
├── db/                 # Database connection, migrations, and data layer
│   └── migrations/     # SQL migration files (applied in order on startup)
├── middleware/         # Gin middleware (session auth)
├── roles/              # Role management HTTP handlers
├── users/              # User management HTTP handlers
├── ui/                 # Vue 3 frontend
│   └── src/
│       ├── stores/     # Pinia stores (auth state)
│       ├── router/     # Vue Router (route definitions + auth guard)
│       ├── utils/      # Fetch wrapper (api.js)
│       └── views/      # Page components
└── main.go             # Entry point, route registration
```

## Getting started

### Development

Start the API and database with live reload:

```bash
make up-d
```

The API will be available at `http://localhost:8080`. Air watches for Go file changes and restarts automatically.

Start the frontend dev server:

```bash
cd ui && npm install && npm run dev
```

The UI will be available at `http://localhost:5173`. The dev server proxies `/api/*` to the backend at `http://localhost:8080`. Set `API_PROXY_TARGET` to point it somewhere else.

### Default credentials

A root admin account is seeded on first startup (see environment variables below). The root user is automatically assigned the `admin` role.

If `ROOT_USER_PASSWORD` is not set, the root account gets a random 20-character alphanumeric password, which is written to the log when the account is created. Find it in the startup logs and sign in with it. The password is not logged again after the account exists. There is no password-change endpoint yet. Set `ROOT_USER_PASSWORD` yourself to avoid this.

If the database connection or migrations fail, the server logs the error and exits with a non-zero status without starting.

## Environment variables

| Variable             | Default              | Description |
|----------------------|----------------------|-------------|
| `APP_ENV`            | `dev`                | Set to `production` to serve the embedded UI and turn off per-request logging. Set to `debug` to log all 4xx errors as warnings |
| `LOG_LEVEL`          | `debug`              | Log level: `debug`, `info`, `warn`, or `error` |
| `PORT`               | `8080`               | Port the API listens on |
| `POSTGRES_HOST`      | `db`                 | PostgreSQL host |
| `POSTGRES_PORT`      | `5432`               | PostgreSQL port |
| `POSTGRES_USER`      | `dev`                | PostgreSQL user |
| `POSTGRES_PASSWORD`  | `secret`             | PostgreSQL password |
| `POSTGRES_DB`        | `app`                | PostgreSQL database name |
| `POSTGRES_SSLMODE`   | `disable`            | PostgreSQL SSL mode: `disable`, `require`, `verify-ca`, or `verify-full` |
| `DB_MAX_OPEN_CONNS`  | `25`                 | Maximum open database connections per API instance. Must be at least 1 |
| `DB_MAX_IDLE_CONNS`  | `5`                  | Maximum idle database connections kept per API instance. Must be 0 or more |
| `DB_CONN_MAX_LIFETIME` | `30m`              | Maximum time a database connection may be reused, as a Go duration such as `30m` or `1h`. `0` means no limit |
| `TRUSTED_PROXIES`    | *(empty)*            | Comma-separated IPs/CIDRs of reverse proxies whose `X-Forwarded-For` header is trusted. Leave empty unless the API sits behind a proxy, so clients cannot spoof their IP |
| `ROOT_USER_EMAIL`    | `admin@example.com`  | Email for the seeded root admin account |
| `ROOT_USER_PASSWORD` | *(generated)*        | Password for the seeded root admin account. If unset, a random 20-character password is generated and logged once when the root account is created |

## API

All API endpoints are served under `/api` and, except `/api/login`, require an `Authorization: Token <token>` header, obtained from the login response.

Access rules:

- **Admin only** (user must hold the `admin` role): creating users, all `/api/roles` endpoints, and assigning or removing a user's roles.
- **Self or admin**: updating a user (`PATCH /api/users/:userId`) and listing a user's roles (`GET /api/users/:userId/roles`).
- **Any authenticated user**: `/api/me`, `/api/me/password`, `/api/logout`, and `/api/logout/all`.
- **Public**: `/api/login`. `/healthcheck` (outside `/api`) is also public.

Requests without permission get `403`. Missing or expired sessions get `401`.

Other status codes: a malformed request or failed validation gets `400`. A request body over 1 MiB gets `400`. A duplicate email or role name gets `409`. A user or role that does not exist gets `404`, except that a role ID in a request body that does not exist gets `422`. Unexpected server failures get `500`.

Login is rate limited per client IP: 10 attempts per 5 minutes. The window starts at the first attempt and resets once it has passed. A successful login clears the IP's count. Over the limit, `/api/login` returns `429` with a `Retry-After` header. The limit is per process: counts are held in memory, so each API instance enforces its own limit (running N instances allows up to N times as many attempts), and all counts reset when the process restarts.

### Auth

| Method | Path      | Description         |
|--------|-----------|---------------------|
| `POST` | `/api/login`  | Log in, returns token and user |
| `POST` | `/api/logout` | Invalidate the current session |
| `POST` | `/api/logout/all` | Invalidate every session for the user, including the current one |
| `GET`  | `/api/me`     | Current user and their roles |
| `POST` | `/api/me/password` | Change password. Body: `{"currentPassword", "newPassword"}`. Signs out all other sessions. Returns `403` if the current password is wrong |

New passwords must be at least 8 characters and at most 72 bytes. The 72-byte limit comes from bcrypt, which cannot hash longer input.

### Users

| Method  | Path                        | Description             |
|---------|-----------------------------|-------------------------|
| `POST`  | `/api/users`                | Create a user (admin only; sign-up is admin-created) |
| `PATCH` | `/api/users/:userId`        | Update email/display name (own account, or any user if admin) |
| `GET`   | `/api/users/:userId/roles`      | List roles for a user   |
| `POST`  | `/api/users/:userId/roles`      | Assign a role to a user |
| `DELETE`| `/api/users/:userId/roles/:roleId` | Remove a role from a user |

### Roles

| Method  | Path             | Description      |
|---------|------------------|------------------|
| `GET`   | `/api/roles`         | List all roles   |
| `POST`  | `/api/roles`         | Create a role    |
| `PATCH` | `/api/roles/:roleId` | Update a role    |
| `DELETE`| `/api/roles/:roleId` | Delete a role    |

## Database migrations

Migration files live in `db/migrations/` and are named `NNN_description.sql`. They are applied automatically in lexicographic order on startup. Applied migrations are tracked in the `schema_migrations` table and will not be re-run.

## Logging

Logs are JSON lines on stdout with a level, a timestamp, and a message, for example:

```json
{"time":"2026-11-02T00:26:04Z","level":"INFO","msg":"request: POST /api/login 200 41ms from 172.18.0.1"}
```

Requests are logged unless `APP_ENV=production`. Failed requests are logged as errors for 5xx responses. With `APP_ENV=debug`, 4xx responses are logged as warnings too.

## Shutdown

The server handles SIGINT and SIGTERM by stopping new connections and waiting up to 10 seconds for in-flight requests to finish. It then closes the database and exits.

## Linting

```bash
make lint
```

No golangci-lint config is committed, so the Makefile target runs golangci-lint's default linters. The target uses `golangci-lint` on your `PATH`.

Frontend lint and formatting, run from `ui/`:

```bash
npm run lint          # ESLint (Vue 3 + JS rules)
npm run lint:fix      # apply auto-fixable ESLint problems
npm run format        # Prettier: rewrite files
npm run format:check  # Prettier: fail if any file needs formatting
```

ESLint config is in `ui/eslint.config.js` and Prettier settings are in `ui/.prettierrc.json`. Editor settings shared across the repo (indentation, line endings, final newline) are in `.editorconfig`. The UI expects Node 22 (`ui/.nvmrc`), which matches the Docker build.

## Production build

```bash
docker build --target final -t rest-template .
```

The image builds the UI in a Node stage and embeds it in the Go binary, so no local `npm` or `make build-ui` step is needed. `.dockerignore` keeps `.git`, `node_modules`, build output, and `.env` files out of the build context.
