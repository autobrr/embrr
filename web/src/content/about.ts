// What the "How it works" page says, as keys of the about namespace and the values no language
// translates. A design decides how it reads.

export const PROTOCOL_URL = "https://github.com/autobrr/embrr/blob/main/docs/protocol.md";

export const STEPS = ["key", "encrypt", "upload", "link", "open"] as const;
export const STORED = ["blob", "tokenHash", "expiry", "size"] as const;
export const NEVER = ["key", "plaintext", "fileName", "fileType"] as const;
export const LINK_PARTS = ["server", "id", "lang", "key"] as const;
export const CAVEATS = ["link", "first", "operator", "memory", "device", "metadata"] as const;
export const FAQ = ["operator", "gone", "reveal", "recover", "delete", "files", "cli"] as const;

export const SAMPLE_ID = "Kx7mP2nQa81Z";
export const SAMPLE_KEY = "iZcjqbPIBnrWwHHkv_KDWeDcUr9hi3A0oMaVbgCVLrg";

export const CRYPTO_ROWS = [
  { key: "masterKey", value: "256-bit random, crypto.getRandomValues" },
  { key: "derivation", value: "HKDF-SHA-256, empty salt" },
  { key: "encryption", value: "AES-256-GCM, 96-bit nonce, 128-bit tag" },
  { key: "aad", value: "version byte 0x01" },
  { key: "token", value: "HKDF info \"embrr/v1/access\"" },
  { key: "storedToken", value: "SHA-256(token)" },
  { key: "blob", value: "version ‖ nonce ‖ ciphertext ‖ tag" },
] as const;
