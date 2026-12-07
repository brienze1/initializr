# Contract: container image

## Dockerfile (generated, rendered from `options/deploy/lambda-cloudformation/Dockerfile.tmpl`)

```dockerfile
# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
    go build -trimpath -tags "lambda.norpc timetzdata" -ldflags "-s -w" -o /out/bootstrap ./cmd/server

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/bootstrap /bootstrap
USER 65534:65534
ENTRYPOINT ["/bootstrap"]
```

The `golang:` tag equals the generated `go.mod` toolchain (`toolchain go1.27.4` → `1.27.4`); the template reads it
from the same source as `go.mod.tmpl` so they never drift. With `otel`, the build adds the Makefile's `-X …version=`
ldflag with `VERSION` passed as a build arg (`ARG VERSION=dev`).

Assertions (initializr BDD, on the generated file):
- contains `FROM scratch`, `ca-certificates.crt`, `USER 65534:65534`, `ENTRYPOINT ["/bootstrap"]`,
  `GOARCH=arm64`, `CGO_ENABLED=0`, `lambda.norpc`, `timetzdata`, `./cmd/server`
- does not contain `alpine`

## .dockerignore

```
.git
.claude
.tools
specs
test
cloudformation
coverage.out
coverage.html
.env
server
```

## Makefile (only with the option)

```
image:
	docker build --platform linux/arm64 -t [[.Name]]:local .
```

`image` is in `.PHONY`, not in `validate`.
