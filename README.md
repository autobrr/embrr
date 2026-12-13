# embrr

Share a secret once. Text or a file is encrypted in your browser or terminal, stored on the server as bytes it cannot read, and deleted the moment it is opened.

![The embrr start page with the secret editor, file attachment button and expiry selector](docs/screenshots/start-page.png)

* end-to-end encrypted with AES-256-GCM, the key never leaves the link
* one view, then it is gone, or it expires on its own
* single server binary with the web UI embedded, in English, Chinese, Spanish, Hindi, Arabic and Portuguese
* CLI for scripts and CI
* in-memory or Redis storage

**Quantum-resistant encryption.** For each secret, the browser or CLI generates a random 256-bit master key and derives an AES-256-GCM encryption key from it. [NIST expects AES-256 to resist known quantum attacks](https://csrc.nist.gov/projects/post-quantum-cryptography/faqs).

The master key travels in the part of the link after `#`, so embrr needs no public-key exchange to share it. Anyone with the full link can open an unread, unexpired secret. Use a private channel you trust to send the link.

See [docs/protocol.md](docs/protocol.md) for the link format, encryption details and API.

## Install

Release archives for Linux, macOS, Windows and FreeBSD on amd64 and arm64 are on the [releases page](https://github.com/autobrr/embrr/releases). The `embrr-server` archives hold the server, which has the web UI built in, and the `embrr` archives hold the [CLI](#cli). The CLI also comes as `deb`, `rpm`, `apk` and Arch Linux packages.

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
| `http.trustedProxies` | `EMBRR__HTTP_TRUSTED_PROXIES` | loopback and private ranges | Addresses and CIDR ranges of the reverse proxies whose `X-Forwarded-For` and `X-Forwarded-Proto` embrr believes. Comma-separated in the env var. See [Reverse proxy](#reverse-proxy). |
| `http.shutdownDelay` | `EMBRR__HTTP_SHUTDOWN_DELAY` | `0s` | How long readiness fails after a stop signal while embrr still serves, so a load balancer stops sending first. See [Shutdown](#shutdown). |
| `http.shutdownTimeout` | `EMBRR__HTTP_SHUTDOWN_TIMEOUT` | `30s` | How long requests in flight get to finish after that. At least `1s`. A download cut off is a lost secret. |
| `http.maxConnections` | `EMBRR__HTTP_MAX_CONNECTIONS` | `1024` | Connections open at once, from all clients. Past it new connections wait until one closes. `0` for no cap. See [Limits](#limits). |
| `logs.level` | `EMBRR__LOGS_LEVEL` | `info` | `trace`, `debug`, `info`, `warn` or `error`. `info` logs each request, `debug` adds health checks. See [What embrr logs](#what-embrr-logs). |
| `logs.path` | `EMBRR__LOGS_PATH` | empty | Directory for `embrr.log`. Empty logs to stderr only. |
| `logs.maxSize` | `EMBRR__LOGS_MAX_SIZE` | `50` | Size in MB at which the log file rotates. |
| `logs.maxBackups` | `EMBRR__LOGS_MAX_BACKUPS` | `3` | Rotated log files to keep. |
| `storage.type` | `EMBRR__STORAGE_TYPE` | `memory` | `memory` or `redis`. |
| `storage.memory.maxSize` | `EMBRR__STORAGE_MEMORY_MAX_SIZE` | `512MiB` | Total size of all secrets in memory, plus 256 bytes per secret. At least `limits.maxSecretSize`. |
| `storage.redis.url` | `EMBRR__STORAGE_REDIS_URL` | empty | `redis://` or `rediss://` URL, with password and database. Required for `redis`. |
| `storage.redis.keyPrefix` | `EMBRR__STORAGE_REDIS_KEY_PREFIX` | `embrr:` | Prefix of every key embrr writes. |
| `limits.maxSecretSize` | `EMBRR__LIMITS_MAX_SECRET_SIZE` | `26MiB` | Largest secret the server stores, after encryption. With `redis`, at most 512 MiB less 56 bytes. |
| `limits.defaultTTL` | `EMBRR__LIMITS_DEFAULT_TTL` | `24h` | Lifetime of a secret when the client sets none. |
| `limits.maxTTL` | `EMBRR__LIMITS_MAX_TTL` | `168h` | Longest lifetime a client may set. |
| `limits.maxInFlight` | `EMBRR__LIMITS_MAX_IN_FLIGHT` | 8 × `limits.maxSecretSize` | Bytes of uploads and downloads the server holds in memory at once. Always on, at least `limits.maxSecretSize`. See [Limits](#limits). |
| `limits.client.requestsPerMinute` | `EMBRR__LIMITS_CLIENT_REQUESTS_PER_MINUTE` | `120` | API requests one client may make per minute, in a burst of as many. `0` turns it off. See [Limits](#limits). |
| `limits.client.maxStored` | `EMBRR__LIMITS_CLIENT_MAX_STORED` | 4 × `limits.maxSecretSize` | Bytes of unread secrets one client may have stored, each counted as at least 4 KiB. `0` turns it off, any other value is at least `limits.maxSecretSize`. |
| `limits.client.maxTransfers` | `EMBRR__LIMITS_CLIENT_MAX_TRANSFERS` | `4` | Uploads and downloads one client may have in progress at once. `0` turns it off. |

Sizes take a plain number of bytes or a unit: `20MB`, `26MiB`, `1GiB`. Durations are Go durations: `90m`, `24h`. The shortest lifetime is always one minute. embrr checks the values at startup and refuses to start on a bad one, like a default TTL above the maximum.

## Limits

embrr limits what one client can make it do. A client is an address, and an IPv6 address counts by its /64, the smallest block a provider hands out. Each limit below answers `429`, and each turns off with `0`, for a reverse proxy that already does the job. A refusal never consumes a secret, and a download is checked against every limit before the server deletes it.

- `limits.client.requestsPerMinute` is the rate of API requests. Health checks and the web UI's files do not count. embrr keeps the count of up to 65536 clients that were active within the last minute. Past that, clients it has not seen yet share one count until the others go quiet.
- `limits.client.maxStored` is how much a client may have stored that nobody has opened yet, so one client cannot fill the store for everyone. A secret stops counting when it is viewed, by anyone, or expires. Each counts at least 4 KiB, or `limits.maxSecretSize` when that is smaller, so one address holds at most 26624 unread secrets at the defaults. The answer over it says what the limit is and has no `Retry-After`, since nobody knows when a secret will be opened. embrr counts up to 262144 unread secrets across all clients, and past that answers `507` as for a full store.
- `limits.client.maxTransfers` is the number of uploads and downloads a client has in progress at once, so one client cannot take the whole of `limits.maxInFlight`.

`limits.maxInFlight` caps the bytes of all uploads and downloads in memory together, from every client. An upload has to fit when it arrives, by its `Content-Length` or by `limits.maxSecretSize` when it sends none. It then reserves its bytes as they come in, so a client that declares a large body and sends nothing holds 16 KiB of the budget and not the size it declared. A download reserves the size of the secret before the server deletes it. A request that does not fit gets `503` with `Retry-After` and is not queued, and a download refused this way leaves the secret in place. An upload can also get the `503` part way through, when the room it saw on arrival went to other requests first. This limit is always on.

An upload or a download that moves no byte for a minute is cut, and so is one that averages less than 4 KiB/s once it has run for a minute. The rate is low on purpose, so a 2G link at 15 KB/s still gets its secret: it only ends a transfer that would never finish, and a 26 MiB secret has just under two hours. A cut upload answers `408`. A cut download is a lost secret, since the server deleted it when it started sending.

`http.maxConnections` caps the connections open at once. Past it embrr stops accepting, and a new connection waits in the kernel's backlog until another closes, or is refused once the backlog is full. A connection that sends no request goes after 10 seconds, and an idle keep-alive connection after 2 minutes. Health checks wait in the same backlog, so a load balancer may see readiness fail while embrr is at the cap. Each connection costs a few KiB beyond what its request holds.

The memory embrr needs is the store (`storage.memory.maxSize`, none with Redis), plus about twice `limits.maxInFlight` while uploads grow their buffers and the garbage collector catches up, plus about 30 MiB for the process itself, plus up to 40 MiB for the counts of the limits when attackers with many addresses fill them. With the defaults that is 512 MiB + 2 × 208 MiB + 30 MiB, a little under 1 GiB. Lower `limits.maxInFlight` on a small machine: it costs waiting clients, not secrets.

The limits count by the client address embrr works out (see [Reverse proxy](#reverse-proxy)). Behind a proxy that is not in `http.trustedProxies`, every request comes from the proxy's address, so all users share one set of limits and one busy user locks out the rest. The `client` field of the access log shows which address embrr counts: if it is always the proxy's, fix `http.trustedProxies`.

The limits live in the server process. They start over when it restarts, and several embrr processes count on their own, also when they share one Redis: a client gets each limit once per process, and a secret one process stored and another handed out counts until it expires. embrr does not keep the client addresses of stored secrets: the count of a client is filed under a hash of its address with a key made at startup.

## Storage

**memory** is the default. Secrets live in the server process and nothing touches the disk. A restart or crash deletes every secret that was not read yet, and links to them answer as if they were viewed. `storage.memory.maxSize` caps what the store counts: each secret's size plus 256 bytes for its entry, so many small secrets fill it too. The process needs memory beyond it, for uploads and downloads in flight and the runtime: see [Limits](#limits). When it is full the server refuses new secrets with `507` until others are read or expire. One process only: two embrr processes do not see each other's secrets.

**redis** keeps secrets in Redis 6.2 or later, or Valkey. They survive a restart of embrr, and several embrr processes behind a load balancer can share one Redis. Redis expires secrets on its own. Whether they survive a restart of Redis depends on its persistence settings. A secret on disk in Redis is still encrypted, but with no persistence there is nothing to leak from a disk at all.

Give Redis a `maxmemory` and `maxmemory-policy noeviction`, as the compose example does. With an evicting policy like `allkeys-lru`, one client that uploads large secrets makes Redis delete other people's secrets before anyone read them: at `maxmemory 100mb`, six 26 MiB uploads evicted one. Every secret has a TTL, so the `volatile-*` policies evict them too. With `noeviction` a full Redis refuses new secrets instead, and embrr answers `507` until secrets are read or expire, as the memory store does. Secrets can still be read from a full Redis. embrr reads the policy at startup, with `CONFIG GET` or from `INFO memory` where a managed Redis refuses `CONFIG`, and logs a warning when it is not `noeviction`.

embrr takes a secret from Redis in three steps: it claims the secret, reads it, then deletes it. From the claim on, every other request for it answers `404`, so a secret is handed out at most once. When the read fails after the claim, embrr gives the claim back and the link opens again. When that fails too, because Redis stays unreachable or embrr stops at that moment, nobody gets the secret: it stays claimed for a grace period of at least a minute, longer when the Redis timeouts are long, and then Redis deletes it.

Either way the server holds only the encrypted blob and the SHA-256 of the access token. Of two requests racing for one secret, exactly one gets it.

## Shutdown

On `SIGINT` or `SIGTERM` readiness answers `503` at once. embrr goes on serving for `http.shutdownDelay`, then stops taking requests and gives the ones in flight `http.shutdownTimeout` to finish. Whatever is still running after that is cut off. A cut upload fails and the client can send it again, but a cut download is a lost secret: the server deletes a secret as it starts sending it, so the link answers as viewed. Give the timeout room for the largest secret on a slow link. Behind a load balancer, set the delay to a few of its health check intervals, and make the time your orchestrator waits before it kills the process longer than both together: Docker waits 10 seconds by default and Kubernetes 30. A second signal ends the process at once.

## What embrr logs

At `info` embrr logs one line per request once it is done: a request id, the method, the route pattern, the status, the bytes read and written, the duration and the client address. The route pattern is the route the request matched, like `/api/v1/secrets/{secretID}`, and never the path itself, which holds the secret's id. The query, the headers and the body are never logged, so neither the access token nor the blob reaches the log. Health checks log at `debug`, and `warn` logs no requests at all.

Each response carries its request id in `X-Request-Id`. embrr takes the id from a request only when it comes from a trusted proxy and is at most 64 letters, digits, `.`, `_` or `-`, so a proxy that sets the header shares its ids with embrr's log. Otherwise embrr makes a new one.

## Reverse proxy

embrr speaks plain HTTP. Put a reverse proxy with TLS in front of it. Browsers only give the page the Web Crypto API it encrypts with on HTTPS or on `localhost`.

- To serve embrr under a path, like `https://example.com/embrr/`, set `http.baseUrl` to `/embrr` and forward the path unchanged, without stripping the prefix. The web UI and the API both live below the base URL, and share links include it.
- Let request bodies of `limits.maxSecretSize` through. nginx needs `client_max_body_size` raised from its 1 MB default, and a timeout long enough for a large upload on a slow link.
- embrr believes `X-Forwarded-For` and `X-Forwarded-Proto` only from the peers in `http.trustedProxies`, and ignores them from everyone else. It walks `X-Forwarded-For` from the right past the trusted addresses, so entries a client adds on its own are skipped. The client address is what the access log shows, and `X-Forwarded-Proto: https` makes embrr send `Strict-Transport-Security`. The default trusts `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` and `fc00::/7`, which covers a proxy on the same host, in a Docker network or on the LAN. If clients on those networks can reach embrr without going through the proxy, they can set their own address: narrow the list to the proxy's address. The same goes for a published Docker port that untrusted clients reach directly, since Docker can show them as its bridge gateway.
- Do not log the `X-Embrr-Token` header. It is not the key, but it is what lets someone burn a secret.
- Health checks are at `<base URL>/api/healthz/liveness` and `<base URL>/api/healthz/readiness`. Readiness fails when the store does not respond and from the moment embrr is told to stop.

Anyone who can reach the server can store a secret. Limit who that is in the proxy or the network if that matters to you.

## CLI

`embrr` is a command line client for any embrr server. It encrypts on your machine like the web client does, and a link made by one opens in the other.

### Install

```sh
go install github.com/autobrr/embrr/cmd/embrr@latest
```

Release binaries for Linux, macOS, Windows and FreeBSD are on the [releases page](https://github.com/autobrr/embrr/releases), in the `embrr_` archives. For Linux the same page has `deb`, `rpm`, `apk` and Arch Linux packages, which install `/usr/bin/embrr`:

```sh
sudo apt install ./embrr_*_linux_amd64.deb
sudo dnf install ./embrr_*_linux_amd64.rpm
sudo apk add --allow-untrusted ./embrr_*_linux_amd64.apk
sudo pacman -U ./embrr_*_linux_amd64.pkg.tar.zst
```

The packages install shell completions for bash, zsh and fish, and the archives carry them in `completions/`. With `go install`, `embrr completion bash|zsh|fish|powershell` prints the script for your shell, for example:

```sh
embrr completion bash > ~/.local/share/bash-completion/completions/embrr
```

### Update

```sh
embrr update
embrr update --check
```

`update` downloads the latest release for your system from GitHub, checks the archive against the release's `checksums.txt` and puts the new binary in place of the one you ran. The new binary is written next to the old one and renamed over it, so an update that fails leaves the old one as it was. On Windows the old binary moves aside to `embrr.exe.old`, and the next update removes it. `--check` only says whether there is a newer release.

Only a binary from a release archive updates itself. A package's `/usr/bin/embrr` is updated by installing the new package, so the package manager knows which version you have, and a binary built from source or with `go install` is built again. `update` says so and changes nothing.

The checksum catches a broken download, but `checksums.txt` comes from the same release as the archive. To check that an archive was built by this repository's release workflow, run `gh attestation verify <file> --repo autobrr/embrr` on it.

### Server

There is no default server. `create` takes it from, in this order:

1. `--server https://example.com/embrr`
2. the `EMBRR_SERVER` environment variable
3. `server = "https://example.com/embrr"` in `config.toml` in the `embrr` folder of your user config directory (`~/.config/embrr/config.toml` on Linux), or in the file `--config` names

The server URL is the origin plus the base path, if the server has one. `view` needs no setting, because the link carries the server.

### Create

```sh
embrr create --ttl 1h < token.txt
pass show db/prod | embrr create
embrr create --file id_ed25519 --ttl 3d
embrr create --text - --file id_ed25519 < passphrase.txt
embrr create --text 'the passphrase is in the vault' --file id_ed25519 --lang pt-BR
```

A secret given as `--text` shows in `ps` to every user of the machine while `embrr` runs, and stays in your shell history. Pipe it in or redirect a file instead. A link holds the key, so the same goes for `view`.

- Text comes from `--text`, or from stdin when stdin is not a terminal. `--text -` forces stdin. Text is kept byte for byte, so the newline that `echo` adds stays in the secret: use `printf` or `echo -n` to leave it out. With `--file`, stdin is read only for `--text -`.
- `--file` attaches one file. Its name is the base name, and its type comes from the extension or the content.
- `--ttl` is a Go duration (`30m`, `24h`) and also takes days (`3d`, `1d12h`). The default is the server's, and a value outside the server's range is refused before anything is uploaded. A secret over the server's size limit is refused before upload too.
- The link is printed on stdout alone, so `url=$(embrr create ...)` captures just the link. On a terminal a short summary goes to stderr. `--quiet` prints only the link and `--json` prints `{"schema":1,"id","url","expiresAt","ttlSeconds","hasFile"}`.

### View

```sh
printf '%s' "$url" | embrr view
pbpaste | embrr view
embrr view 'https://example.com/s/Kx7mP2nQa81Z#...'
embrr view --output ~/Downloads/ "$url"
embrr view --output - "$url" > out.bin
embrr view --peek "$url"
```

The server deletes a secret when it hands it over, so a link opens once. Text goes to stdout. On a terminal, control characters in the text are shown escaped (`\x1b`) so the terminal does not act on them, and a line on stderr says so. Piped or redirected, the text is byte for byte. A file is saved with mode 0600 under its own name in the current directory, or where `--output` says: a directory, an exact path, or `-` for raw bytes on stdout (the text then goes to stderr). A file that already exists is never overwritten: the new one is numbered (`report (1).pdf`), unless `--force` is set.

A name the sender picked that starts with a dot is saved with a `_` in front (`.env` becomes `_.env`), because in your home directory `.bash_profile` or `.npmrc` is a file other programs read and run; `view` says so on stderr, and `--output` with an exact path saves the file under the name you give. On Windows, a name that is a device name (`CON`, `NUL.txt`) gets a `_` in front, the characters `<>:"|?*` become `_`, and trailing dots and spaces are dropped.

If the file cannot be written where it should go, it is saved in the temp directory and the path is printed, because the secret cannot be fetched again.

`--max-size` is the largest secret `view` downloads, 256 MiB unless set, written like the server's sizes (`64MiB`, `1GiB`). It keeps a link to a hostile server from filling memory. `view` asks for the size before it downloads, so a secret over the limit stays on the server and opens with a larger `--max-size`. A server that sends more than it announced is cut off at the limit too, but then the secret is gone.

`--peek` only checks that the secret is still there and when it expires, without using it up. `--json` prints `{"schema":1,"text","file":null|{"path","name","mime","size"}}`.

### Scripts and CI

```sh
url=$(printf '%s' "$TOKEN" | embrr create --ttl 1h --json | jq -r .url)
printf '%s' "$url" | embrr view > token.txt
```

When the server turns a request away because it is busy or the address is over one of its [limits](#limits), the error says so and says when to try again, if the server told it. Neither `create` nor `view` tries again on its own, and a download that was turned away leaves the secret on the server.

Exit codes: `0` success, `1` runtime or API error (server unreachable, secret not found, already viewed or expired), `2` usage error (bad flag, no server set, malformed link). Errors are one line on stderr. Colour is used only on a terminal and `NO_COLOR` turns it off.

## Development

Run the server, then the web client's dev server in a second terminal:

```sh
go run ./cmd/embrr-server --config config.toml
pnpm --dir web install
pnpm --dir web dev
```

The web client is on http://localhost:5173 and sends `/api` to the server on port 7478. `VITE_PROXY_TARGET` and `VITE_BASE_URL` in `web/.env.local` point it at another server or base URL. The dev server does not send the server's Content Security Policy, so check changes against a built binary too.

`pnpm --dir web lint`, `pnpm --dir web test` and `pnpm --dir web build` are what CI runs for the web client; `task web:lint`, `task web:test` and `task web:build` do the same.

## License

[MIT](LICENSE). embrr is an independent implementation inspired by [Only Once Share](https://github.com/dhdtech/ooshare.io).
