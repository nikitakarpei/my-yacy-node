# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27 AS build

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

ENV CGO_ENABLED=0 GOFLAGS=-trimpath GOWORK=off

WORKDIR /src

COPY tools/install tools/tools.lock tools/

RUN tools/install tinygo

COPY --parents libraries/*/go.mod libraries/*/go.sum libraries/*/*/go.mod libraries/*/*/go.sum services/*/go.mod services/*/go.sum services/*/contract/go.mod services/*/contract/go.sum ./

WORKDIR /src/services/searchpage

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . /src

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build \
        -ldflags="-s -w -X main.version=${VERSION}" \
        -o /out/searchpage \
        ./cmd/searchpage

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    PATH="/src/.toolchain/bin:$PATH" /src/plugins/searchpage/build /out/plugins

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/searchpage /usr/local/bin/searchpage
COPY --from=build /out/plugins /usr/local/share/searchpage/plugins

ENV SEARCHPAGE_PLUGIN_DIRECTORY=/usr/local/share/searchpage/plugins

ENTRYPOINT ["/usr/local/bin/searchpage"]
