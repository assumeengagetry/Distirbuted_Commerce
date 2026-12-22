# Contributing

Thank you for improving Distributed Commerce Platform. Keep changes focused,
reviewable, and consistent with the architecture and security boundaries in
[`docs/architecture.md`](docs/architecture.md) and
[`docs/security.md`](docs/security.md).

## Before you start

- Read the project [README](README.md) and the relevant runbook under
  [`docs/`](docs/).
- Check existing issues and pull requests before opening a duplicate.
- Use an issue to describe the problem or proposed behavior before large
  changes, so the scope and compatibility expectations are clear.
- Never commit `.env`, `.secrets/`, credentials, tokens, certificates, or
  rendered manifests containing environment-specific values.

## Local development

Prerequisites and local infrastructure are documented in
[`docs/operations.md`](docs/operations.md). The Go version is pinned in
[`go.mod`](go.mod). A typical local setup is:

```bash
make init
make infra-up
make migrate-up
```

Start `user-service` before consumers such as `order-service` and
`payment-service`. The `make run-*` targets load `.env` and inject local
secrets from `.secrets/`.

## Verification

Run the smallest relevant checks while developing, then run the broader gates
before opening or updating a pull request:

```bash
make fmt-check
make vet
make test
make test-race
make check
```

`make check` covers generated contract checks, workflow linting, formatting,
vetting, unit and race tests, builds, sqlc vetting, and Quadlet validation.
`make release-check` additionally runs integration tests, `mod-check`, and
`vulncheck`; it requires a correctly initialized local test environment.
`make test-integration` **destroys and recreates** the isolated test database
and flushes the configured test Redis DB. Never point it at retained data.

### Generated files

Do not hand-edit generated protobuf, gRPC, or sqlc files. Update the source
contract or query and regenerate with the repository-pinned targets:

```bash
make proto-generate
make sqlc
```

`make proto-check` compares generated output and checks protobuf compatibility
against `api/proto-baseline`. Commit both source and regenerated files when
they change together.

## Pull requests

- Keep each pull request focused on one issue or behavior.
- Explain the problem, the change, and the verification performed.
- Add or update tests for behavior changes and bug fixes.
- Update documentation when commands, configuration, contracts, or operational
  behavior change.
- Complete the pull request template and link the issue when applicable.
- Respond to review feedback with code or a clear technical rationale.

GitHub Actions runs the CI workflow on pull requests. A pull request should
have the relevant quality, integration, image, and benchmark jobs passing
before merge. If a job fails because of external infrastructure, rerun it and
explain the failure rather than bypassing the check.

## Reporting issues

Use the repository issue forms. Include the observed behavior, expected
behavior, reproduction steps, and relevant environment details. Do not paste
credentials, private keys, or other sensitive values into an issue.
