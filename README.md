# identity-service

Identity service for auth domain (gRPC + HTTP health).

## Endpoints
- gRPC: `:9091` (default)
- HTTP health: `:3011` (default)

## gRPC API
Implements `IdentityService` from `proto/identity_user.proto`:
- `GetUserByEmail`
- `CreateEmailUser`
- `GetUserRoles`
- `Health`

## Dependencies
- PostgreSQL with tables `users`, `roles`, `user_roles`
- Apply `migration/001_identity_bootstrap.sql` if needed

## Run
```powershell
cd dift_backend_auth_go/identity-service
go run ./cmd
```

## Integration
`auth-service` is configured to use `localhost:9091` via `services.identity_grpc_addr`.
