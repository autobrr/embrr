# The web build is the same on every platform, so it runs once, on the builder's.
FROM --platform=$BUILDPLATFORM node:24-alpine AS web-builder

RUN corepack enable

WORKDIR /src/web

COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY web/ ./
# The type check covers the web tests, which import the protocol test vectors.
COPY pkg/secret/testdata/vectors.json /src/pkg/secret/testdata/vectors.json
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine3.24 AS app-builder

RUN apk add --no-cache git tzdata

ENV CGO_ENABLED=0

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

ARG VERSION=dev
ARG REVISION=dev
ARG BUILDTIME
ARG TARGETOS
ARG TARGETARCH

# The web build is mounted over web/dist, so the binary embeds it.
RUN --network=none --mount=target=. \
    --mount=type=bind,from=web-builder,source=/src/web/dist,target=web/dist \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w \
      -X github.com/autobrr/embrr/internal/buildinfo.Version=${VERSION} \
      -X github.com/autobrr/embrr/internal/buildinfo.Commit=${REVISION} \
      -X github.com/autobrr/embrr/internal/buildinfo.Date=${BUILDTIME}" \
      -o /out/bin/embrr-server ./cmd/embrr-server

FROM alpine:3.24 AS runner

LABEL org.opencontainers.image.source="https://github.com/autobrr/embrr"
LABEL org.opencontainers.image.base.name="alpine:3.24"

RUN apk --no-cache add ca-certificates tzdata

# embrr writes nothing to disk, so it runs as nobody. /config holds an optional
# config.toml and can be mounted read-only.
ENV EMBRR__HTTP_HOST="0.0.0.0"

WORKDIR /config
VOLUME /config
EXPOSE 7478

COPY --link --from=app-builder /out/bin/embrr-server /usr/local/bin/

USER 65534:65534

ENTRYPOINT ["/usr/local/bin/embrr-server"]
CMD ["--config", "/config"]
