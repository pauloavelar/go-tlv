# Agent guidance

## Compatibility and dependencies

- Keep the module's Go minimum as low as the code and dependencies support. Do not raise it without a concrete need; verify a proposed lower minimum with that toolchain.
- Keep the library and tests free of third-party dependencies. Use the standard library and idiomatic `testing` assertions.

## Code and tests

- Keep public TLV APIs in `tlv/` and package-private helpers in the appropriate `tlv/internal/` package.
- Preserve documented decoding behavior, byte order, and error semantics. Add Go doc comments to exported declarations and keep README examples aligned with the API.
- Keep tests beside the package they cover. Use table-driven tests for related input cases and add regression coverage for bug fixes.

## Validation

- For Go changes, run `go test ./...`, `go vet ./...`, and `golangci-lint run ./...`.
- Test the declared minimum Go version and current stable Go version when changing compatibility-sensitive code.

## Pull requests

- Name branches `<type>/<short-topic>` using lowercase kebab case, such as `fix/little-endian-tlv` or `chore/upgrade-actions-lint`.
- Keep each PR focused. When dependent changes are requested as a stack, use `gh stack` and preserve their dependency order.
- Write each PR description about that PR's changes and the issues or advisories it addresses. Do not describe other PRs in the stack or mention future work.
