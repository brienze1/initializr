# Quickstart — validating INIT-017

Prerequisites: Go toolchain, `make`, `git`. No Docker.

## 1. initializr's own suite

```bash
make bdd-fast TAG=@native_http          # generated-file contract of the seam (both servers)
make bdd-fast TAG=@replacing_a_client   # skill sections
make bdd-fast TAG=@otel                 # telemetry now installed from the getter
make bdd-fast TAG=@golden               # default output (regenerated on purpose)
make bdd TAG=@gate                      # 6-combination generated-repo gate, runs the new generated feature
make gate-full                          # remaining combinations incl. gin, and the @seam scenario (both servers)
make validate
```

Expected: all green.

## 2. A generated repository, by hand

```bash
initializr new go --name orders --module github.com/acme/orders --server gin --dir /tmp/orders
cd /tmp/orders && make setup && make bdd TAG=@native_http && make validate
```

Expected: the `@native_http` scenarios pass (global header on every route incl. `/health`, authenticated-group 403
with the native body, per-route step-up rule, tenant echoed from the request context, and nothing happens when the
example is not enabled).

## 3. Swapping native pieces (what the seam test automates)

Edit only the body of `GetNativeHttp()` in `internal/infra/dependency/server/http_native.go` (see
[contract](contracts/native-http.md)), then:

```bash
git status --porcelain --untracked-files=all -- . ':!internal/infra/dependency'   # → empty
make bdd && make check-imports                                                     # → green
```
