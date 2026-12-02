# Protocol

This is the contract between the server, the web client and the CLI. The server stores opaque bytes and never sees a key or plaintext. Everything in "Cryptography" and "Envelope" happens on the client.

The Go implementation is `pkg/secret`, the TypeScript one is `web/src/lib/secret.ts`. Both are tested against `pkg/secret/testdata/vectors.json`, and a change here changes both and the vectors.

## Share link

```
https://example.com/base/s/Kx7mP2nQa81Z?lng=en#iZcjqbPIBnrWwHHkv_KDWeDcUr9hi3A0oMaVbgCVLrg
└──── server URL ─────┘   └─── id ───┘ └lang┘  └──────────────── master key ─────────────┘
```

- **Server URL** is the origin plus `http.baseUrl`. The API of a link is at `<server URL>/api/v1`, so a client needs nothing but the link to open it.
- **id** is 12 base62 characters (`0-9A-Za-z`), picked by the server at random with every character equally likely.
- **`lng`** is optional and sets the language of the page the recipient sees. It is a language tag like `en` or `pt-BR`. A reader drops a value that is not one and opens the link without it.
- **Master key** is 32 random bytes as unpadded base64url (43 characters). It lives in the fragment, which a browser never sends, and is the only secret in the link.

A reader splits a link at the last `/s/` in its path: what comes before it, without a trailing slash, is the server URL. It rejects a link that is not `http` or `https`, has no `/s/`, or whose id or key is malformed. A key, and the access token below, is malformed unless it is exactly 43 characters of the base64url alphabet that decode to 32 bytes with the unused trailing bits zero, so every key has one spelling.

## Cryptography

All derivations are HKDF-SHA-256 over the master key with an empty salt and a 32 byte output.

| Value          | `info`                | Use                                             |
|----------------|-----------------------|-------------------------------------------------|
| Encryption key | `embrr/v1/encryption` | AES-256-GCM key for the envelope                |
| Access token   | `embrr/v1/access`     | Sent to the server to prove the link is in hand |

The stored blob is:

```
┌─────────┬───────────┬───────────────────────────────┐
│ version │   nonce   │  AES-256-GCM ciphertext + tag │
│ 1 byte  │ 12 bytes  │  envelope length + 16 bytes   │
└─────────┴───────────┴───────────────────────────────┘
```

- `version` is `0x01`. A client rejects any other value.
- The smallest version 1 blob is 30 bytes: the 29 bytes of version, nonce and tag around an envelope of at least its type byte. The server turns away anything shorter or with another version byte, which it can tell without a key.
- `nonce` is random per secret.
- The additional authenticated data is the version byte alone (`0x01`).

The master key is random per secret, so a blob only ever decrypts with its own link.

The access token keeps a secret from being burned by someone who has the id but not the key: a guessed id, or a link that lost its fragment on the way. The server stores only the SHA-256 of the token.

## Envelope

The plaintext that goes into AES-GCM. Integers are big-endian.

```
Text:         0x00 │ text (UTF-8, to the end)
Text + file:  0x01 │ text_len u32 │ text │ name_len u16 │ name │ mime_len u8 │ mime │ file (to the end)
```

- `text` is valid UTF-8. It may be empty when there is a file. A secret with neither is rejected before upload.
- `name` is the file's base name in UTF-8, at most 255 bytes.
- `mime` is printable ASCII (`0x20`..`0x7e`), at most 255 bytes, `application/octet-stream` if unknown.
- A writer rejects what breaks these rules. A reader rejects only an unknown type byte and any length that runs past the end, and repairs the rest: the secret is already deleted from the server when the envelope is decoded, so a rejection would lose it.
- A reader sanitises `name` before it is used: each run of invalid UTF-8 bytes becomes one U+FFFD, a leading byte-order mark is kept, everything up to the last `/` or `\` is dropped, every control character (below U+0020, and U+007F to U+009F) and every bidi control (U+061C, U+200E, U+200F, U+202A to U+202E, U+2066 to U+2069) becomes `_`, and surrounding whitespace is trimmed. When that leaves an empty name, `.` or `..`, the name is `secret` plus an extension the reader picks from the MIME type (`.bin` when it knows none). The `names` vectors pin this down for the MIME types they use.
- A reader takes a `mime` that is empty or not printable ASCII as `application/octet-stream`.

## HTTP API

All routes are below `<server URL>/api/v1`. Errors are JSON: `{"error": "message"}`, also for an unknown route (`404`) and a wrong method (`405`). Every response carries `Cache-Control: no-store`.

Times are RFC 3339 in UTC with whole seconds, like `2026-01-02T15:04:05Z`.

The access token travels in the `X-Embrr-Token` header as unpadded base64url (43 characters).

The server limits what each client address may do (see the README). Any route below `/api/v1` answers `429` to a client that sent more requests per minute than the server allows. A `429` or `503` carries `Retry-After` in whole seconds when the server knows how long to wait, and a client should not try again sooner. A refusal for a limit never consumes a secret, and never tells a request without the right token whether a secret exists.

### `GET /config`

Limits a client needs before it uploads. Durations are seconds, sizes are bytes.

```json
{"version": "1.0.0", "maxSecretSize": 27262976, "ttl": {"min": 60, "default": 86400, "max": 604800}}
```

`maxSecretSize` is the largest blob the server takes, so the largest envelope is 29 bytes less.

### `POST /secrets?ttl=<seconds>`

Stores a secret. The body is the blob as `application/octet-stream`, with `X-Embrr-Token` set. `ttl` is optional and falls back to the default.

The server checks the token, the `ttl`, the `Content-Length` and its limits before it reads the body. A client that sends `Expect: 100-continue` learns of a refusal without sending the body, which the CLI does. Without it, the refusal arrives while the client is still sending, and the server closes the connection after it.

- `201` `{"id": "Kx7mP2nQa81Z", "expiresAt": "2026-01-02T15:04:05Z"}`
- `400` missing or malformed token, empty body, a body that is not a version 1 blob (see above), a `ttl` that is not an integer or is outside `min`..`max`
- `408` the body stalled for 30 seconds or arrived at less than 25 KB/s on average after the first 30 seconds
- `413` body, or `Content-Length`, larger than `maxSecretSize`
- `429` the client has too many uploads and downloads in progress, with `Retry-After`, or has as many unread secrets stored as the server allows, without one, since that frees up only when someone opens a secret
- `503` the server holds as many bytes of uploads and downloads as it may, with `Retry-After`. An upload without `Content-Length` counts as `maxSecretSize`. The answer can also come after the server has read part of the body, when the room ran out while the upload arrived.
- `507` the store is full: the in-memory store is at `storage.memory.maxSize`, Redis is at its `maxmemory`, or the server counts as many unread secrets as it can

### `HEAD /secrets/{id}`

Checks that a secret is there without consuming it. Needs `X-Embrr-Token`.

- `200` with `X-Embrr-Expires-At` (RFC 3339) and `Content-Length`, the size of the blob a `GET` would send. A client with a size limit checks it here, before the `GET` deletes the secret.
- `400` missing or malformed token
- `404` no such secret, already viewed, expired, or wrong token. An id that is not 12 base62 characters is a `404` too.

### `GET /secrets/{id}`

Returns the blob as `application/octet-stream` and deletes it. Needs `X-Embrr-Token`. Two requests racing for one secret get one `200` and one `404`. A secret is handed out at most once: when the response does not reach the client, the link does not open again.

Every refusal below comes before the server deletes the secret, so the link still opens later.

- `200` the blob, with `X-Embrr-Expires-At`
- `400` missing or malformed token
- `404` no such secret, already viewed, expired, or wrong token. A wrong token leaves the secret in place.
- `429` the client has too many uploads and downloads in progress, with `Retry-After`. It comes before the server looks for the secret, so it is the same for any id.
- `503` the server holds as many bytes of uploads and downloads as it may and has no room for this secret, with `Retry-After`. Only a request with the right token gets it.

### Health

`GET <server URL>/api/healthz/liveness` answers `200` while the process runs. `GET <server URL>/api/healthz/readiness` answers `200` when the store responds and `503` when it does not, or when the server is shutting down. Both answer in plain text.
