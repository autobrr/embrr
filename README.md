# embrr

Share a secret once. Text or a file is encrypted in your browser or terminal, stored on the server as bytes it cannot read, and deleted the moment it is opened.

* end-to-end encrypted with AES-256-GCM, the key never leaves the link
* one view, then it is gone, or it expires on its own
* single server binary with the web UI embedded, in English, Chinese, Spanish, Hindi, Arabic and Portuguese
* CLI for scripts and CI
* in-memory or Redis storage

How the link, the encryption and the API work is in [docs/protocol.md](docs/protocol.md).

## Install

Release archives for Linux, macOS, Windows and FreeBSD on amd64 and arm64 are on the [releases page](https://github.com/autobrr/embrr/releases). Each holds the `embrr-server` binary, which has the web UI built in.

The Docker image is `ghcr.io/autobrr/embrr`. [distrib/docker/compose.yml](distrib/docker/compose.yml) is a starting point, with an optional Redis service.

To build from source you need the Go version in `go.mod`, and Node.js 24 with pnpm for the web UI:

```sh
pnpm --dir web install
pnpm --dir web build
go build -o bin/embrr-server ./cmd/embrr-server
```

or `task build` with [Task](https://taskfile.dev). The binary embeds whatever is in `web/dist`, so a server built without the web step serves the API and a placeholder page.

## Run

```sh
embrr-server --config config.toml
```

`--config` takes a TOML file, or a directory whose `config.toml` is read when it exists. Without it the defaults and the env vars apply. `--log-level` overrides `logs.level`. `embrr-server version` prints the build.

The server listens on `127.0.0.1:7478` by default. The Docker image sets `EMBRR__HTTP_HOST=0.0.0.0`, runs as an unprivileged user, reads its config from `/config` and writes nothing to disk, so the container can run read-only.

## Configuration

Settings come from the defaults, then the config file, then env vars. An env var wins over the file. Add `_FILE` to any env var to read its value from a file, as Docker and Kubernetes mount secrets, like `EMBRR__STORAGE_REDIS_URL_FILE=/run/secrets/redis_url`. [config.toml](config.toml) has every key with its default and a comment. embrr never writes the config.

| Key | Env var | Default | Description |
|-----|---------|---------|-------------|
| `http.host` | `EMBRR__HTTP_HOST` | `127.0.0.1` | Address to listen on. |
| `http.port` | `EMBRR__HTTP_PORT` | `7478` | Port to listen on. |
| `http.baseUrl` | `EMBRR__HTTP_BASE_URL` | `/` | Path embrr is served under, like `/embrr`. |
| `logs.level` | `EMBRR__LOGS_LEVEL` | `info` | `trace`, `debug`, `info`, `warn` or `error`. `debug` logs each request. |
| `logs.path` | `EMBRR__LOGS_PATH` | empty | Directory for `embrr.log`. Empty logs to stderr only. |
| `logs.maxSize` | `EMBRR__LOGS_MAX_SIZE` | `50` | Size in MB at which the log file rotates. |
| `logs.maxBackups` | `EMBRR__LOGS_MAX_BACKUPS` | `3` | Rotated log files to keep. |
| `storage.type` | `EMBRR__STORAGE_TYPE` | `memory` | `memory` or `redis`. |
| `storage.memory.maxSize` | `EMBRR__STORAGE_MEMORY_MAX_SIZE` | `512MiB` | Total size of all secrets in memory. At least `limits.maxSecretSize`. |
| `storage.redis.url` | `EMBRR__STORAGE_REDIS_URL` | empty | `redis://` or `rediss://` URL, with password and database. Required for `redis`. |
| `storage.redis.keyPrefix` | `EMBRR__STORAGE_REDIS_KEY_PREFIX` | `embrr:` | Prefix of every key embrr writes. |
| `limits.maxSecretSize` | `EMBRR__LIMITS_MAX_SECRET_SIZE` | `26MiB` | Largest secret the server stores, after encryption. |
| `limits.defaultTTL` | `EMBRR__LIMITS_DEFAULT_TTL` | `24h` | Lifetime of a secret when the client sets none. |
| `limits.maxTTL` | `EMBRR__LIMITS_MAX_TTL` | `168h` | Longest lifetime a client may set. |

Sizes take a plain number of bytes or a unit: `20MB`, `26MiB`, `1GiB`. Durations are Go durations: `90m`, `24h`. The shortest lifetime is always one minute. embrr checks the values at startup and refuses to start on a bad one, like a default TTL above the maximum.

## Storage

**memory** is the default. Secrets live in the server process and nothing touches the disk. A restart or crash deletes every secret that was not read yet, and links to them answer as if they were viewed. `storage.memory.maxSize` caps the memory secrets take. When it is full the server refuses new secrets with `507` until others are read or expire. One process only: two embrr processes do not see each other's secrets.

**redis** keeps secrets in Redis 6.2 or later, or Valkey. They survive a restart of embrr, and several embrr processes behind a load balancer can share one Redis. Redis expires secrets on its own. Whether they survive a restart of Redis depends on its persistence settings. A secret on disk in Redis is still encrypted, but with no persistence there is nothing to leak from a disk at all.

Either way the server holds only the encrypted blob and the SHA-256 of the access token. Reading a secret and deleting it happen in one atomic step.

## Reverse proxy

embrr speaks plain HTTP. Put a reverse proxy with TLS in front of it. Browsers only give the page the Web Crypto API it encrypts with on HTTPS or on `localhost`.

- To serve embrr under a path, like `https://example.com/embrr/`, set `http.baseUrl` to `/embrr` and forward the path unchanged, without stripping the prefix. The web UI and the API both live below the base URL, and share links include it.
- Let request bodies of `limits.maxSecretSize` through. nginx needs `client_max_body_size` raised from its 1 MB default, and a timeout long enough for a large upload on a slow link.
- Do not log the `X-Embrr-Token` header. It is not the key, but it is what lets someone burn a secret.
- Health checks are at `<base URL>/api/healthz/liveness` and `<base URL>/api/healthz/readiness`. Readiness fails when the store does not respond.

Anyone who can reach the server can store a secret. Limit who that is in the proxy or the network if that matters to you.

## Development

Run the server, then the web client's dev server in a second terminal:

```sh
go run ./cmd/embrr-server --config config.toml
pnpm --dir web install
pnpm --dir web dev
```

The web client is on http://localhost:5173 and sends `/api` to the server on port 7478. `VITE_PROXY_TARGET` and `VITE_BASE_URL` in `web/.env.local` point it at another server or base URL. The dev server does not send the server's Content Security Policy, so check changes against a built binary too.

`pnpm --dir web lint`, `pnpm --dir web test` and `pnpm --dir web build` are what CI runs for the web client; `task web:lint`, `task web:test` and `task web:build` do the same.

While the look of the web client is being picked, one build carries `ember` and a few slight variations of it. `?design=<name>` selects one and is remembered: `ember`, `ember-coal`, `ember-amber`, `ember-crisp`, `ember-plain` or `ember-split`. The tab on the edge of the window and the keys 1 to 6 do the same.

## License

[MIT](LICENSE). embrr is an independent implementation inspired by [Only Once Share](https://github.com/dhdtech/ooshare.io).
