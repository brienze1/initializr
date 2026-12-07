# Data Model: Tidy generated repositories

## Warning (domain entity, new — `internal/domain/entity/warning.go`)

| Field | Type | Rule |
|---|---|---|
| `Code` | string | stable `INIT-NNNNN` code; tidy warning = `INIT-48502` |
| `Message` | string | one line, human-readable |

Constructor `TidyWarning(target, reason string) Warning` — message:
`go mod tidy did not run in <target> (<reason>); go.mod and go.sum hold the locked atom union — run go mod tidy there once online`.

## GenerationResult (domain entity, edited)

Adds `Warnings []Warning` (nil when none) and `WithWarnings([]Warning) GenerationResult` (value receiver, returns a
copy — same style as `WithPublication`).

## Warning DTO (new — `internal/integration/entrypoint/dto/warning.go`)

```json
{ "code": "INIT-48502", "message": "go mod tidy did not run in … " }
```

`NewWarnings(nil)` → `[]` so `warnings` always serialises as an array.

## GenerateResponse (DTO, edited)

Adds `"warnings": [Warning]`, always present.

## State flow

```
render → write → tidy ──ok──────────▶ commit? → push? → result (warnings: [])
                     └─any failure─▶ commit? → push? → result (warnings: [INIT-48502])
dry run → result (warnings: [])
```
