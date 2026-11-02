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

The UI will be available at `http://localhost:5173`. API requests to `/api/*` are proxied to the backend.

### Default credentials

A root admin account is seeded on first startup (see environment variables below). The root user is automatically assigned the `admin` role.

If `ROOT_USER_PASSWORD` is not set, the root account gets a random 20-character alphanumeric password, which is written to the log when the account is created. Find it in the startup logs and sign in with it. The password is not logged again after the account exists. There is no password-change endpoint yet. Set `ROOT_USER_PASSWORD` yourself to avoid this.

If the database connection or migrations fail, the server logs the error and exits with a non-zero status without starting.

## Environment variables

| Variable             | Default              | Description |
|----------------------|----------------------|-------------|
| `APP_ENV`            | `dev`                | Set to `production` to enable release mode and disable request logging |
| `LOG_LEVEL`          | `debug`              | Log level: `debug`, `info`, `warn`, or `error` |
| `POSTGRES_HOST`      | `db`                 | PostgreSQL host |
| `POSTGRES_PORT`      | `5432`               | PostgreSQL port |
| `POSTGRES_USER`      | `dev`                | PostgreSQL user |
| `POSTGRES_PASSWORD`  | `secret`             | PostgreSQL password |
| `POSTGRES_DB`        | `app`                | PostgreSQL database name |
| `POSTGRES_SSLMODE`   | `disable`            | PostgreSQL SSL mode: `disable`, `require`, `verify-ca`, or `verify-full` |
| `TRUSTED_PROXIES`    | *(empty)*            | Comma-separated IPs/CIDRs of reverse proxies whose `X-Forwarded-For` header is trusted. Leave empty unless the API sits behind a proxy, so clients cannot spoof their IP |
| `ROOT_USER_EMAIL`    | `admin@example.com`  | Email for the seeded root admin account |
| `ROOT_USER_PASSWORD` | *(generated)*        | Password for the seeded root admin account. If unset, a random 20-character password is generated and logged once when the root account is created |

## API

All endpoints except `/login` and `/healthcheck` require an `Authorization: Token <token>` header, obtained from the login response.

Access rules:

- **Admin only** (user must hold the `admin` role): creating users, all `/roles` endpoints, and assigning or removing a user's roles.
- **Self or admin**: updating a user (`PATCH /users/:userId`) and listing a user's roles (`GET /users/:userId/roles`).
- **Any authenticated user**: `/logout`.

Requests without permission get `403`. Missing or expired sessions get `401`.

Login is rate limited per client IP: 10 attempts per 5 minutes. The window starts at the first attempt and resets once it has passed. A successful login clears the IP's count. Over the limit, `/login` returns `429` with a `Retry-After` header. The limit is per process: counts are held in memory, so each API instance enforces its own limit (running N instances allows up to N times as many attempts), and all counts reset when the process restarts.

### Auth

| Method | Path      | Description         |
|--------|-----------|---------------------|
| `POST` | `/login`  | Log in, returns token and user |
| `POST` | `/logout` | Invalidate the current session |

### Users

| Method  | Path                        | Description             |
|---------|-----------------------------|-------------------------|
| `POST`  | `/users`                    | Create a user           |
| `PATCH` | `/users/:userId`            | Update email/display name |
| `GET`   | `/users/:userId/roles`      | List roles for a user   |
| `POST`  | `/users/:userId/roles`      | Assign a role to a user |
| `DELETE`| `/users/:userId/roles/:roleId` | Remove a role from a user |

### Roles

| Method  | Path             | Description      |
|---------|------------------|------------------|
| `GET`   | `/roles`         | List all roles   |
| `POST`  | `/roles`         | Create a role    |
| `PATCH` | `/roles/:roleId` | Update a role    |
| `DELETE`| `/roles/:roleId` | Delete a role    |

## Database migrations

Migration files live in `db/migrations/` and are named `NNN_description.sql`. They are applied automatically in lexicographic order on startup. Applied migrations are tracked in the `schema_migrations` table and will not be re-run.

## Production build

```bash
docker build --target final -t rest-template .
```
