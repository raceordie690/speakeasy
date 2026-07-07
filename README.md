# speakeasy

Loudspeaker enclosure CAD in the browser: model sealed and ported (bass-reflex)
boxes with Thiele/Small lumped-element simulation, save immutable design
variations, and compare them side by side before picking a final.

Go backend (all physics in `internal/physics` — pure, dependency-free), React +
TypeScript + ECharts frontend, PostgreSQL storage, session-cookie auth.

## Quickstart (development)

```bash
docker compose up -d db        # Postgres 16 on :5432
make dev                       # API on :8080 (migrates + seeds at startup)
cd web && npm install && npm run dev   # UI on :5173, proxies /api → :8080
```

## Production build

```bash
make build                     # vite build → embed → single binary at bin/speakeasy
# or the container:
docker compose --profile app up --build   # app on :8080
```

The production binary embeds the built SPA (`-tags embedweb`); it needs only
`DATABASE_URL` (and `SPEAKEASY_ENV=prod` for secure cookies).

### Claude design assistant (optional)

Set `ANTHROPIC_API_KEY` to enable the assistant features: datasheet
extraction (upload a driver PDF or paste a URL — Claude reads it and drafts
the Thiele/Small parameters with page citations for review) and a design
chat panel grounded in the live simulation. Without the key the endpoints
answer 503 and the UI hides the features.

## Tests

```bash
go test ./...                                   # physics tests always run
TEST_DATABASE_URL=postgres://speakeasy:speakeasy@localhost:5432/speakeasy_test?sslmode=disable \
  go test ./...                                 # + store/API integration tests
cd web && npx tsc --noEmit                      # frontend typecheck
```

The physics engine is verified against analytic Thiele/Small alignments
(Qtc = 0.707 sealed Butterworth, B4 vented) plus golden-curve regressions —
see `internal/physics/*_test.go`.

## Layout

| Path | What |
|---|---|
| `cmd/speakeasy` | server entrypoint (config, migrations, HTTP) |
| `internal/physics` | lumped-element simulation engine (pure Go) |
| `internal/store` | Postgres: sqlc queries + goose migrations |
| `internal/api` | REST handlers, sessions, simulate/compare |
| `internal/seed` | bundled driver library |
| `web/` | Vite + React + ECharts SPA |

## Roadmap

M1 box-design vertical slice ✓ → M2 transmission-line modeling + alignment
suggestions ✓ → M3 Claude-powered datasheet extraction & design assistant ✓
→ M4 crossover design (passive networks, FRD/ZMA import, summed response +
reverse null, amp-load check) ✓ → M5 room acoustics.
