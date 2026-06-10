# `goose` CLI — Commands

The `goose` CLI talks to the backend HTTP API at `http://localhost:8080` by default,
so **start the backend first** — except `crawl`, which reads the filesystem and needs
no backend.

## Setup

```bash
cd <repo-root>

# Build both binaries
go build -o bin/api ./backend
go build -o bin/goose ./cli

# Start the backend, seeded with 4 sample APIs (listens on :8080)
./bin/api --seed &
#   or keep the real data file clean with a throwaway one:
#   ./bin/api --data /tmp/demo.json --seed &
```

> Prefer not to build? Replace `./bin/goose` with `go run ./cli` in any command.

## list — show the catalogue

```bash
./bin/goose list
```

## create — register an API

### From a spec file (type inferred, scores ~100)

```bash
./bin/goose create --name books-api --owner team-x \
  --data-type internal --env development --lifecycle experimental \
  --description "demo books api" --spec-file frontend/samples/books-api.yaml
```

`--spec-file` is parsed, attached, and **drives `--type`** — so you don't pass `--type`.

### Without a spec file (all fields by hand, scores ~53)

`--type` is required here because there's no spec to infer it from:

```bash
./bin/goose create \
  --name payments-api \
  --type openapi \
  --owner team-payments \
  --data-type internal \
  --env production \
  --lifecycle live \
  --description "Handles checkout and refunds"
```

> **Why the lower score?** Four of the ten scoring rules (has-spec, spec-has-title,
> spec-has-version, spec-has-endpoints) are worth 7 of the 15 total weight. A no-spec
> API caps around **53/100**; a spec-backed one reaches ~100. That contrast is the demo.

### Valid enum values

| Flag | Values |
|---|---|
| `--type` | `openapi` · `graphql` · `grpc` · `asyncapi` |
| `--data-type` | `public` · `internal` · `restricted` · `secret` |
| `--env` | `development` · `staging` · `production` |
| `--lifecycle` | `experimental` · `beta` · `live` · `deprecated` |
| `--name` | kebab-case, `^[a-z][a-z0-9-]*[a-z0-9]$`, min 2 chars |

Re-running `create` with the same name + owner + env returns a friendly
**"already exists"** error (the backend rejects the duplicate with `409`).

## score — quality breakdown, rule by rule

```bash
ID=$(./bin/goose list | grep books-api | awk '{print $1}')
./bin/goose score "$ID"
```

## catalog-info — emit Backstage `catalog-info.yaml`

```bash
./bin/goose catalog-info "$ID"
```

## delete — remove an API

```bash
./bin/goose delete "$ID"
```

Deleting an unknown id returns a friendly **"no API with id ..."** error (`404`).

## crawl — score repos on disk (offline, no backend needed)

Walks a directory for files named `catalog-info.yaml`, parses and scores each, and
prints them **worst-first**:

```bash
./bin/goose crawl data/samples
```

The `data/samples/` fixtures are deliberately spread (~20 / 47 / 53) to show the
scoring gradient.

## help

```bash
./bin/goose --help
./bin/goose create --help
```

## Full demo sequence

```bash
cd <repo-root>
go build -o bin/api ./backend && go build -o bin/goose ./cli
./bin/api --data /tmp/demo.json --seed &        # backend on :8080
sleep 1

./bin/goose list                                # 1. seeded catalogue
./bin/goose create --name books-api --owner team-x \
  --data-type internal --env development --lifecycle experimental \
  --description "demo books api" --spec-file frontend/samples/books-api.yaml   # 2. spec-backed (~100)
./bin/goose create --name payments-api --type openapi --owner team-payments \
  --data-type internal --env production --lifecycle live \
  --description "Handles checkout and refunds"   # 3. no-spec (~53)

ID=$(./bin/goose list | grep books-api | awk '{print $1}')
./bin/goose score "$ID"                          # 4. rules table, 100/100
./bin/goose catalog-info "$ID"                   # 5. Backstage YAML
./bin/goose delete "$ID"                          # 6. remove it
./bin/goose crawl data/samples                   # 7. crawl, worst-first (offline)

kill %1                                           # stop the backend
```
