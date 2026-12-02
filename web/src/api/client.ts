import { baseUrl } from "@utils/utils";

const TOKEN_HEADER = "X-Embrr-Token";
const EXPIRES_HEADER = "X-Embrr-Expires-At";

export type APIErrorKind =
  // The secret was viewed, expired or never existed, or the token does not match.
  | "gone"
  | "tooLarge"
  | "serverFull"
  | "badRequest"
  | "server"
  | "network";

export class APIError extends Error {
  readonly kind: APIErrorKind;
  readonly status: number;

  constructor(kind: APIErrorKind, status: number, message: string) {
    super(message);
    this.name = "APIError";
    this.kind = kind;
    this.status = status;
  }
}

const kindForStatus = (status: number): APIErrorKind => {
  switch (status) {
    case 404:
      return "gone";
    case 413:
      return "tooLarge";
    case 507:
      return "serverFull";
    case 400:
      return "badRequest";
    default:
      return "server";
  }
};

const secretsUrl = (id?: string) => `${baseUrl()}api/v1/secrets${id ? `/${encodeURIComponent(id)}` : ""}`;

const request = async (url: string, init: RequestInit): Promise<Response> => {
  let res: Response;

  try {
    res = await fetch(url, { ...init, cache: "no-store", credentials: "same-origin" });
  } catch (err) {
    throw new APIError("network", 0, err instanceof Error ? err.message : String(err));
  }

  if (res.ok) {
    return res;
  }

  let message = res.statusText;

  // HEAD has no body, and a proxy in front may answer with HTML.
  if (init.method !== "HEAD") {
    try {
      const body = (await res.json()) as { error?: string };
      message = body.error ?? message;
    } catch {
      // Keep the status text.
    }
  }

  throw new APIError(kindForStatus(res.status), res.status, message);
};

const expiresAt = (res: Response): Date | undefined => {
  const value = res.headers.get(EXPIRES_HEADER);
  const date = value ? new Date(value) : undefined;

  return date && !Number.isNaN(date.getTime()) ? date : undefined;
};

export interface StoredSecret {
  id: string;
  expiresAt: Date;
}

export interface FetchedSecret {
  blob: Uint8Array;
  expiresAt?: Date;
}

export const APIClient = {
  secrets: {
    // store uploads a blob, which the request carries as raw bytes.
    store: async (blob: Uint8Array<ArrayBuffer>, token: string, ttlSeconds: number): Promise<StoredSecret> => {
      const res = await request(`${secretsUrl()}?ttl=${ttlSeconds}`, {
        method: "POST",
        headers: { "Content-Type": "application/octet-stream", [TOKEN_HEADER]: token },
        body: blob,
      });

      const body = (await res.json()) as { id: string; expiresAt: string };

      return { id: body.id, expiresAt: new Date(body.expiresAt) };
    },

    // peek checks that a secret is there without consuming it.
    peek: async (id: string, token: string): Promise<Date | undefined> => {
      const res = await request(secretsUrl(id), { method: "HEAD", headers: { [TOKEN_HEADER]: token } });

      return expiresAt(res);
    },

    // take fetches a secret, which deletes it on the server in the same step.
    take: async (id: string, token: string): Promise<FetchedSecret> => {
      const res = await request(secretsUrl(id), { method: "GET", headers: { [TOKEN_HEADER]: token } });

      let data: ArrayBuffer;
      try {
        data = await res.arrayBuffer();
      } catch (err) {
        throw new APIError("network", 0, err instanceof Error ? err.message : String(err));
      }

      return { blob: new Uint8Array(data), expiresAt: expiresAt(res) };
    },
  },
};
