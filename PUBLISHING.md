# Maintaining and publishing

Repository: `score2021/umanaged-agents-sdk-go`. The module remains `github.com/score2021/umanaged-agents-go` for existing consumers. Keep the old repository name unused so GitHub redirects remain valid. Do not change module paths or existing version tags during layout maintenance.

Generated API, model, transport and convenience implementation files live in `generated/`; `compat.go` re-exports the legacy API. Original convenience code stays beside the generated implementation because its private fields and helper types must remain in the same Go package.

After refreshing the upstream generated sources into `generated/`, preserve `context_keys.go` and the context-key getter integration, run `go run ./scripts/compat`, then `go test -race ./...` and `go vet ./...`. Review the compatibility tests before publishing. Do not copy generated Go files back into the repository root.

`docs/BUILD-INFO.v0.8.0.txt` records the original release tree, not the restructured tree. Publish a new version only after a separate explicit release decision. The layout change is not itself a release.

The Go type aliases preserve assignment, methods, constructors and normal serialization. Reflection reports implementation types under the generated package; code depending on the old reflect.Type.PkgPath or private implementation details must not assume those paths remain stable.
