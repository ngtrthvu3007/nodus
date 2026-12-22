# <img src="next-nodus/app/icon.svg" alt="" width="32" height="32"> Nodus

![Nodus: scattered markdown files become one linked tree of docs](next-nodus/public/nodus-new-version-hero.png)

**Nodus is a place to write linked technical docs.** You write in markdown with mermaid diagrams, link docs with `[[wiki-links]]`, see every backlink, and keep it all in one tree of folders and docs. No build step, no static-site setup. Product direction: [docs/BRD.md](docs/BRD.md).

> **Status (2026-12): getting ready for the first beta.** The backend (`go-nodus`) and the new frontend (`next-nodus`) cover the features below. Share, publish and OAuth sign-in are not built yet. `web-nodus` is the old frontend and only gets data-loss fixes until it is removed.

## Features

| Area | What you get |
| --- | --- |
| Writing | Markdown editor (CodeMirror) with live preview, mermaid, code highlighting per language (Shiki), sanitized HTML/SVG, an outline of the headings, light and dark themes |
| Linking | `[[wiki-links]]` to a doc or to a heading in it, autocomplete while typing, outgoing links and backlinks for every doc, links kept when docs move or get renamed |
| Organizing | Folders and docs nested up to 4 levels, drag to move or reorder, a description on each folder |
| Editing safely | Autosave, and a conflict dialog when the doc changed in another tab or by someone else |
| Finding | Search on titles and content, with the doc's path and a snippet |
| Tabs | Several docs open at once, reordered by drag, keyboard shortcuts, kept in sync across windows |
| Import and export | Import `.md` files as docs; export a doc, several docs or a folder as markdown (zip), or print a doc to PDF |
| Workspaces | Every account has a Personal workspace; create shared workspaces and add members by email |
| Accounts | Email and password, email verification, password reset by email (it also signs out every session) |
| Access tokens | Personal access tokens (`docs:read` or `docs:write`) for scripts and tools |

## Stack

| Part | Stack |
| --- | --- |
| Backend (`go-nodus`) | Go, Gin, GORM, Postgres 16, Atlas migrations |
| Frontend (`next-nodus`) | Next.js 16, antd v6, Tailwind v4, TanStack Query |
| Auth | Session cookie for the browser, personal access tokens (PAT) for tools. OAuth (Google, GitHub, GitLab) is planned |
| Email | SMTP with STARTTLS; without SMTP the emails are written to the API log |
| Old frontend (`web-nodus`) | Nuxt 4, Nuxt UI: maintenance only, to be removed |

Why this stack: [ADR-001](docs/adr/ADR-001-tech-stack.md). How auth works: [ADR-002](docs/adr/ADR-002-auth.md).

## Structure

```text
nodus/
├── docs/          # BRD, SPEC, FRD, ADR (Vietnamese)
├── go-nodus/      # Backend API and MCP server: see go-nodus/README.md
├── next-nodus/    # Frontend: see next-nodus/README.md
└── web-nodus/     # Old frontend
```

## Install

| Tool | Version | Used for |
| --- | --- | --- |
| [Go](https://go.dev/dl/) | 1.26+ | Backend (an older Go downloads the right toolchain automatically) |
| [Docker](https://docs.docker.com/get-docker/) | any recent | Postgres and migrations |
| `make` | any | Backend commands (built into macOS and Linux; on Windows use WSL) |
| [Node.js](https://nodejs.org/) + [pnpm](https://pnpm.io/installation) | Node 20+, pnpm 11 | `next-nodus` (`corepack enable` picks the pnpm version) |

No Go? The API also runs in Docker: see [go-nodus/README.md](go-nodus/README.md).

## Getting Started

### 1. Start the backend

```bash
cd go-nodus
cp .env.example .env
docker compose up -d     # Postgres
make migrate-up
make dev                 # http://localhost:8080, Swagger at /swagger/index.html
```

### 2. Start the frontend

```bash
cd next-nodus
cp .env.example .env.local
pnpm install
pnpm dev                 # http://localhost:4000
```

### 3. Create an account

Open <http://localhost:4000> and register. A new account must verify its email before it can use the app. Without SMTP settings, the verification link is printed in the API log: open it in the same browser.

To see the emails in an inbox instead, run a local SMTP server such as [Mailpit](https://mailpit.axllent.org/) and set `SMTP_HOST=localhost` and `SMTP_PORT=1025` in `go-nodus/.env`.

Use Chrome or Firefox for local development: Safari does not keep the `Secure` session cookie on `http://localhost`.

## Configuration

The API reads its settings from environment variables (`go-nodus/.env` in development). [go-nodus/.env.example](go-nodus/.env.example) lists them all with comments.

| Variable | Required | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | yes | Postgres connection string |
| `ALLOWED_ORIGIN` | yes | The frontend's origin, for example `https://app.example.com`. Emailed links point to it |
| `PORT` | no | API port, `8080` by default |
| `TRUSTED_PROXIES` | behind a proxy | IPs or CIDRs of the reverse proxies whose `X-Forwarded-For` is trusted. Without it every client looks like the proxy's IP to the rate limits |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | in production | The mail server (STARTTLS, port 587). With no `SMTP_HOST`, emails and their one-time links go to the log only |

The frontend needs `NEXT_PUBLIC_API_BASE`, the API's URL ([next-nodus/.env.example](next-nodus/.env.example)).

Before a public deployment, check that `SMTP_*` and `TRUSTED_PROXIES` are set.

## MCP server

`go-nodus/cmd/mcp` lets AI agents (Claude Code, Cursor…) read and write docs over MCP (stdio). Setup: [go-nodus/README.md](go-nodus/README.md#mcp-server); tools: [FRD-mcp](docs/frd/FRD-mcp.md).

The MCP server does not send a token yet, so it cannot call the API now that every route needs an account. Signing it in with a PAT is still to do.

## CI

GitHub Actions in [.github/workflows/](.github/workflows/) run on pull requests and pushes to `dev` and `main`, only for the folder that changed:

- `go-nodus.yml`: `gofmt`, `go vet`, `go build`, `go test`, and a check that `internal/apidocs/` matches the handler annotations (run `make swagger` if it fails).
- `go-nodus-migrate.yml`: only when schema files change (`migrations/`, `internal/db/`, `atlas.hcl`, `Makefile`): applies every migration to an empty Postgres, then checks that `make migrate-diff` finds nothing to generate.
- `next-nodus.yml`: `pnpm install --frozen-lockfile`, `pnpm lint`, `pnpm build` (includes the type check).

The git hooks in `.husky/` run the same checks before commit and push.

## Docs

- [docs/BRD.md](docs/BRD.md): product direction
- [docs/SPEC-v5.md](docs/SPEC-v5.md): current scope and the list of feature specs
- [docs/frd/](docs/frd/): one feature per file
- [docs/adr/](docs/adr/): architecture decisions
- [docs/backend-map.md](docs/backend-map.md): backend modules, routes and data
- [CLAUDE.md](CLAUDE.md): rules for AI coding agents
