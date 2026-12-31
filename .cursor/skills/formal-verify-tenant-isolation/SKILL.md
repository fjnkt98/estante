---
name: formal-verify-tenant-isolation
description: "Formally check that the API database role cannot read or write another tenant's products or outbox rows. Use when changing WithTenant, RLS policies, catalog Get/List, search Search, outbox listing, or the estante Postgres role."
---

# Formal verification: API tenant isolation

A merchant must never see or write another merchant's catalog. `GetProduct`, `ListProducts`, and `SearchProducts` do not filter by `tenant_id` in SQL. Isolation depends on `postgres.DB.WithTenant` setting `app.tenant_id` for one transaction, and on FORCE ROW LEVEL SECURITY for `products` and `outbox`.

**Property.** An API-role (`estante`) read or write of `products` or `outbox` never returns or mutates a row whose `tenant_id` is not the tenant of that request. After `WithTenant` returns, the pooled connection carries no `app.tenant_id`.

**Harm.** A break leaks or alters another tenant's products or unpublished catalog events.

This check covers the model and a bounded run of the real code. A pass is not a proof of the whole service.

## When a change touches this check

Rerun this skill when a diff touches any of:

- `backend/internal/platform/postgres/postgres.go` (`WithTenant`, `Queries`)
- `backend/db/migrations/20261230000001_init.sql` (RLS, policies, grants)
- `backend/db/init/01-roles.sql` (`estante` vs `estante_worker` / `BYPASSRLS`)
- `backend/db/queries/catalog.sql` (`GetProduct`, `ListProducts`, `SearchProducts`, `InsertProduct`, `InsertOutbox`, `ListUnpublishedOutbox`)
- `backend/internal/repository/catalog/postgres.go`
- `backend/internal/repository/search/postgres.go`
- `backend/internal/repository/outbox/postgres.go`

Worker traffic uses `estante_worker` with `BYPASSRLS` and is out of scope.

## Coverage record

Last confirmed to describe the code at commit `de69d3ade89b3ba7e6589bb323225e4d775da793`.

Covered functions and statements:

- `(*postgres.DB).WithTenant` — begin, `set_config('app.tenant_id', $1, true)`, callback, commit
- RLS policies `products_tenant_isolation` and `outbox_tenant_isolation`
- `FORCE ROW LEVEL SECURITY` on `products` and `outbox`
- `catalog.Products.Get`, `List`, `SaveCreated`
- `search.Products.Search`
- sqlc queries named above

Move the sync commit forward only after you confirm that the TLA+ model and the Go harness still describe the code at the new commit.

## Bounds and assumptions

- Two tenants, two products, two requests, one pooled connection in the TLA+ model.
- The Go harness uses the real API role, a pool of one connection for the leak check, and two tenants with their own products and outbox rows. It also runs 20 concurrent list pairs.
- Postgres must be up at `localhost:5432` with the local `estante` / `postgres` credentials from `mise.toml`. The harness fails if Postgres is down. A skip is not a pass.
- Auth, gateway tenant pins, and OpenSearch are not checked here.
- `tenants`, `api_keys`, and other control-plane tables have no RLS. That is intentional and out of scope.

No SMT verifier runs on this Go and SQL. The TLA+ model checks request order on `WithTenant`. The Go harness checks the real policy and queries.

## Run

1. Start local Postgres if it is not already up (`mise run up` when Docker is available, or a local Postgres with the same roles and migration).
2. From the repo root, run the real-code harness:

```bash
mise run formal-verify-tenant-isolation
```

3. Copy `TenantIsolation.tla`, `TenantIsolation.cfg`, and `view.js` from this skill directory into a scratch folder outside the repo. Check the model with `/statechart` on that `.tla` file, passing the copied config and view. Read every `/statechart` result. A pass draws how a request takes the connection, sets the tenant, reads, and returns the connection. A failure is a shortest path in those words.

Both the harness and `/statechart` must pass.

## Bug or modeling error

- Harness failure on current product code is a bug. Report the failing subtest and the tenant or product IDs. Do not weaken the assertions.
- `/statechart` failure: replay the path against `WithTenant` and the RLS policy. If the code cannot take that path, the model is wrong. If the code can take it, it is a bug.
- If `WithTenant` gained or lost a step, or a catalog query stopped calling `WithTenant`, the verification no longer describes the code. Update the model and harness from the code, then rerun. Do not edit the model just to make TLC pass.

## Update after an intended change

1. Read the covered files at the new commit.
2. Change `TenantIsolation.tla` so each action is still one step in `WithTenant` or one RLS-visible query.
3. Change the Go harness so it still calls the real repository methods and sqlc queries.
4. Rerun this skill, including the broken-variant check below if you changed the property.
5. Set the sync commit to the commit you just confirmed.

To show the check can still fail, copy the spec to a scratch folder, replace `Visible` with `Products` (RLS removed), and run `/statechart` on that copy. `NoCrossTenantRead` must break. Separately, a scratch edit that sets `set_config`'s third argument to `false` must make `mise run formal-verify-tenant-isolation` fail. Drop both scratch changes afterwards.

After merges that skipped this skill, use `/maintain-formal-verification-skill`.
