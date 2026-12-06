# Contract: REST outcomes in a repository whose items live in DynamoDB

Routes, request and response bodies are unchanged (FR-012). Only these outcomes are added or mapped:

| Call | Condition | Status | Code | Description |
|---|---|---|---|---|
| `POST /v1/items` | name held by another item | 409 | `ITM-13409` | `item name already exists` |
| `PUT /v1/items/{id}` | stored version differs from the one read | 409 | `ITM-12409` | `item was changed by another request` |
| `PUT /v1/items/{id}` | new name held by another item | 409 | `ITM-13409` | `item name already exists` |
| `PUT /v1/items/{id}` | item missing (before or during the write) | 404 | `ITM-07404` | `item not found` |
| `DELETE /v1/items/{id}` | stored version differs from the one read | 409 | `ITM-12409` | `item was changed by another request` |
| `DELETE /v1/items/{id}` | item missing | 404 | `ITM-08404` | `item not found` |
| `GET /v1/items/{id}` | item missing | 404 | `ITM-06404` | `item not found` |
| any items call | store error | 500 | `IS-02500` | `database error` |
| `GET /health` | a DynamoDB table cannot be described | 503 | — | `databases.<name>: "down"` |

`errs.ConflictError(description, code string) BaseError` (status 409) is added to `pkg/errs/factories.go` only in
these repositories. The error body format is the existing one (`errs.Error` DTO).
