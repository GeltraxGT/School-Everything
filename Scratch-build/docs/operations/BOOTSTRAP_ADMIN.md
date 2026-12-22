# BOOTSTRAP ADMIN — first administrator of a tenant

Status: Phase 1/2. Date: 2026-12-06.
Owner: internal/domains/institution. Related: `docs/product/PRODUCT_SCOPE.md`
section 4, `docs/architecture/DOMAIN_MAP.md` section 3.1 (institution)
and 3.2 (identity), ADR-011, ADR-013.

## What this document is

The only supported way to get the first administrator account of a
new tenant. There is no seed endpoint, no default admin account, no
default admin password, and no seed backdoor anywhere in this
codebase. If any of those appears, it is a bug: report it and do
not use it.

## Why there is a bootstrap problem at all

A tenant administrator is a user with a membership in the tenant
carrying the `institution_administrator` role. Memberships are
created by invitation acceptance (`POST
/api/v1/identity/invitations/{token}/accept`) or by an existing
administrator inviting (`POST /api/v1/identity/invitations`). A
brand-new tenant has no administrator yet, so nobody inside the
tenant can invite the first one. The platform operator who created
the tenant cannot invite into it through the API either:
invitations are created in the inviter's active tenant
(`identity.CreateInvitation` uses the session tenant), and the
operator's memberships are in the platform tenant, not the new
tenant. So the first administrator is provisioned outside the HTTP
API, by the deployer, using the same two service calls invitation
acceptance makes internally. Everything after the first admin uses
the normal invitation flow.

## Prerequisites

- The platform operator account already exists. It is provisioned
  by the deployer when the platform itself is first installed
  (platform tenant row, operator user, operator membership), also
  outside the HTTP API. The operator chooses their own password at
  provisioning time. There is no default operator password.
- The tenant exists and is active (see step 1). A pending_approval
  tenant has no administrators yet by definition.

## Procedure

### 1. Create and activate the tenant (API)

The platform operator calls, authenticated as platform owner:

```http
POST /api/v1/institution/tenants
{"legal_name": "Greenwood High", "type": "school"}
```

The tenant starts as `pending_approval`. The operator then
activates it:

```http
POST /api/v1/institution/tenants/{tenantId}/activate
```

Activation emits no new event. The tenant is now `active` and
ready for its first administrator.

### 2. Provision the first administrator (outside the API)

The deployer, with access to the application process (not through
any HTTP endpoint), calls the identity service directly, with the
tenant id from step 1 and the administrator's email:

- `identity.Service.CreateUser(ctx, email, password, displayName)`
  creates the account. The password is chosen by the future
  administrator and supplied to the provisioning step by them. It
  is never a default, never committed to source, never logged, and
  never emailed. It is hashed with Argon2id before storage, as
  every password is.
- `identity.Service.CreateMembership(ctx, userID, tenantID, roles, actorID)`
  adds the membership in the new tenant with one role assignment:
  role `institution_administrator`, scope type `tenant`, scope id
  the tenant id. The actor is the provisioning operator's user id,
  recorded as `created_by_user_id`.

These are the same two calls invitation acceptance performs
internally (`identity.AcceptInvitation`), minus the invitation
token: the membership, the roles, and the audit fields are
identical. No other call is needed and no other call is permitted
for bootstrap. In particular, do not insert rows by hand into
`users` or `user_tenant_memberships`: the service calls validate
the email, the password length, and the role assignments, and they
are the only writers the identity domain supports.

### 3. Verify the administrator can sign in

The administrator signs in with their email and the password they
chose:

```http
POST /api/v1/identity/auth/login
{"identifier": "admin@example.test", "password": "<their password>"}
```

A single membership means the session's active tenant is the new
tenant automatically. `GET /api/v1/identity/auth/me` must show the
tenant id from step 1 and the `institution_administrator` role.
The administrator then confirms `GET /api/v1/institution/tenant`
returns the tenant.

### 4. Invite a second administrator immediately

A tenant with one administrator is one forgotten password away
from lockout. The first administrator invites a second one through
the normal flow, before doing anything else:

```http
POST /api/v1/identity/invitations
{"email": "second-admin@example.test",
 "roles": [{"role": "institution_administrator", "scope_type": "tenant", "scope_id": "<tenantId>"}]}
```

The invitee accepts with `POST
/api/v1/identity/invitations/{token}/accept` and sets their own
password there. From this point on, every administrator is created
by invitation. The provisioning path in step 2 is never used again
for that tenant.

## What is explicitly not available

- No `POST /seed`, `/setup`, `/bootstrap`, or debug endpoint
  creates users, memberships, or tenants. Debug, test, and
  diagnostic routes are out of scope for production builds
  (PRODUCT_SCOPE section 7).
- No default password, no well-known admin email, no shared
  credential. A password that ships in code or in a document is a
  finding, not a feature.
- No backdoor role: there is no role, header, or query parameter
  that grants administrator access without a membership. Tenant
  and role resolution come from the session (ADR-011).
- The provisioning step in step 2 cannot be performed through the
  API, by design. If it ever becomes an endpoint, it needs its
  own design review, its own authorization, and its own audit
  trail; it is not a small addition.

## Local development only: `make seed`

For a throwaway local database there is a shortcut: `make seed` runs
`cmd/seed`, an offline command (not an HTTP endpoint) that creates a
fictional `smoke-demo` tenant, its admin and five other demo users
through the same service calls, plus sample classes, students,
invoices, attendance and messages. It is idempotent, and
`--reset` refuses any database host other than localhost, 127.0.0.1
or `postgres`. All demo accounts share the test-only password
`smoke-test-only` (override with `SEED_PASSWORD`); never run it
against a real deployment. The demo accounts are listed in
`docs/CHANGES-devstack.md` section 8. Real tenants still use the
procedure above.

## Known gap

The first administrator cannot currently be bootstrapped through
an invitation issued by the platform operator, because invitations
are tenant-scoped to the inviter's active tenant. That is an
identity-domain constraint, not an institution one, and changing
it is a coordinator decision: a platform-issued invitation would
need a tenant field the invitation endpoint deliberately does not
accept today (ADR-011). Until that decision is made, step 2 above
is the bootstrap path.

## Audit trail

- Tenant creation and activation are platform-operator actions;
  creation emits `institution.tenant.created` with the operator's
  user id.
- The membership created in step 2 carries `created_by_user_id`
  (the provisioning operator) and `updated_by_user_id`.
- The first administrator's later actions are attributed to their
  own user id, as usual. Configuration changes they make are
  audited in `GET /api/v1/institution/config/history`.
