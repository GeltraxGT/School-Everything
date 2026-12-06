# Row-level security (RLS)

Migration `0008_rls` enables row-level security on the identity
tables and the outbox table. This document states honestly what
the policies do, what they do not do, and what must change before
they bite the application itself.

## What the policies are

| Table | Policy | Rule |
| --- | --- | --- |
| `users` | `users_global` | `USING (true)`. Accounts are global; tenant access is gated by memberships in the service layer, not by row visibility. The policy records that intent. Without it, an RLS-enabled table with no policy denies everything to non-owner roles, which would lock a future app role out of login. |
| `user_tenant_memberships` | `memberships_tenant_isolation` | `tenant_id` must equal `current_setting('app.current_tenant_id', true)`. |
| `invitations` | `invitations_tenant_isolation` | Same tenant rule. |
| `outbox_events` | `outbox_tenant_isolation` | Same tenant rule (`tenant_id` is text here). |
| `sessions` | `sessions_tenant_isolation` | `tenant_id IS NULL OR` the tenant rule. |
| `refresh_tokens` | `refresh_tokens_tenant_isolation` | `tenant_id IS NULL OR` the tenant rule. |

Sessions and refresh tokens carry a tenant only after tenant
selection (ADR-011). A fresh session has `tenant_id NULL`, so the
policies leave NULL rows visible; once a tenant is set, the row is
scoped to it. That NULL carve-out is a real gap in the net: a bug
that reads a NULL-tenant session is not stopped by RLS. The
service layer, not RLS, owns that check.

## The session setting contract

Tenant scope comes from the PostgreSQL session setting
`app.current_tenant_id`, read with `current_setting(..., true)`
(the `true` means "empty string when unset", never an error).
A caller that wants RLS to scope its work sets it first:

```sql
SET LOCAL app.current_tenant_id = '<tenant uuid>';
```

`SET LOCAL` lasts for the current transaction only, which is the
safe shape: the setting can never leak into the next tenant's
transaction on a pooled connection. A plain `SET` on a pooled
connection would leak, so never use it for this setting.

## The owner caveat: today the policies are inert for the application

PostgreSQL exempts a table owner from RLS unless the table has
`FORCE ROW LEVEL SECURITY`. The role that runs migrations owns
these tables, and today the application connects as that same
owner role (in tests, `scratch_test`; the server uses
`DATABASE_URL` as configured). So today the policies do **not**
restrict the application itself. They are not a live control for
the app's own queries. The query-boundary checks in
`internal/platform/database/tenant.go` and the cross-tenant tests
remain the real isolation guarantee.

The policies do bite today for any **non-owner** role: a
read-only analyst role, a reporting role, or a future app role
that is granted only `SELECT`/`INSERT`/`UPDATE` on these tables
gets tenant-scoped visibility, and a forgotten `tenant_id` filter
in such a role's query returns zero rows instead of every
tenant's rows.

## What must change before the policies bite the application

Two things, together, in a later slice. Neither is done here.

1. **Provision a non-owner app role.** Create a role that does not
   own the tables (for example `school_app`), grant it only the
   privileges it needs, and point the application's `DATABASE_URL`
   at it. Migrations keep running as the owner role. Until the
   app stops connecting as the owner, RLS cannot constrain it.
   The alternative, `ALTER TABLE ... FORCE ROW LEVEL SECURITY`,
   makes the policies bite the owner too, but it is not set here:
   forcing RLS on the owner before the application sets the
   session variable would hide every tenant row from the app.
2. **Set the session variable on every tenant operation.** The
   platform layer (`internal/platform/database`) must set
   `app.current_tenant_id` with `SET LOCAL` inside each tenant
   transaction, or set it per connection for tenant-scoped
   queries, and clear it before the connection returns to the
   pool. Until that wiring exists, the setting is empty and the
   tenant policies match nothing.

Either step alone is not enough: a non-owner app role without the
setting sees zero tenant rows; the setting without a non-owner
role (or `FORCE`) is ignored for the owner.

## Proof

`internal/platform/database/rls_test.go` proves the policy logic
itself enforces tenant scope when enforcement is on. The test
runs `ALTER TABLE ... FORCE ROW LEVEL SECURITY` inside a
transaction (rolled back at the end, so the database is
unchanged), sets `app.current_tenant_id` to one tenant, and
asserts that the other tenant's outbox and invitation rows are
invisible, that an insert naming the other tenant is rejected by
the `WITH CHECK` clause, and that the first tenant's rows stay
visible. A second test asserts from the catalogs
(`pg_class.relrowsecurity`, `pg_policies`) that RLS is enabled
and the six policies exist with the expected definitions.

The proof is deliberately scoped: it shows the policies are
correct, not that they currently constrain the application. The
owner caveat above is the rest of the story.
