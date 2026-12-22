# Local Troubleshooting

This note covers common local development failures. For the intended setup and
production operations, use [operations.md](operations.md). Never paste values
from `.env`, `.secrets/`, logs, or connection strings into an issue or chat.

## Missing environment or secret files

Symptoms include `make init` prerequisites failing, `Run make init first`, or
startup errors saying a database URL, TLS file, or key is missing.

Initialize the local configuration and owner-only secrets:

```bash
make init
```

`make init` creates `.env` from `.env.example` and generated files under
`.secrets/`. Rerunning it preserves existing values and normalizes permissions.
If PostgreSQL or Redis credentials were changed outside `make init`, reconcile
the credentials in the infrastructure and local secret files rather than
committing either value.

## PostgreSQL or Redis is unavailable

Check the local services and their recent logs:

```bash
make infra-status
make infra-logs
```

The default local ports are `127.0.0.1:5432` for PostgreSQL and
`127.0.0.1:6379` for Redis. Confirm `make infra-up` completed and that the
database and Redis containers are healthy. Local infrastructure uses rootless
Podman Quadlets and requires a working systemd user session.

## Migration errors

Check the applied schema version with:

```bash
make migrate-version
```

If the schema is behind, apply pending migrations:

```bash
make migrate-up
```

A migration marked dirty means a previous migration stopped partway through.
Do not run `force` or reset commands blindly against shared or retained data.
Reproduce the issue on a disposable database, inspect the failing migration and
logs, and recover according to the deployment's recovery procedure. The
integration test database is disposable, but every reset target refuses
production environments and non-isolated targets.

## Port already in use

Each process has a distinct default HTTP, gRPC, and loopback metrics port:

- user-service: HTTP `127.0.0.1:8081`, gRPC `127.0.0.1:9091`, metrics `:9101`
- order-service: HTTP `127.0.0.1:8082`, metrics `:9102`
- payment-service: HTTP `127.0.0.1:8083`, metrics `:9103`
- job-worker: metrics `:9104`

Stop the conflicting process or override the documented listen variable for
that process (for example `ORDER_HTTP_ADDR`, `HTTP_ADDR`, `GRPC_ADDR`, or the
`USER_METRICS_ADDR`/`ORDER_METRICS_ADDR`/`PAYMENT_METRICS_ADDR`/
`WORKER_METRICS_ADDR` mappings used by the Make targets). Plaintext listeners
must remain loopback unless TLS is configured; startup validation rejects
unsafe combinations instead of silently exposing a plaintext service.

## Services start but requests fail readiness

Check liveness and readiness separately:

```bash
curl --fail http://127.0.0.1:8081/healthz
curl --fail http://127.0.0.1:8081/readyz
curl --fail http://127.0.0.1:8082/readyz
curl --fail http://127.0.0.1:8083/readyz
```

Start `user-service` first and verify its HTTP and gRPC listeners before
starting `order-service` or `payment-service`. Order and payment readiness
requires the identity dependency and their database checks. Verify that
`IDENTITY_GRPC_TARGET` points at the running user-service gRPC listener and
inspect the failing process logs for sanitized error codes and request IDs.

## Integration tests refuse to run

`make test-integration` is intentionally destructive. It requires:

- a disposable `TEST_DATABASE_URL` distinct from `DATABASE_URL`
- a loopback test Redis target using DB 2–15 and distinct from cache/queue DBs
- a normalized `APP_ENV` other than `production`

Never point test targets at retained data. If a test database predates the
disposable marker gate, inspect it first and recreate it as a disposable
database before continuing.

## CI and dependency checks

Run the local equivalents before pushing:

```bash
make mod-check
make fmt-check
make vet
make test
make workflow-check
```

`make vulncheck` checks reachable Go vulnerabilities, while `make check`
covers contracts, generated code, builds, and tests. If a CI failure is in a
job that only failed while setting up a runner or uploading an artifact, rerun
the failed job and inspect the new logs before changing source code.
