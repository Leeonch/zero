# IAM Service

This project is for learning Go through the migration of the existing NestJS `iam-server` to Go. Favor simple, idiomatic Go so the implementation is easy to read and learn from. Migrate one capability at a time and verify its behavior against the original service.

One Go module (`example.com/iam-service`) builds three independent programs. Client HTTP has no registered routes, admin HTTP serves GET /healthz, and gRPC provides health checks only.

## Learning Go with TypeScript

When the user finds Go code hard to follow, show the relevant Go snippet and simulate its behavior with a small TypeScript example. Walk through both versions using the same input, then point out where the analogy breaks down and how Go handles those details.

## Repository layout

- `cmd/server/`, `cmd/service/`, and `cmd/rpc/` start admin HTTP, client HTTP, and gRPC respectively.
- `etc/` holds runtime settings. `internal/config/` defines the corresponding Go configuration types.
- `internal/svc/` assembles shared dependencies for the service.
- `internal/server/` and `internal/service/` own their respective HTTP handlers, use cases, and types.
- `internal/httpapi/` is available for shared HTTP protocol helpers. `internal/rpc/` is where gRPC service implementations belong.
- `internal/authentication/`, `internal/rbac/`, `internal/session/`, and `internal/user/` are reserved for IAM business code.

## Implementation and migration

- Keep transport-specific parsing and response handling in the HTTP or gRPC layer. Put reusable IAM rules in the owning business package under `internal/` so both transports can call them.
- Pass shared dependencies explicitly through constructors. Propagate request contexts through business calls and data access.
- When migrating a capability, read the relevant directory README and inspect the original NestJS repository at `C:\Users\vc007\Desktop\github\iam-server` (`../iam-server` relative to this repository). Use its source to verify existing behavior and public contracts. Follow this repository's Go package layout.
- Preserve existing caller-facing behavior unless the task calls for a contract change. For IAM migrations, check the relevant authentication, authorization, and session behavior against the source implementation.

## Development and verification

Run these commands from the repository root:

```sh
go run ./cmd/service
go run ./cmd/server
go run ./cmd/rpc
go test ./...
```

Use `gofmt` on changed Go files. For changes to startup, configuration, or routing, start the service and exercise the affected entry point. The default addresses are configured in `etc/`, and `-f` selects an alternate configuration file.
