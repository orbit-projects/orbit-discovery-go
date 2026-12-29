# Orbit Discovery Go Contract Library: development

Use the checks for each language manifest present in this repository:

### Go package

```bash
go test ./...
go test -race ./...
go vet ./...
gofmt -d $(git ls-files '*.go')
go build ./...
```

Optional SDKs and live-service tests are described by the package README. Do not run an opt-in live test against a shared or production service unless its own documentation explicitly supports that use.

## Protobuf generation

The generated Go bindings are verified in CI. Keep the generation toolchain aligned with the workflow:
`protoc` 36.1, `protoc-gen-go` 1.36.6, and `protoc-gen-go-grpc` 1.5.1. After changing the `.proto`
contract, run:

```bash
make tools
make generate
git diff -- v1
```

Review and include generated `v1` files with the contract change. CI regenerates the bindings and
requires that the generated tree has no differences. The license-header script is part of
`make generate` so generated source keeps the repository's Apache-2.0 notice.

Use hosted workflow results for CI status. Cross-language schema compatibility and provider-host
behavior require separate evidence from the Go contract library checks.

## Release readiness

Before tagging or publishing a release, verify the candidate commit and language-neutral contract:

- Require the hosted Go 1.24 and 1.27 jobs to pass: race-enabled tests, vet, build, and generated-code
  reproducibility. Review formatting and license headers separately; those are not CI jobs.
- Regenerate the Go bindings from the mirrored `orbit.discovery.v1` schema using the pinned
  `protoc`, `protoc-gen-go`, and `protoc-gen-go-grpc` versions. Review schema and generated Go diffs
  together, and verify compatibility with the Python contract and any host implementations.
- Preserve in-memory gRPC coverage for bounded requests/results/messages, endpoint and metadata
  validation, sanitized statuses, cancellation, client/server behavior, and picker snapshot/update
  semantics. Such tests do not validate a process host or provider registry.
- Check that the module path, Go minimum version, exported API docs, changelog, license headers,
  and release tags are consistent. Validate module reproducibility with the repository's documented
  Go build/test commands and inspect the published module contents.
- Keep the SDK host-neutral. It does not supervise subprocesses, provide credentials, enforce caller
  egress policy, manage connection pools, or claim endpoint health.

## Contribution expectations

Add focused regression coverage for behavior changes. Update the README and relevant guide when a contract, configuration option, security property, lifecycle rule, or operational assumption changes. Report the exact versions and services exercised; local checks do not imply hosted CI or release validation.
