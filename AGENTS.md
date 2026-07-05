# AGENTS.md - spur-documentsign

## Module Scope

`spur-documentsign` is a reusable Spur product module for document request workflows. It must not depend on HRMS domain types. HRMS and other modules integrate through ports, source module/entity references, request metadata, and events.

## Architecture Rules

- Domain models and invariants live in `core/domain`.
- Ports live in `core/ports`.
- Business logic lives in `core/services`.
- PostgreSQL repositories live in `adapters/postgres` and call generated sqlc methods only.
- SQL statements live in `sql/queries/*.sql`.
- Schema changes live in `sql/migrations/*.sql`.
- Generated sqlc code lives in `adapters/postgres/sqlc` and must not be hand-edited.
- HTTP handlers live in `adapters/httpx/handlers`.
- Route registration lives in `adapters/httpx/routes.go`.
- Module construction lives in `document-sign-module.go`.

## Product Rules

- The core workflow is normal document signing/approval, not statutory Aadhaar/DSC/e-sign.
- Workflows must define who can initiate, who approves/reviews/signs, and in what order.
- Provider-backed e-sign must be optional adapters attached to workflow steps later.
- Tenant storage is module-owned and must support MinIO/S3-compatible settings per tenant.
- Store document artifacts through the storage port; never write files directly from services.
- Every user-visible mutation must write an audit event.
