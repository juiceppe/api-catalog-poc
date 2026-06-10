# goose-org Catalogue

A small **Backstage-lite API catalogue + developer portal**. Teams register their
APIs, the catalogue scores each one for quality, and a CLI can browse, register, and
crawl repositories for catalogue files. It's a proof-of-concept — one JSON file for
storage, no auth, built to demo the idea end to end.

## Repo layout

Three Go modules and a Next.js app, tied together by `go.work`:

| Path        | What it is | Notes |
|-------------|------------|-------|
| `frontend/` | Next.js + Tailwind UI | Runs on **:3000**, talks to the backend over HTTP |
| `backend/`  | Go + Gin HTTP API | Runs on **:8080**, `{success, data, error}` envelope |
| `lib/`      | Shared Go module `catalog-lib` | Types, JSON store, scoring rules, spec + catalog-info parsing |
| `cli/`      | `goose` CLI (Cobra) | Browse/register/score/crawl; calls the backend on :8080 |
| `data/`     | `catalog.json` | The single source of truth — one JSON file, written atomically |

`lib/` holds all the real logic; the backend and CLI are thin transports over it.

## Architecture

Open `docs/architecture.excalidraw` (in [Excalidraw](https://excalidraw.com)) for the
diagram. In short:

```
Browser (frontend :3000) ─┐
                          ├──HTTP──▶  Gin backend (:8080) ──▶  data/catalog.json
goose CLI ────────────────┘
```

Both the browser and the CLI go through the same backend, so they share validation,
scoring, and error handling. The CLI's `crawl` command is the one exception — it reads
`catalog-info.yaml` files straight off disk and never touches the backend.

## How to run

### Option A — Docker (whole stack)

```bash
docker compose up --build
# UI  → http://localhost:3000
# API → http://localhost:8080
```

The backend container seeds itself with 4 sample APIs on first start.

### Option B — Manual (dev)

```bash
# 1. Backend (Go) — seeds 4 sample APIs
go build -o bin/api ./backend && ./bin/api --seed      # listens on :8080

# 2. Frontend (Next.js)
cd frontend && npm install && npm run dev               # http://localhost:3000

# 3. CLI (optional)
go build -o bin/goose ./cli                             # see docs/cli.md
```

## The scoring idea

Every API is scored against 10 weighted rules (total weight 15). Four of them depend on
an attached API spec, so a **spec-backed API reaches ~100/100** while a **hand-entered
one with no spec caps around ~53**. That gap is the whole point of the demo — it nudges
teams to attach real specs.

See **[docs/cli.md](./cli.md)** for the full `goose` command reference.
