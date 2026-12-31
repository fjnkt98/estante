---- MODULE TenantIsolation ----
\* Models API-role catalog access in estante.
\* Each request is one indivisible WithTenant call from
\* backend/internal/platform/postgres/postgres.go: begin, set_config local,
\* query under RLS, commit. Catalog Get/List and search Search use that path.
\* products and outbox FORCE ROW LEVEL SECURITY in
\* backend/db/migrations/20261230000001_init.sql.
EXTENDS Naturals, FiniteSets, TLC

CONSTANTS r1, r2, tA, tB, pA, pB

Requests == {r1, r2}
Tenants == {tA, tB}
Products == {pA, pB}
Owner == [p \in Products |-> IF p = pA THEN tA ELSE tB]

ASSUME Requests /= {} /\ Tenants /= {} /\ Products /= {}
ASSUME \A p \in Products: Owner[p] \in Tenants

None == "none"

VARIABLES pc, reqTenant, holder, inTx, localTenant, sessionTenant, seen

vars == <<pc, reqTenant, holder, inTx, localTenant, sessionTenant, seen>>

EffectiveTenant ==
  IF inTx /\ localTenant /= None THEN localTenant
  ELSE IF sessionTenant /= None THEN sessionTenant
  ELSE None

Visible ==
  IF EffectiveTenant = None THEN {}
  ELSE {p \in Products: Owner[p] = EffectiveTenant}

Init ==
  /\ pc = [r \in Requests |-> "idle"]
  /\ reqTenant = [r \in Requests |-> None]
  /\ holder = None
  /\ inTx = FALSE
  /\ localTenant = None
  /\ sessionTenant = None
  /\ seen = [r \in Requests |-> {}]

Acquire(r) ==
  /\ pc[r] = "idle"
  /\ holder = None
  /\ \E t \in Tenants:
       /\ reqTenant' = [reqTenant EXCEPT ![r] = t]
       /\ holder' = r
       /\ pc' = [pc EXCEPT ![r] = "held"]
  /\ UNCHANGED <<inTx, localTenant, sessionTenant, seen>>

BeginTx(r) ==
  /\ pc[r] = "held"
  /\ holder = r
  /\ inTx' = TRUE
  /\ pc' = [pc EXCEPT ![r] = "begun"]
  /\ UNCHANGED <<reqTenant, holder, localTenant, sessionTenant, seen>>

\* Matches set_config('app.tenant_id', $1, true): transaction-local only.
SetTenantLocal(r) ==
  /\ pc[r] = "begun"
  /\ holder = r
  /\ inTx
  /\ localTenant' = reqTenant[r]
  /\ pc' = [pc EXCEPT ![r] = "tenantSet"]
  /\ UNCHANGED <<reqTenant, holder, inTx, sessionTenant, seen>>

ReadVisible(r) ==
  /\ pc[r] = "tenantSet"
  /\ holder = r
  /\ seen' = [seen EXCEPT ![r] = Visible]
  /\ pc' = [pc EXCEPT ![r] = "read"]
  /\ UNCHANGED <<reqTenant, holder, inTx, localTenant, sessionTenant>>

\* Commit ends the transaction, so the local setting disappears.
\* sessionTenant stays None because is_local was true.
CommitTx(r) ==
  /\ pc[r] = "read"
  /\ holder = r
  /\ inTx' = FALSE
  /\ localTenant' = None
  /\ pc' = [pc EXCEPT ![r] = "committed"]
  /\ UNCHANGED <<reqTenant, holder, sessionTenant, seen>>

Release(r) ==
  /\ pc[r] = "committed"
  /\ holder = r
  /\ holder' = None
  /\ pc' = [pc EXCEPT ![r] = "done"]
  /\ UNCHANGED <<reqTenant, inTx, localTenant, sessionTenant, seen>>

Done ==
  /\ \A r \in Requests: pc[r] = "done"
  /\ UNCHANGED vars

Next ==
  \/ Done
  \/ \E r \in Requests:
       \/ Acquire(r)
       \/ BeginTx(r)
       \/ SetTenantLocal(r)
       \/ ReadVisible(r)
       \/ CommitTx(r)
       \/ Release(r)

Spec == Init /\ [][Next]_vars

\* A finished read never contains another tenant's product.
NoCrossTenantRead ==
  \A r \in Requests:
    pc[r] \in {"read", "committed", "done"} =>
      \A p \in seen[r]: Owner[p] = reqTenant[r]

\* After commit, the pooled connection carries no tenant setting.
PoolClearsTenant ==
  (~inTx) => (localTenant = None /\ sessionTenant = None)

\* A held connection outside a request body is never left mid-transaction
\* with a tenant still applied after that request has released it.
ReleasedClean ==
  holder = None => (~inTx /\ localTenant = None /\ sessionTenant = None)

=============================================================================
