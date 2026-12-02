# Protocol

This is the contract between the server, the web client and the CLI. The server stores opaque bytes and never sees a key or plaintext. Everything in "Cryptography" and "Envelope" happens on the client.

The Go implementation is `pkg/secret`, the TypeScript one is `web/src/lib/secret.ts`. Both are tested against `pkg/secret/testdata/vectors.json`, and a change here changes both and the vectors.

## Share link

```
https://example.com/base/s/Kx7mP2nQa81Z?lng=en#iZcjqbPIBnrWwHHkv_KDWeDcUr9hi3A0oMaVbgCVLrg
└──── server URL ─────┘   └─── id ───┘ └lang┘  └──────────────── master key ─────────────┘
```

- **Server URL** is the origin plus `http.baseUrl`. The API of a link is at `<server URL>/api/v1`, so a client needs nothing but the link to open it.
- **id** is 12 base62 characters (`0-9A-Za-z`), picked by the server.
- **`lng`** is optional and sets the language of the page the recipient sees.
- **Master key** is 32 random bytes as unpadded base64url (43 characters). It lives in the fragment, which a browser never sends, and is the only secret in the link.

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

- `text` may be empty when there is a file. A secret with neither is rejected before upload.
- `name` is the file's base name in UTF-8, at most 255 bytes. A reader strips any directory part and falls back to `secret` plus an extension guessed from the MIME type if nothing is left.
- `mime` is ASCII, at most 255 bytes, `application/octet-stream` if unknown.
- A reader rejects an unknown type byte and any length that runs past the end.

## HTTP API

All routes are below `<server URL>/api/v1`. Errors are JSON: `{"error": "message"}`. Every response carries `Cache-Control: no-store`.

The access token travels in the `X-Embrr-Token` header as unpadded base64url (43 characters).

### `GET /config`

Limits a client needs before it uploads. Durations are seconds, sizes are bytes.

```json
{"version": "1.0.0", "maxSecretSize": 27262976, "ttl": {"min": 60, "default": 86400, "max": 604800}}
```

`maxSecretSize` is the largest blob the server takes, so the largest envelope is 29 bytes less.

### `POST /secrets?ttl=<seconds>`

Stores a secret. The body is the blob as `application/octet-stream`, with `X-Embrr-Token` set. `ttl` is optional and falls back to the default.

- `201` `{"id": "Kx7mP2nQa81Z", "expiresAt": "2026-01-02T15:04:05Z"}`
- `400` missing or malformed token, empty body, a body that is not a version 1 blob, a `ttl` that is not an integer or is outside `min`..`max`
- `413` body larger than `maxSecretSize`
- `507` the store is full (in-memory store only)

### `HEAD /secrets/{id}`

Checks that a secret is there without consuming it. Needs `X-Embrr-Token`.

- `200` with `X-Embrr-Expires-At` (RFC 3339)
- `404` no such secret, already viewed, expired, or wrong token

### `GET /secrets/{id}`

Returns the blob as `application/octet-stream` and deletes it in the same step. Needs `X-Embrr-Token`. Two requests racing for one secret get one `200` and one `404`.

- `200` the blob, with `X-Embrr-Expires-At`
- `404` no such secret, already viewed, expired, or wrong token. A wrong token leaves the secret in place.

### Health

`GET <server URL>/api/healthz/liveness` answers `200` while the process runs. `GET <server URL>/api/healthz/readiness` answers `200` when the store responds and `503` when it does not.
