# ADR 0001: Contract library and process-host ownership

- Status: Accepted
- Date: 2026-12-23
- Decision owners: Orbit maintainers

## Context

This repository provides generated Go Protobuf bindings and bounded client/server helpers for the
Orbit Discovery contract. Its architecture diagram previously named a Core-supervised process host
for the Python bridge, but the current Core package does not include a Python process-host API.

## Decision

Keep this package host-neutral. Concrete providers register against a server owned by their
application. Any process bridge uses an independently supplied host implementing the Orbit
process-plugin protocol. This package does not supervise child processes or claim a Core runtime
integration.

## Alternatives considered

- Treat the process protocol schema as evidence that Core provides a host: rejected because a
  protocol definition does not establish an available runtime implementation.
- Add process supervision to this SDK: rejected because lifecycle ownership belongs to the
  application host, not a language-neutral contract library.

## Consequences

Existing generated bindings and Go client/server APIs are unchanged. Applications can compose the
contract with any compatible host, but concrete host interoperability requires separate evidence.
The SDK's in-memory gRPC tests do not establish that integration.
