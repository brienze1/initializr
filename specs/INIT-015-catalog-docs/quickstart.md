# Quickstart: validating INIT-015

```bash
make build
./initializr catalog                                   # REQUIRES column, worker → api
./initializr new go --name orders --module github.com/acme/orders --dir /tmp/q1
cat /tmp/q1/.claude/skills/replacing-a-client.md       # jwt + HTTP client + middleware sections only
cat /tmp/q1/import-allowlist.txt                       # uuid, validator, jwx
(cd /tmp/q1 && make setup && make check-imports)       # "Import boundaries respected."
echo 'package entity; import _ "github.com/google/uuid"' > /tmp/q1/internal/domain/entity/x.go
(cd /tmp/q1 && make check-imports)                     # fails, names internal/domain/entity
make bdd TAG=@vendor_neutrality                         # no unallowed vendor term
make bdd TAG=@golden                                   # regenerated golden
make gate-full                                         # includes @seam for fiber and gin
```
