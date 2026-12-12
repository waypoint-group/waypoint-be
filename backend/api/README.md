# HTTP contract and handlers

`openapi.yaml` defines the request/response models and documents the 12 HTTP operations and their security requirements. `oapi-codegen` generates only models into `internal/api/types.gen.go`. Gin routes remain manually registered in `internal/waypoint/router.go`, and application handlers retain their typed signatures.

After changing schemas, run `go generate ./internal/api` (or `just generate-api`) and commit the generated file. The generator version is pinned in `api/generate.sh`; it does not generate a router, server interface, handler wrapper, or runtime schema validator. `just check-api` and CI regenerate into a temporary file to detect stale models, then run route and transport tests.

`api/oapi-codegen.yaml` preserves Go initialisms and the standard-library UUID type, and derives Gin `binding:"required"` tags from required schema properties. Enum properties become named Go types; handlers convert domain enums when constructing responses. The small `UserParams`, `WorkspaceParams`, and `WorkspaceMemberParams` structs in `internal/api/params.go` remain handwritten Gin path bindings.

Handlers accept `context.Context` and typed input, then return a concrete result and an error (or just an error for deletion). They do not use Gin contexts or write HTTP responses. For example:

```go
identity.POST("/users", httpx.JSON(users.CreateUser, http.StatusCreated))
router.GET("/users/:id", httpx.Path(users.GetUser))
actor.DELETE("/users/:id", httpx.NoContent(users.DeleteUser))
```

`internal/httpx` supplies four small Gin adapters:

- `Handle`: context-only handlers; successful responses use 200.
- `JSON`: strict JSON body extraction, required-field validation, and an optional success status (default 200).
- `Path`: typed `uri` parameter extraction and an optional success status. UUID fields use Gin's `parser=encoding.TextUnmarshaler` tag.
- `NoContent`: path extraction for error-only handlers; success uses 204 without a body.

Strings are served as plain text; other result values are JSON. Errors flow through one middleware, which uses `errors.As` to find `domainerr.DomainError` through wrapping or joining:

```go
type DomainError interface {
    error
    HTTPStatus() int
    PublicMessage() string
}
```

Each domain declares its own errors, for example `domainerr.New(http.StatusNotFound, "user not found")`. The shared implementation preserves sentinel identity for `errors.Is`; `WithPublicMessage` can set a separate public message when declaring a sentinel. Custom error types can implement the same interface. The middleware exposes only `PublicMessage()`, never wrapper diagnostics. Errors without this interface are logged and returned as a generic 500. Error bodies remain plain text.

Authentication is explicit in route groups. Registration and `/me` only require a verified identity. Workspace operations and user deletion also resolve a local actor. Authentication runs before input binding. Services retain business rules such as trimming and ownership.

JSON bodies must contain exactly one object, use `application/json`, and fit within 1 MiB, including trailing whitespace. Unknown fields, missing required values, invalid UUIDs, and invalid bodies return 400.

The generation check keeps request/response shapes synchronized. The route test checks method/path coverage; route registration, authentication, success statuses, path bindings, and domain validation still need deliberate updates when their contract changes. Type generation alone does not enforce every OpenAPI constraint at runtime. Transport tests and the PostgreSQL/Keycloak integration suite cover observable behavior.
