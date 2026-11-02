<!-- version: 1 -->
# sdks/go: agent instructions

The Go SDK, module `github.com/Miosa-osa/miosa-go/v2`, published through the public `Miosa-osa/miosa-go`
repository. The root AGENTS.md applies too, including the public-SDK rules.

## Commands (from `sdks/go`)

- Test (what `Forge / Go SDKs` runs): `go test ./...`; one test: `go test ./... -run TestName`.
- Lint: `bash scripts/lint/hygiene.sh go` from the repository root (golangci-lint with `.golangci.yml`, ratcheted).

## Generated files

| Path | Regenerate with | When |
|---|---|---|
| `api/types.gen.go` | `scripts/generate-api.sh` (pinned oapi-codegen, needs python3 and network) | `sdks/contract/openapi.json` changes |

[lint: `scripts/generate-api.sh --check` in Forge / Go SDKs] [hook: protect-files] (the file says it is generated).

## Traps

- The CLI does not use this module; it builds against its own copy in `sdks/cli/internal/miosa-sdk`.
- `sdkVersion` in `client.go` and the expectation in `version_test.go` are written by the Release PR
  (`x-release-please-version`); never edit them by hand.
- A new major version changes the module path (`/v3`); the `publish-go` automation refuses a tag whose major does
  not match `go.mod`. [lint: publish-go, at release]
- `publish-go` also refuses a release until the public mirror's `v<version>` tag matches `sdks/go` file for file.
- Exported identifiers need a doc comment that ends with a period. [lint: golangci (revive, godot)]
- `sdks/sandboxes-go` is a separate module (`github.com/miosa-ai/sandboxes-go`) with its own tests.
