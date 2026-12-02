# --- web build stage goes here ---------------------------------------------------
# The web client gets its own stage here, named web-builder, that writes
# /web/dist. The go build below then mounts it over web/dist so it is embedded.
# Until then the server serves a placeholder page and the full API.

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

# With the web stage in place, add this mount to the RUN below:
#   --mount=type=bind,from=web-builder,source=/web/dist,target=web/dist
RUN --network=none --mount=target=. \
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
