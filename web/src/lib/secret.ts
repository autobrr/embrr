// The embrr protocol of docs/protocol.md on Web Crypto: the master key and what is derived from it,
// the blob, the envelope and the share link. It is the TypeScript twin of pkg/secret and runs
// against the same vectors. It touches neither the DOM nor React, so the tests run it under Node.

export const VERSION = 0x01;
export const NONCE_SIZE = 12;
export const TAG_SIZE = 16;

// OVERHEAD is what a blob adds to its envelope: the version, the nonce and the GCM tag.
export const OVERHEAD = 1 + NONCE_SIZE + TAG_SIZE;
export const MIN_BLOB_SIZE = OVERHEAD + 1;

export const KEY_SIZE = 32;
export const ENCODED_KEY_SIZE = 43;

export const MAX_NAME_SIZE = 255;
export const MAX_MIME_SIZE = 255;
export const DEFAULT_MIME = "application/octet-stream";

export const ID_SIZE = 12;
export const ID_ALPHABET = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz";

const INFO_ENCRYPTION = "embrr/v1/encryption";
const INFO_ACCESS = "embrr/v1/access";

const ENVELOPE_TEXT = 0x00;
const ENVELOPE_TEXT_FILE = 0x01;

const FALLBACK_NAME = "secret";
const LINK_PATH_PREFIX = "/s/";
const LANG_PARAM = "lng";

export type SecretErrorCode =
  | "invalidKey"
  | "invalidEnvelope"
  | "emptySecret"
  | "unsupportedVersion"
  | "malformedBlob"
  | "decrypt"
  | "invalidId"
  | "invalidLink"
  | "invalidLang";

export class SecretError extends Error {
  readonly code: SecretErrorCode;

  constructor(code: SecretErrorCode, message?: string) {
    super(message ? `${code}: ${message}` : code);
    this.name = "SecretError";
    this.code = code;
  }
}

export interface EnvelopeFile {
  // name is a base name. decodeEnvelope sanitises it, so it is safe to save a file under.
  name: string;
  mime: string;
  data: Uint8Array;
}

export interface Envelope {
  text: string;
  file?: EnvelopeFile;
}

export interface ShareLink {
  // server is the origin plus the base path, without a trailing slash.
  server: string;
  id: string;
  key: Uint8Array;
  // lang is empty when the link sets none.
  lang: string;
}

const utf8Encoder = new TextEncoder();
// ignoreBOM keeps a leading U+FEFF, which Go keeps too. By default TextDecoder drops it.
const utf8Decoder = new TextDecoder("utf-8", { ignoreBOM: true });

// Web Crypto takes buffers backed by an ArrayBuffer only. Everything here is, but the type of a
// plain Uint8Array leaves room for a SharedArrayBuffer.
const buffer = (bytes: Uint8Array): Uint8Array<ArrayBuffer> =>
  bytes.buffer instanceof ArrayBuffer ? (bytes as Uint8Array<ArrayBuffer>) : new Uint8Array(bytes);

const BASE64URL = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";

const encodeBase64Url = (bytes: Uint8Array): string => {
  let out = "";

  for (let i = 0; i < bytes.length; i += 3) {
    const n = (bytes[i] << 16) | ((bytes[i + 1] ?? 0) << 8) | (bytes[i + 2] ?? 0);
    const chars = Math.min(4, Math.ceil(((bytes.length - i) * 8) / 6));

    for (let c = 0; c < chars; c++) {
      out += BASE64URL[(n >> (18 - 6 * c)) & 63];
    }
  }

  return out;
};

// decodeFixed decodes a key or token: exactly 43 characters of the base64url alphabet whose unused
// trailing bits are zero, so every value has exactly one spelling.
const decodeFixed = (s: string): Uint8Array | null => {
  if (s.length !== ENCODED_KEY_SIZE) {
    return null;
  }

  const out = new Uint8Array(KEY_SIZE);
  let acc = 0;
  let bits = 0;
  let pos = 0;

  for (const ch of s) {
    const v = BASE64URL.indexOf(ch);
    if (v < 0) {
      return null;
    }

    acc = ((acc << 6) | v) & 0xffff;
    bits += 6;

    if (bits >= 8) {
      bits -= 8;
      out[pos++] = (acc >> bits) & 0xff;
    }
  }

  if (pos !== KEY_SIZE || (acc & ((1 << bits) - 1)) !== 0) {
    return null;
  }

  return out;
};

export const generateKey = (): Uint8Array => crypto.getRandomValues(new Uint8Array(KEY_SIZE));

export const formatKey = (key: Uint8Array): string => {
  if (key.length !== KEY_SIZE) {
    throw new SecretError("invalidKey", "wrong length");
  }

  return encodeBase64Url(key);
};

export const parseKey = (s: string): Uint8Array => {
  const key = decodeFixed(s);
  if (!key) {
    throw new SecretError("invalidKey");
  }

  return key;
};

const derive = async (key: Uint8Array, info: string): Promise<Uint8Array> => {
  if (key.length !== KEY_SIZE) {
    throw new SecretError("invalidKey", "wrong length");
  }

  const material = await crypto.subtle.importKey("raw", buffer(key), "HKDF", false, ["deriveBits"]);
  const bits = await crypto.subtle.deriveBits(
    { name: "HKDF", hash: "SHA-256", salt: new Uint8Array(0), info: utf8Encoder.encode(info) },
    material,
    KEY_SIZE * 8
  );

  return new Uint8Array(bits);
};

// deriveEncryptionKey returns the raw AES-256-GCM key for the envelope.
export const deriveEncryptionKey = (key: Uint8Array) => derive(key, INFO_ENCRYPTION);

// deriveAccessToken returns the token for X-Embrr-Token, which proves the link is in hand.
export const deriveAccessToken = async (key: Uint8Array): Promise<string> =>
  encodeBase64Url(await derive(key, INFO_ACCESS));

const aesKey = async (key: Uint8Array, usage: KeyUsage): Promise<CryptoKey> =>
  crypto.subtle.importKey("raw", buffer(await deriveEncryptionKey(key)), "AES-GCM", false, [usage]);

const sealWithNonce = async (key: Uint8Array, envelope: Uint8Array, nonce: Uint8Array): Promise<Uint8Array<ArrayBuffer>> => {
  if (nonce.length !== NONCE_SIZE) {
    throw new SecretError("malformedBlob", "wrong nonce length");
  }

  const ciphertext = await crypto.subtle.encrypt(
    { name: "AES-GCM", iv: buffer(nonce), additionalData: new Uint8Array([VERSION]), tagLength: TAG_SIZE * 8 },
    await aesKey(key, "encrypt"),
    buffer(envelope)
  );

  const blob = new Uint8Array(1 + NONCE_SIZE + ciphertext.byteLength);
  blob[0] = VERSION;
  blob.set(nonce, 1);
  blob.set(new Uint8Array(ciphertext), 1 + NONCE_SIZE);

  return blob;
};

// seal encrypts an encoded envelope under the encryption key derived from key and returns the blob.
export const seal = (key: Uint8Array, envelope: Uint8Array): Promise<Uint8Array<ArrayBuffer>> =>
  sealWithNonce(key, envelope, crypto.getRandomValues(new Uint8Array(NONCE_SIZE)));

// open checks and decrypts a blob and returns the encoded envelope.
export const open = async (key: Uint8Array, blob: Uint8Array): Promise<Uint8Array> => {
  if (blob.length === 0) {
    throw new SecretError("malformedBlob", "empty");
  }

  if (blob[0] !== VERSION) {
    throw new SecretError("unsupportedVersion");
  }

  if (blob.length < MIN_BLOB_SIZE) {
    throw new SecretError("malformedBlob", "too short");
  }

  const aes = await aesKey(key, "decrypt");

  try {
    const plaintext = await crypto.subtle.decrypt(
      { name: "AES-GCM", iv: buffer(blob.subarray(1, 1 + NONCE_SIZE)), additionalData: buffer(blob.subarray(0, 1)), tagLength: TAG_SIZE * 8 },
      aes,
      buffer(blob.subarray(1 + NONCE_SIZE))
    );

    return new Uint8Array(plaintext);
  } catch {
    throw new SecretError("decrypt");
  }
};

// Only the tests seal with a fixed nonce, to compare with the vectors.
export const testing = { sealWithNonce };

const isPrintableASCII = (s: string): boolean => /^[\x20-\x7e]*$/.test(s);

// A lone surrogate has no UTF-8 form; the u flag makes a pair one code point the class misses.
const isWellFormed = (s: string): boolean => !/[\uD800-\uDFFF]/u.test(s);

// envelopeSize is the encoded size of an envelope with these parts, in bytes.
export const envelopeSize = (textBytes: number, file?: { nameBytes: number; mimeBytes: number; size: number }): number =>
  file ? 1 + 4 + textBytes + 2 + file.nameBytes + 1 + file.mimeBytes + file.size : 1 + textBytes;

// encodeEnvelope returns the envelope in its wire form. It rejects an envelope a reader could not
// take, or one with neither text nor a file.
export const encodeEnvelope = (envelope: Envelope): Uint8Array => {
  if (!isWellFormed(envelope.text)) {
    throw new SecretError("invalidEnvelope", "text is not valid UTF-8");
  }

  const text = utf8Encoder.encode(envelope.text);

  if (!envelope.file) {
    if (text.length === 0) {
      throw new SecretError("emptySecret");
    }

    const out = new Uint8Array(1 + text.length);
    out[0] = ENVELOPE_TEXT;
    out.set(text, 1);

    return out;
  }

  if (text.length > 0xffffffff) {
    throw new SecretError("invalidEnvelope", "text is too long");
  }

  const name = utf8Encoder.encode(sanitizeName(envelope.file.name, envelope.file.mime));
  if (name.length > MAX_NAME_SIZE) {
    throw new SecretError("invalidEnvelope", `file name is longer than ${MAX_NAME_SIZE} bytes`);
  }

  const mimeType = envelope.file.mime === "" ? DEFAULT_MIME : envelope.file.mime;
  if (mimeType.length > MAX_MIME_SIZE || !isPrintableASCII(mimeType)) {
    throw new SecretError("invalidEnvelope", "mime type is not printable ASCII of at most 255 bytes");
  }

  const mime = utf8Encoder.encode(mimeType);
  const data = envelope.file.data;

  const out = new Uint8Array(envelopeSize(text.length, { nameBytes: name.length, mimeBytes: mime.length, size: data.length }));
  const view = new DataView(out.buffer);
  let pos = 0;

  out[pos++] = ENVELOPE_TEXT_FILE;
  view.setUint32(pos, text.length);
  pos += 4;
  out.set(text, pos);
  pos += text.length;
  view.setUint16(pos, name.length);
  pos += 2;
  out.set(name, pos);
  pos += name.length;
  out[pos++] = mime.length;
  out.set(mime, pos);
  pos += mime.length;
  out.set(data, pos);

  return out;
};

class EnvelopeReader {
  private pos = 0;
  private readonly data: Uint8Array;

  constructor(data: Uint8Array) {
    this.data = data;
  }

  bytes(n: number, what: string): Uint8Array {
    if (n > this.data.length - this.pos) {
      throw new SecretError("invalidEnvelope", `${what} runs past the end`);
    }

    const out = this.data.subarray(this.pos, this.pos + n);
    this.pos += n;

    return out;
  }

  uint(size: 1 | 2 | 4, what: string): number {
    const b = this.bytes(size, `${what} length`);

    return b.reduce((n, byte) => n * 256 + byte, 0);
  }

  rest(): Uint8Array {
    return this.data.subarray(this.pos);
  }
}

// decodeEnvelope parses an envelope. It rejects only what cannot be parsed: an unknown type byte or
// a length that runs past the end. Everything else is repaired, because the secret is gone from
// the server by the time it is decoded and a rejection would lose it.
export const decodeEnvelope = (data: Uint8Array): Envelope => {
  if (data.length === 0) {
    throw new SecretError("invalidEnvelope", "empty");
  }

  const r = new EnvelopeReader(data.subarray(1));

  switch (data[0]) {
    case ENVELOPE_TEXT:
      return { text: utf8Decoder.decode(r.rest()) };

    case ENVELOPE_TEXT_FILE: {
      const text = r.bytes(r.uint(4, "text"), "text");
      const name = r.bytes(r.uint(2, "name"), "name");
      const mime = r.bytes(r.uint(1, "mime type"), "mime type");

      // Latin-1 keeps every byte one character, so a byte outside printable ASCII fails the check.
      let mimeType = String.fromCharCode(...mime);
      if (mimeType === "" || !isPrintableASCII(mimeType)) {
        mimeType = DEFAULT_MIME;
      }

      return {
        text: utf8Decoder.decode(text),
        file: {
          name: sanitizeName(name, mimeType),
          mime: mimeType,
          data: r.rest(),
        },
      };
    }
  }

  throw new SecretError("invalidEnvelope", `unknown type 0x${data[0].toString(16).padStart(2, "0")}`);
};

// utf8SequenceLength returns the length of the valid UTF-8 sequence at i, or 0. It follows RFC
// 3629 like Go: no overlong forms, no surrogates, nothing above U+10FFFF.
const utf8SequenceLength = (b: Uint8Array, i: number): number => {
  const c = b[i];
  const inRange = (j: number, lo = 0x80, hi = 0xbf) => j < b.length && b[j] >= lo && b[j] <= hi;

  if (c < 0x80) {
    return 1;
  }

  if (c < 0xc2) {
    return 0;
  }

  if (c < 0xe0) {
    return inRange(i + 1) ? 2 : 0;
  }

  if (c < 0xf0) {
    const lo = c === 0xe0 ? 0xa0 : 0x80;
    const hi = c === 0xed ? 0x9f : 0xbf;

    return inRange(i + 1, lo, hi) && inRange(i + 2) ? 3 : 0;
  }

  if (c < 0xf5) {
    const lo = c === 0xf0 ? 0x90 : 0x80;
    const hi = c === 0xf4 ? 0x8f : 0xbf;

    return inRange(i + 1, lo, hi) && inRange(i + 2) && inRange(i + 3) ? 4 : 0;
  }

  return 0;
};

// toValidUTF8 decodes bytes with every run of invalid UTF-8 as one U+FFFD, as Go's
// strings.ToValidUTF8 does. TextDecoder would put one in for each broken sequence.
const toValidUTF8 = (b: Uint8Array): string => {
  const out: number[] = [];
  let invalid = false;

  for (let i = 0; i < b.length;) {
    const n = utf8SequenceLength(b, i);

    if (n === 0) {
      if (!invalid) {
        out.push(0xef, 0xbf, 0xbd);
        invalid = true;
      }

      i++;
      continue;
    }

    invalid = false;
    for (let j = 0; j < n; j++) {
      out.push(b[i + j]);
    }
    i += n;
  }

  return utf8Decoder.decode(new Uint8Array(out));
};

// Go's unicode.IsSpace, which strings.TrimSpace trims. String.prototype.trim differs: it trims
// U+FEFF and keeps U+0085.
const GO_SPACE = "\t\n\v\f\r \u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000";

const trimSpace = (s: string): string => {
  const chars = Array.from(s);
  let start = 0;
  let end = chars.length;

  while (start < end && GO_SPACE.includes(chars[start])) {
    start++;
  }

  while (end > start && GO_SPACE.includes(chars[end - 1])) {
    end--;
  }

  return chars.slice(start, end).join("");
};

// MIME_EXTENSIONS is fixed, like its Go twin, so every reader names a file the same.
const MIME_EXTENSIONS: Record<string, string> = {
  "application/gzip": ".gz",
  "application/json": ".json",
  "application/pdf": ".pdf",
  "application/zip": ".zip",
  "image/gif": ".gif",
  "image/jpeg": ".jpg",
  "image/png": ".png",
  "image/svg+xml": ".svg",
  "image/webp": ".webp",
  "text/csv": ".csv",
  "text/markdown": ".md",
  "text/plain": ".txt",
  "application/x-tar": ".tar",
  "application/x-pem-file": ".pem",
};

// baseMime is a media type without its parameters, in lower case.
export const baseMime = (mime: string): string => trimSpace(mime.split(";", 1)[0]).toLowerCase();

const extensionFor = (mime: string): string => MIME_EXTENSIONS[baseMime(mime)] ?? ".bin";

// unsafeInName mirrors the Go rule: C0, DEL and C1 controls, and the bidi controls that reorder
// what is shown, so "invoice\u202efdp.sh" reads as invoicehs.pdf.
const unsafeInName = (cp: number): boolean =>
  cp < 0x20 ||
  (cp >= 0x7f && cp <= 0x9f) ||
  cp === 0x061c ||
  cp === 0x200e ||
  cp === 0x200f ||
  (cp >= 0x202a && cp <= 0x202e) ||
  (cp >= 0x2066 && cp <= 0x2069);

// sanitizeName returns a file name that is safe to save: invalid UTF-8 becomes U+FFFD, everything
// up to the last / or \ is dropped, control characters and bidi controls become _, and surrounding
// spaces are trimmed. When nothing usable is left it is "secret" with an extension for mime.
export const sanitizeName = (name: string | Uint8Array, mime: string): string => {
  let s = toValidUTF8(typeof name === "string" ? utf8Encoder.encode(name) : name);

  const cut = Math.max(s.lastIndexOf("/"), s.lastIndexOf("\\"));
  if (cut >= 0) {
    s = s.slice(cut + 1);
  }

  s = Array.from(s, (ch) => {
    const cp = ch.codePointAt(0)!;

    return unsafeInName(cp) ? "_" : ch;
  }).join("");

  s = trimSpace(s);

  if (s === "" || s === "." || s === "..") {
    return FALLBACK_NAME + extensionFor(mime);
  }

  return s;
};

const RXP_LANG = /^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$/;

export const validLang = (lang: string): boolean => RXP_LANG.test(lang);

export const validID = (id: string): boolean =>
  id.length === ID_SIZE && Array.from(id).every((ch) => ID_ALPHABET.includes(ch));

const normalizeServer = (server: string): string => {
  let u: URL;

  try {
    u = new URL(server.trim());
  } catch {
    throw new SecretError("invalidLink", "server URL does not parse");
  }

  if (u.protocol !== "http:" && u.protocol !== "https:") {
    throw new SecretError("invalidLink", "server URL must be http or https");
  }

  if (u.host === "") {
    throw new SecretError("invalidLink", "server URL has no host");
  }

  if (u.username !== "" || u.password !== "" || u.search !== "" || u.hash !== "") {
    throw new SecretError("invalidLink", "server URL must be an origin and a path only");
  }

  return `${u.protocol}//${u.host}${u.pathname.replace(/\/+$/, "")}`;
};

// buildLink returns the share link to secret id on server, an http or https URL of the origin plus
// the base path, with or without a trailing slash. lang may be empty.
export const buildLink = (server: string, id: string, key: Uint8Array, lang = ""): string => {
  const base = normalizeServer(server);

  if (!validID(id)) {
    throw new SecretError("invalidId");
  }

  if (lang !== "" && !validLang(lang)) {
    throw new SecretError("invalidLang");
  }

  const query = lang !== "" ? `?${LANG_PARAM}=${encodeURIComponent(lang)}` : "";

  return `${base}${LINK_PATH_PREFIX}${id}${query}#${formatKey(key)}`;
};

// parseLink takes a share link apart. It rejects a link without a valid id or key, and drops an
// invalid language, since the link opens without one.
export const parseLink = (link: string): ShareLink => {
  let u: URL;

  try {
    u = new URL(link.trim());
  } catch {
    throw new SecretError("invalidLink", "does not parse");
  }

  const cut = u.pathname.lastIndexOf(LINK_PATH_PREFIX);
  if (cut < 0) {
    throw new SecretError("invalidLink", "no /s/ path");
  }

  const id = u.pathname.slice(cut + LINK_PATH_PREFIX.length);
  if (!validID(id)) {
    throw new SecretError("invalidId");
  }

  const fragment = u.hash.slice(1);
  if (fragment === "") {
    throw new SecretError("invalidLink", "no key, the part after # is missing");
  }

  const key = parseKey(fragment);
  const server = normalizeServer(`${u.protocol}//${u.host}${u.pathname.slice(0, cut)}`);

  const lang = u.searchParams.get(LANG_PARAM) ?? "";

  return { server, id, key, lang: validLang(lang) ? lang : "" };
};
