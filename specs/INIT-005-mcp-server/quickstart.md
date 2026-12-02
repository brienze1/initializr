# Quickstart: validate INIT-005

```bash
make build
claude mcp add initializr -- "$PWD/initializr" mcp        # register with Claude Code
make bdd TAG=@mcp                                          # the MCP scenarios
make bdd-fast && make validate && make gate-full           # full suite + gates
```

Manual smoke test (expects 3 JSON lines back; the third has `result.structuredContent.command == "catalog"`). Keep stdin
open until the answers arrive (`sleep`): like any stdio host would, because the server ends the session — dropping
unanswered requests — as soon as stdin closes:

```bash
{ printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"smoke","version":"0"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
  '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"catalog","arguments":{}}}'; sleep 1; } \
  | ./initializr mcp
```

Expected: the `initialize` result names `initializr`, `tools/list` returns `catalog` and `new`, and the call returns
the catalog envelope. See [contracts/mcp-tools.md](contracts/mcp-tools.md).
