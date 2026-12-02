import { describe, expect, it } from "vitest";

import vectors from "../../pkg/secret/testdata/vectors.json";
import {
  buildLink,
  decodeEnvelope,
  deriveAccessToken,
  deriveEncryptionKey,
  encodeEnvelope,
  formatKey,
  generateKey,
  open,
  parseKey,
  parseLink,
  sanitizeName,
  seal,
  SecretError,
  testing,
  type Envelope
} from "../src/lib/secret";

const hex = (bytes: Uint8Array) => Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");

const fromHex = (s: string) => new Uint8Array(s.match(/../g)?.map((b) => parseInt(b, 16)) ?? []);

const fromBase64 = (s: string) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));

const toBase64 = (bytes: Uint8Array) => btoa(String.fromCharCode(...bytes));

const utf8 = (s: string) => new TextEncoder().encode(s);

const vectorEnvelope = (c: (typeof vectors.cases)[number]): Envelope => ({
  text: c.envelope.text,
  file: c.envelope.file
    ? { name: c.envelope.file.name, mime: c.envelope.file.mime, data: fromBase64(c.envelope.file.dataBase64) }
    : undefined,
});

// fileEnvelope builds a text+file envelope byte by byte, so a name reaches the reader unsanitised.
const fileEnvelope = (name: Uint8Array, mime: Uint8Array, data = new Uint8Array(0)) => {
  const out = new Uint8Array(1 + 4 + 2 + name.length + 1 + mime.length + data.length);
  const view = new DataView(out.buffer);
  out[0] = 0x01;
  view.setUint16(5, name.length);
  out.set(name, 7);
  out[7 + name.length] = mime.length;
  out.set(mime, 8 + name.length);
  out.set(data, 8 + name.length + mime.length);

  return out;
};

describe("cases", () => {
  describe.each(vectors.cases)("$name", (c) => {
    const key = parseKey(c.masterKey);

    it("formats the master key back", () => {
      expect(formatKey(key)).toBe(c.masterKey);
    });

    it("derives the encryption key and access token", async () => {
      expect(hex(await deriveEncryptionKey(key))).toBe(c.encryptionKeyHex);

      const token = await deriveAccessToken(key);
      expect(token).toBe(c.accessToken);

      const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", parseKey(token) as Uint8Array<ArrayBuffer>));
      expect(hex(digest)).toBe(c.accessTokenSha256Hex);
    });

    it("encodes the envelope", () => {
      expect(hex(encodeEnvelope(vectorEnvelope(c)))).toBe(c.envelopeHex);
    });

    it("seals the envelope with the fixed nonce", async () => {
      const blob = await testing.sealWithNonce(key, fromHex(c.envelopeHex), fromHex(c.nonceHex));
      expect(toBase64(blob)).toBe(c.blobBase64);
    });

    it("opens and decodes the blob", async () => {
      const envelope = await open(key, fromBase64(c.blobBase64));
      expect(hex(envelope)).toBe(c.envelopeHex);

      const decoded = decodeEnvelope(envelope);
      expect(decoded.text).toBe(c.envelope.text);

      if (c.envelope.file) {
        expect(decoded.file?.name).toBe(c.envelope.file.name);
        expect(decoded.file?.mime).toBe(c.envelope.file.mime);
        expect(toBase64(decoded.file!.data)).toBe(c.envelope.file.dataBase64);
      } else {
        expect(decoded.file).toBeUndefined();
      }
    });

    it("builds and parses the link", () => {
      expect(buildLink(c.link.server, c.link.id, key, c.link.lang)).toBe(c.link.url);

      const link = parseLink(c.link.url);
      expect(link.server).toBe(c.link.server);
      expect(link.id).toBe(c.link.id);
      expect(link.lang).toBe(c.link.lang);
      expect(formatKey(link.key)).toBe(c.masterKey);
    });
  });
});

describe("names", () => {
  it.each(vectors.names)("sanitises $name", (n) => {
    expect(sanitizeName(n.name, n.mime)).toBe(n.sanitized);

    const decoded = decodeEnvelope(fileEnvelope(utf8(n.name), utf8(n.mime)));
    expect(decoded.file?.name).toBe(n.sanitized);
  });

  it("turns a run of invalid UTF-8 into one U+FFFD, like Go", () => {
    const name = new Uint8Array([0x61, 0xff, 0xfe, 0xe2, 0x82, 0x62]);
    expect(sanitizeName(name, "text/plain")).toBe("a\uFFFDb");
  });

  it("keeps a valid replacement character", () => {
    expect(sanitizeName("a\uFFFD\uFFFDb", "text/plain")).toBe("a\uFFFD\uFFFDb");
  });

  it("trims Go's spaces only", () => {
    expect(sanitizeName("\u00a0name\u3000", "text/plain")).toBe("name");
    expect(sanitizeName("\ufeffname", "text/plain")).toBe("\ufeffname");
  });

  it("maps C1 controls before it trims, so NEL is not taken for a space", () => {
    expect(sanitizeName("\u0085name", "text/plain")).toBe("_name");
  });

  it("maps C1 and bidi controls to _", () => {
    expect(sanitizeName("a\u009b2Jb.txt", "text/plain")).toBe("a_2Jb.txt");
    expect(sanitizeName("invoice\u202efdp.sh", "application/pdf")).toBe("invoice_fdp.sh");
    expect(sanitizeName("\u2066x\u2069\u061c\u200e\u200f.txt", "text/plain")).toBe("_x____.txt");
  });

  it("repairs a mime type that is not printable ASCII", () => {
    const decoded = decodeEnvelope(fileEnvelope(utf8("x"), new Uint8Array([0x74, 0x80])));
    expect(decoded.file?.mime).toBe("application/octet-stream");
  });
});

describe("invalidKeys", () => {
  it.each(vectors.invalidKeys)("rejects %j", (s) => {
    expect(() => parseKey(s)).toThrow(SecretError);
  });
});

describe("invalidEnvelopesHex", () => {
  it.each(vectors.invalidEnvelopesHex)("rejects %j", (s) => {
    expect(() => decodeEnvelope(fromHex(s))).toThrow(SecretError);
  });
});

describe("invalidBlobs", () => {
  const key = parseKey(vectors.cases[0].masterKey);

  it.each(vectors.invalidBlobs)("rejects $reason", async (b) => {
    await expect(open(key, fromBase64(b.blobBase64))).rejects.toThrow(SecretError);
  });
});

describe("invalidLinks", () => {
  it.each(vectors.invalidLinks)("rejects %j", (s) => {
    expect(() => parseLink(s)).toThrow(SecretError);
  });
});

describe("round trip", () => {
  it("seals and opens with a fresh key", async () => {
    const key = generateKey();
    expect(parseKey(formatKey(key))).toEqual(key);

    const envelope = encodeEnvelope({ text: "hi", file: { name: "a.bin", mime: "", data: new Uint8Array([1, 2, 3]) } });
    const decoded = decodeEnvelope(await open(key, await seal(key, envelope)));

    expect(decoded.text).toBe("hi");
    expect(decoded.file?.mime).toBe("application/octet-stream");
    expect(Array.from(decoded.file!.data)).toEqual([1, 2, 3]);
  });

  it("does not open with another key", async () => {
    const blob = await seal(generateKey(), encodeEnvelope({ text: "hi" }));
    await expect(open(generateKey(), blob)).rejects.toMatchObject({ code: "decrypt" });
  });

  it("rejects what a reader could not take", () => {
    expect(() => encodeEnvelope({ text: "" })).toThrow(SecretError);
    expect(() => encodeEnvelope({ text: "\uD800" })).toThrow(SecretError);
    expect(() => encodeEnvelope({ text: "", file: { name: "x".repeat(256), mime: "", data: new Uint8Array() } })).toThrow(SecretError);
    expect(() => encodeEnvelope({ text: "", file: { name: "x", mime: "t\u00ebxt/plain", data: new Uint8Array() } })).toThrow(SecretError);
  });

  it("drops an invalid language from a link", () => {
    const link = parseLink(`https://example.com/s/Kx7mP2nQa81Z?lng=en_US#${vectors.cases[0].masterKey}`);
    expect(link.lang).toBe("");
  });
});
