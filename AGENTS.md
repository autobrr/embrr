# AGENTS.md

Guidance for AI coding agents (Claude Code, Codex, Cursor, etc.) working on embrr, a self-hosted service for sharing a secret once: text or a file, encrypted in the client, deleted from the server when it is read.

## Commands

- Go version is the `go` line in `go.mod`. Build the server with `go build -o bin/embrr-server ./cmd/embrr-server` and the CLI with `go build -o bin/embrr ./cmd/embrr`. Run the server with `./bin/embrr-server --config config.toml`.
- Tests: `go test ./...` runs everything CI runs. Redis is faked with miniredis, so no Docker is needed. Run a single test with `go test -run TestName ./internal/<pkg>/`. `task test`, `task lint` and `task build` wrap the same commands.
- Frontend scripts live in `web/package.json` (`dev`, `build`, `lint`, `test`); run them as `pnpm --dir web <script>`. `pnpm --dir web dev` serves on 5173 and proxies `/api` to the Go server on 7478. `build` runs `tsc` and is the frontend's type check. `test` is Vitest under Node, with the tests in `web/test/`. `task build` builds the web client before the server; `task build:server` alone embeds whatever `web/dist` holds.

## Architecture

- Two binaries. `cmd/embrr-server` is the server with the web client embedded; its command line is `internal/servercmd` and `internal/application` wires config, logger, store and HTTP server. `cmd/embrr` is the CLI, which talks to any server over the HTTP API. Its command line is `internal/clientcmd`, on the HTTP client in `internal/client` and on `pkg/secret`. Its `update` command is `internal/update`, which finds the CLI's archive by the name and layout `.goreleaser.yaml` gives it, so changing those breaks `update` for every CLI already installed. Each `main.go` only calls into `internal/`.
- `docs/protocol.md` is the contract between the server, the web client and the CLI: the share link, the key derivation, the blob and envelope formats, and the HTTP API. Read it before touching any of them.
- The server is zero-knowledge. It stores a blob it cannot read and the hash of an access token. It never receives a key, a file name or a MIME type, and it never logs a request body or the `X-Embrr-Token` header.
- `pkg/secret` is the Go side of the protocol (derive, seal, open, envelope, share link). The CLI uses it; the server uses only what needs no key: `ValidBlobHeader`, `ParseToken` and `Token.Hash`, and `ValidID`. `web/src/lib/secret.ts` is the same thing in TypeScript on Web Crypto. Both run against `pkg/secret/testdata/vectors.json`, which `go test ./pkg/secret -run TestVectors -update` regenerates; never edit it by hand.
- `internal/store/` holds the `Store` interface, the `Secret` type and the store errors, with the adapters below it: `memory` (default, one process, gone on restart) and `redis`. `Take` hands a secret to one caller and no more: the memory store reads and deletes under one lock, the Redis store claims the secret in a script, reads it, then deletes it, so that a lost reply can be retried. A new backend is a new adapter behind the same interface, picked by `storage.type` in `internal/application`, and has to pass the shared suite in `internal/store/storetest`.
- The resource limits live in `internal/http/`: the request rate per client (`ratelimit.go`), the unread bytes a client has stored (`quota.go`), its transfers in progress and the byte budget for bodies in flight (`limits.go`), deadlines that move with a transfer's progress (`pace.go`) and the connection cap (`listener.go`). They count in the process, by `limiterKey(r)`. Their state is bounded or drops idle entries, and the quota keeps a keyed hash of the client, never its address. Every per-client limit turns off with `0`; the byte budget is always on. An upload reserves the budget as its buffer grows in `readBody`, never by the size it declares, so a request that sends headers and no body holds one small buffer. A download runs every check before `Take`: the rate and the transfers before `Peek`, so they answer the same for any id, and the budget after it, so only a request with the right token can tell that a secret exists. A new check on that path keeps the order.
- `internal/http/` is a thin chi/v5 layer. All API routes sit under `/api/v1/` below `http.baseUrl`. `web.go` serves the files of the web build, and the index page for any other path, so a new page in the web client needs no route in Go.
- `web/dist/` is embedded in the server binary, and its `index.html` is rendered as a Go template once at startup: `{{.BaseUrl}}` in `<base href>`, and `{{.Config}}`, a JSON block the web client reads when it starts. The build points at its own files with relative URLs only, so one build runs under any `http.baseUrl`.
- The web client is React with TanStack Router, Tailwind CSS 4 and react-i18next. `internal/http/middleware.go` serves it with a CSP of `script-src 'self'; style-src 'self'`: no inline script or style, so a library that injects a `<style>` tag at runtime is out (the toast is our own for that reason). React's `style` prop is fine. Pages read the config from the `embrr-config` block, never from `GET api/v1/config`, and build URLs with `baseUrl()` from `web/src/utils/utils.ts`.
- Every UI string is a `t()` call. The English files in `web/src/i18n/locales/en/` are the source; a new key goes into all six languages in the same change, and `web/test/locales.test.ts` fails when one lacks a key or a placeholder.
- Config is koanf in `internal/config/`: defaults, then a TOML file, then `EMBRR__` env vars (`_FILE` reads a value from a file). A new config key needs an env var entry and a row in the README's variable table.

## Code Style

- Wrap errors with `github.com/pkg/errors` and return them; log through the injected `zerolog.Logger` with values in typed fields and a constant message.
- There is no `internal/domain/` yet: the few shared types and errors live in `internal/store/`, next to the one interface every adapter implements. Elsewhere each consumer declares a small unexported interface listing just the methods it calls, and constructors take positional arguments and return concrete structs.
- Comment the *why*: invariants, workarounds (link the upstream issue), deliberate deviations. Leave code that reads plainly uncommented, and keep edit history in the commit message.
- Tests sit next to the code (`*_test.go`) and use testify `assert`/`require`.

## Deliberate trade-offs

Decided behaviour that can read as an oversight. Keep it when changing nearby code, and change it only together with this list.

- **One binary, one version.** The web client is embedded in the server binary and ships with it, so the API and the UI never run at different versions. The CLI is the only client that can be older or newer than its server, so a protocol change that breaks it bumps the blob version or the API version.
- **A wrong token is a 404.** The server answers the same for a secret that is gone and a token that does not match, so an id alone tells nothing. A wrong token never consumes the secret.
- **A claimed secret is never handed out twice.** The Redis store gives a claim back only when its own read failed, so nobody got the secret. A claim it cannot give back expires with the secret after a grace period: losing a secret is the lesser harm than opening it twice.
- **A page load does not consume.** The view page fetches the secret only after the visitor asks for it, because chat apps and mail scanners open links on their own.
- **The CLI reads stdin only when it has to.** `create` reads text from stdin only when there is no `--file`, or for `--text -`, so a script that inherits an open stdin does not hang.
- **A viewed secret is never lost to a failed write.** `view` falls back to a temp file and reports it, because the server has already deleted the secret.
- **A sender's dot name is saved with a `_` in front.** `view` saves `.env` as `_.env`, in the working directory or an `--output` directory, and says so on stderr, because `.bash_profile` in a home directory is code the next shell runs. The file is not refused, since `.env` is a normal thing to send. `--output` with an exact path keeps the name the user typed, and `--json` reports the sent name in `name` and the real `path`.
- **A refusal never consumes.** A download is checked against every limit before the store deletes the secret, and one the server cannot serve now gets `429` or `503` and leaves the secret in place. The CLI asks `HEAD` for the size before it downloads, for the same reason.
- **Limits are per process and per address.** Nothing about the limits is shared through Redis: several embrr processes each count on their own, a restart starts over, and everyone behind a proxy missing from `http.trustedProxies` shares one address. The store stays the authority on its own size and answers `507` when full.
- **The byte budget refuses, it does not queue.** A request that does not fit gets `503` with `Retry-After` at once, so a waiting client holds no connection and knows when to try again.
- **A slow transfer is cut, but only a hopeless one.** An upload or download that stalls for a minute, or averages under 4 KiB/s after its first minute, loses its connection, even a download whose secret is then lost. The rate is that low because the loss is permanent and a 2G link moves about 15 KB/s. Raising it does not protect the byte budget, which an attacker holds by sending fast and starting over.
- **A secret counts at least 4 KiB toward its client's quota.** It bounds how many secrets one address can make the server track, at the cost of a client with many tiny unread secrets reaching its quota sooner.
- **`update` replaces only a release binary.** A binary in `/usr/bin` came from a package and is updated with the new package, so the package manager does not go on listing the old version, and a binary GoReleaser did not build has no release to compare with. Both are refused before GitHub is asked.
- **No accounts.** Anyone who can reach the server can store a secret. Limiting who that is belongs to the network or the reverse proxy in front.

## Pull Requests

- Branch from and target `main`. PRs are squash-merged, so the PR title becomes the commit: use Conventional Commits (`feat(store): ...`, `fix(web): ...`, `chore(deps): ...`).
- Keep diffs focused; split backend and frontend changes into separate PRs when practical.
- Fill in `.github/pull_request_template.md` and delete sections that don't apply. Answer the **AI disclosure** section truthfully: what was AI-generated and which model or tool.
- AI usage belongs only in that disclosure section. Commit messages and PR descriptions carry no AI attribution: no `Co-Authored-By: Claude` trailer, no "Generated with ..." line.
