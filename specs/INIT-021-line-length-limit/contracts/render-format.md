# Contract: initializr renderer formats generated Go

- Every generated file whose path ends in `.go` is the output of the standard Go formatter (`go/format.Source`)
  applied to the rendered template — for `new`, `new --dry-run` and the MCP `generate` tool alike (one renderer).
  Observable: `gofmt -l .` in a freshly generated repository prints nothing.
- Non-Go files (Makefile, Markdown, YAML, SQL, `.env.example`, `.editorconfig`, `go.mod`, `go.sum`) are written
  exactly as rendered.
- A rendered Go file that does not parse fails the whole generation with:

  ```json
  {"code": "INIT-16500", "class": "internal", "message": "failed to format generated Go file <path>"}
  ```

  and nothing is written (existing rollback). Unreachable with the shipped templates; the gate proves it.
