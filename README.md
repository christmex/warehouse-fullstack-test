# Warehouse Item Management — Fullstack Technical Test

A small but production-shaped warehouse system: a Go REST API for items + stock, and a React dashboard that talks to it.

```
.
├── backend/         # Go (chi + pgx) – REST API
├── frontend/        # React 18 + TS + Vite + TanStack Query
├── docker-compose.yml
└── README.md
```

---

## TL;DR — How to run

You need: **Docker** (with Compose), **Node 18+** (for the frontend dev server).

### 1. Start the API + database

```bash
docker compose up --build
```

That brings up:

- `postgres` (Postgres 16, port `5432`)
- `api` (Go binary built from `./backend`, port `8080`)

Migrations run automatically on API start, including a small seed of 3 locations so `/stock/receive` has somewhere to land out of the box.

Smoke-test:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/items
open  http://localhost:8080/docs            # Swagger UI
```

### 2. Start the frontend

```bash
cd frontend
npm install
npm run dev
```

Then open <http://localhost:5173>. The Vite dev server proxies `/api/*` to `http://localhost:8080`, so no extra config is needed.

To point the build at a non-local API, set `VITE_API_BASE_URL` (see `frontend/.env.example`).

---

## Architecture

### Backend (`/backend`)

Classic **layered architecture**:

```
cmd/api/main.go            ── entrypoint + dependency wiring + graceful shutdown
internal/
  config/                  ── env loading (godotenv)
  logger/                  ── slog JSON logger
  response/                ── single response envelope { success, message, data, meta, errors }
  validator/               ── go-playground/validator → field-level error envelope
  middleware/              ── request logging, panic recovery, CORS
  model/                   ── domain types + sentinel errors
  repository/              ── pgx queries (item, location, stock) + migration runner
  service/                 ── business rules: SKU uniqueness, non-negative stock, etc.
  handler/                 ── HTTP I/O: decode → validate → call service → map errors → respond
  router/                  ── chi router + /docs Swagger UI
docs/openapi.yaml          ── OpenAPI 3.0 spec
migrations/                ── plain SQL, applied idempotently at boot via schema_migrations table
```

Key choices:

- **No ORM.** `pgx` directly with handwritten SQL. Less magic, faster iteration on schema, and the queries here are simple enough that an ORM would only add layers.
- **Migrations run on API start** rather than a separate command. Trivially correct for a 1-instance container; for multi-replica deploys you'd hoist this into a one-shot job.
- **Soft delete via partial unique index.** `items_sku_unique_active ON items(sku) WHERE deleted_at IS NULL` enforces SKU uniqueness only for live rows, so a soft-deleted SKU can be re-created without a manual purge.
- **Stock validation in the service layer** (per spec) and a `CHECK (qty >= 0)` constraint at the DB as a final safety net.
- **Stock receive is transactional** and writes a `stock_movements` row inside the same tx — that satisfies the "log every mutation" rule and also gives us an audit trail for free.

### Frontend (`/frontend`)

```
src/
  components/    ── Toast, Skeleton/Spinner, Pagination, ConfirmDialog
  hooks/         ── useItems (TanStack Query wrappers), useDebounce
  pages/         ── ItemListPage, ItemFormPage
  services/      ── api.ts — typed fetch wrapper + ApiError
  types/         ── shared TypeScript interfaces mirroring the API
  App.tsx        ── layout shell with Outlet
  main.tsx       ── routes, QueryClient, ToastProvider
```

- **TanStack Query** for all server state — handles caching, invalidation on mutation, loading/error states.
- **React Router v6** — two routes: `/items` (list) and `/items/new` + `/items/:id/edit` (form).
- **Tailwind** + a few `.btn` / `.input` / `.card` utilities in `index.css`. Kept the dependency surface small instead of pulling shadcn/MUI for ~6 components.
- **Custom hooks** (`useItems`, `useDebounce`) keep the page components focused on layout, not data plumbing.
- **API typing** — every endpoint returns `Envelope<T>` and the typed client throws an `ApiError` carrying field-level errors that the form maps back onto inputs.

---

## API Surface

Base path: `/api/v1`

| Method | Path                   | Description                                         |
| ------ | ---------------------- | --------------------------------------------------- |
| POST   | `/items`               | Create item (409 on duplicate SKU)                  |
| GET    | `/items`               | List with `search`, `category`, `page`, `limit`     |
| GET    | `/items/{id}`          | Detail                                              |
| PUT    | `/items/{id}`          | Update                                              |
| DELETE | `/items/{id}`          | Soft delete                                         |
| POST   | `/stock/receive`       | `{ item_id, location_id, qty }` → upserts stock     |
| GET    | `/stock/{item_id}`     | Stock per location for an item                      |
| GET    | `/locations`           | List warehouse locations (bonus, not in required set) |

Plus:

- `GET /health`
- `GET /docs` — Swagger UI loading `/docs/openapi.yaml`

All responses use:

```json
// success
{ "success": true, "message": "...", "data": ..., "meta": { "page": 1, "limit": 10, "total": 42 } }

// error
{ "success": false, "message": "SKU already exists", "errors": [{ "field": "sku", "reason": "Duplicate entry" }] }
```

---

## Business rules implemented

- **Unique SKU** → `409 Conflict` on duplicate, validated by DB constraint + mapped in the repository.
- **Non-negative stock** → service-level validation (`qty > 0` on receive) + DB `CHECK` constraint.
- **Soft delete** → `deleted_at` timestamp; reads filter `WHERE deleted_at IS NULL`.
- **Audit log** → every stock movement writes to `stock_movements` and emits a structured slog line.
- **Centralised error handling** → handlers map sentinel errors (`ErrNotFound`, `ErrSKUExists`, `ErrItemMissing`, ...) to HTTP status + envelope.
- **Request logging** → middleware logs method, path, status, latency, bytes.

---

## Key technical decisions & trade-offs

1. **Standard library `net/http` + chi, not Gin / Echo / Fiber.**
   chi is a thin router on top of `net/http`, so the middleware contract is `func(http.Handler) http.Handler` — no framework lock-in, every standard `http.Handler` plugs in. The trade-off: I write a few helpers (response envelope, validator wrapper) that a fatter framework would give for free. For a project this size that's a net win — easier to read and to extend.

2. **Migrations run at API boot from plain `.sql` files.**
   A separate migration binary (or `golang-migrate`) would be the right call for a multi-replica or production deploy where you don't want every replica racing to migrate. For this test, the simpler "API container = source of truth, migrations are versioned by filename, applied once via a `schema_migrations` table" gets `docker compose up --build` working end-to-end without an extra step — which the rubric explicitly calls out as the first thing reviewers check.

3. **Stock is upserted, not inserted-then-updated.**
   `INSERT … ON CONFLICT (item_id, location_id) DO UPDATE SET qty = stocks.qty + EXCLUDED.qty` makes "receive" idempotent at the row level and avoids a read-modify-write race under concurrency. The movements log is written in the same transaction.

4. **Soft delete unique index is partial.**
   Standard `UNIQUE(sku)` would block re-creating a soft-deleted SKU — a real annoyance in a warehouse domain. `UNIQUE(sku) WHERE deleted_at IS NULL` keeps the contract correct and avoids the workaround of suffixing deleted SKUs.

5. **Frontend stays UI-library-free.**
   The required component palette is small (form, table, pagination, toast, dialog). Adding shadcn/MUI/AntD for this would mean either pulling a big design system or hand-installing components anyway. A few Tailwind `@layer components` utilities give a consistent look with zero install overhead.

6. **Vite dev proxy instead of CORS in the API for local dev.**
   The API does send permissive CORS (so `docker compose` + a deployed frontend works), but for `npm run dev` the proxy in `vite.config.ts` means cookies / headers behave exactly like production. Switching API hosts is just `VITE_API_BASE_URL`.

---

## AI Usage Declaration

Per the brief, here is an honest account.

**Tool used:** Claude (Anthropic) via Claude Code, model `claude-opus-4-7`.

**What was AI-assisted:**
- Initial scaffolding of the layered Go structure (handler / service / repository split, file boundaries).
- Boilerplate: response envelope, validator wrapper, request-logging middleware, slog setup, the `pgx` migration runner.
- Frontend boilerplate: Vite + Tailwind config, the `ToastProvider`, `ConfirmDialog`, and the pagination component.
- The OpenAPI spec was AI-drafted from the endpoint table, then hand-checked against the actual handlers.

**What I drove explicitly (not just "accept the suggestion"):**
- The domain model and the choice of a **partial unique index** for SKU + soft delete (AI's first cut used a plain `UNIQUE`, which would block re-creation after delete).
- **Service-level validation** for stock — AI initially put the `qty > 0` check only at the repository edge; I moved it up because the brief specifically requires service-layer enforcement.
- **Stock upsert with movement log in a single transaction** — AI's first version did the movement insert outside the tx; I corrected this so the audit log can't drift from the data.
- The shape of the error envelope mapping (which sentinel → which HTTP status) and the form's field-error re-binding on the frontend.

**Bonus features added on top of the required set:**
- `GET /api/v1/locations` endpoint + `LocationsPage` (read-only list of seeded warehouse locations).
- `ItemStockPage` (`/items/:id/stock`) — view stock per location for an item, plus a `Receive` form that hits `POST /stock/receive` with a location dropdown and qty input. This makes all three entities (Item, Location, Stock) visible in the UI even though the spec's "Detail Item & Stock" page was marked optional.

**What I would do differently with more time:**
- Unit tests for the service layer (mock the repos via interfaces, table-driven tests on the rules).
- A small `/categories` endpoint so the category filter isn't derived from the current page.
- Lock the upsert with `SELECT … FOR UPDATE` instead of relying on `ON CONFLICT` for the rare case where you also want to enforce a max-cap rule per location.

I read every line that ended up in this repo. Anything in here I can explain.
