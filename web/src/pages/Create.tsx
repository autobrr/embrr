import { useEffect, useRef, useState, type DragEvent, type FocusEvent, type MouseEvent } from "react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";

import { APIClient, APIError } from "@api/client";
import { currentLanguage } from "@app/i18n";
import { useDesign } from "@designs/store";
import type { ComposePhase } from "@designs/types";
import {
  DEFAULT_MIME,
  MAX_MIME_SIZE,
  MAX_NAME_SIZE,
  OVERHEAD,
  SecretError,
  buildLink,
  deriveAccessToken,
  encodeEnvelope,
  envelopeSize,
  generateKey,
  sanitizeName,
  seal
} from "@lib/secret";
import { appConfig, fitName, focusHeading, formatBytes, serverUrl, utf8Length } from "@utils/utils";

// MAX_ENVELOPE is the largest plaintext the server takes once encrypted.
const MAX_ENVELOPE = appConfig.maxSecretSize - OVERHEAD;

const LIFETIME_PRESETS = [3600, 4 * 3600, 12 * 3600, 86400, 3 * 86400, 7 * 86400];

// LIFETIMES are the presets this server allows, with its default among them even when it is none
// of the presets.
const LIFETIMES = Array.from(
  new Set([...LIFETIME_PRESETS.filter((s) => s >= appConfig.ttl.min && s <= appConfig.ttl.max), appConfig.ttl.default])
).sort((a, b) => a - b);

interface Sealed {
  link: string;
  id: string;
  size: number;
  ttl: number;
  fileName: string | null;
  hasText: boolean;
  expiresAt: Date;
}

export function CreateSecret() {
  const [sealed, setSealed] = useState<Sealed | null>(null);

  // The form unmounts once the link is made, and the text and file go with it. The link goes when
  // this page is left or another secret is started.
  if (sealed) {
    return <SealedLink sealed={sealed} onReset={() => setSealed(null)}/>;
  }

  return <ComposeForm onSealed={setSealed}/>;
}

interface PreparedFile {
  name: string;
  mime: string;
}

// prepareFile gives a picked file a name and type the envelope takes, instead of refusing it.
const prepareFile = (file: File): PreparedFile => {
  const mime = file.type !== "" && file.type.length <= MAX_MIME_SIZE && /^[\x20-\x7e]+$/.test(file.type) ? file.type : DEFAULT_MIME;

  return { name: fitName(sanitizeName(file.name, mime), MAX_NAME_SIZE), mime };
};

const sizeOf = (text: string, file: File | null): number => {
  if (!file) {
    return envelopeSize(utf8Length(text));
  }

  const { name, mime } = prepareFile(file);

  return envelopeSize(utf8Length(text), { nameBytes: utf8Length(name), mimeBytes: mime.length, size: file.size });
};

interface ComposeFormProps {
  onSealed: (sealed: Sealed) => void;
}

function ComposeForm({ onSealed }: ComposeFormProps) {
  const { t, i18n } = useTranslation("create");
  const design = useDesign();
  const [text, setText] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [ttl, setTtl] = useState(appConfig.ttl.default);
  const [phase, setPhase] = useState<ComposePhase>("idle");
  const [error, setError] = useState<string | null>(null);
  const [dragging, setDragging] = useState(false);
  const dragDepth = useRef(0);

  const busy = phase !== "idle";
  const size = sizeOf(text, file);
  const tooLarge = size > MAX_ENVELOPE;
  const empty = text === "" && !file;
  const lang = i18n.language;

  // A file dropped beside the form would make the browser leave the page, and the text with it.
  useEffect(() => {
    const keep = (e: globalThis.DragEvent) => e.preventDefault();
    window.addEventListener("dragover", keep);
    window.addEventListener("drop", keep);

    return () => {
      window.removeEventListener("dragover", keep);
      window.removeEventListener("drop", keep);
    };
  }, []);

  const pick = (picked: File) => {
    if (sizeOf(text, picked) > MAX_ENVELOPE) {
      setError(t("errors.fileTooLarge", { size: formatBytes(picked.size, lang), max: formatBytes(MAX_ENVELOPE, lang) }));

      return;
    }

    setFile(picked);
    setError(null);
  };

  const dragEnter = (e: DragEvent) => {
    if (busy || !e.dataTransfer.types.includes("Files")) {
      return;
    }

    dragDepth.current++;
    setDragging(true);
  };

  const dragLeave = () => {
    dragDepth.current = Math.max(0, dragDepth.current - 1);
    if (dragDepth.current === 0) {
      setDragging(false);
    }
  };

  const drop = (e: DragEvent) => {
    e.preventDefault();
    dragDepth.current = 0;
    setDragging(false);

    const dropped = e.dataTransfer.files;
    if (busy || dropped.length === 0) {
      return;
    }

    if (dropped.length > 1) {
      setError(t("errors.oneFile"));

      return;
    }

    pick(dropped[0]);
  };

  const create = async () => {
    if (busy || empty) {
      return;
    }

    if (tooLarge) {
      setError(t("errors.tooLarge", { max: formatBytes(MAX_ENVELOPE, lang) }));

      return;
    }

    setError(null);
    setPhase("encrypting");

    try {
      const key = generateKey();
      const envelope = encodeEnvelope({
        text,
        file: file ? { ...prepareFile(file), data: new Uint8Array(await file.arrayBuffer()) } : undefined,
      });
      const [blob, token] = await Promise.all([seal(key, envelope), deriveAccessToken(key)]);

      setPhase("uploading");
      const stored = await APIClient.secrets.store(blob, token, ttl);

      onSealed({
        link: buildLink(serverUrl(), stored.id, key, currentLanguage()),
        id: stored.id,
        size: blob.length,
        ttl,
        fileName: file ? file.name : null,
        hasText: text !== "",
        expiresAt: stored.expiresAt,
      });
    } catch (err) {
      setError(createError(err, t, lang));
      setPhase("idle");
    }
  };

  return (
    <design.Compose
      textProps={{
        value: text,
        onChange: (e) => setText(e.target.value),
        onKeyDown: (e) => {
          if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
            e.preventDefault();
            create();
          }
        },
        readOnly: busy,
        spellCheck: false,
        autoComplete: "off",
        autoCapitalize: "off",
        autoCorrect: "off",
        dir: "auto",
      }}
      fileProps={{
        type: "file",
        disabled: busy,
        onChange: (e) => {
          const picked = e.target.files?.[0];
          if (picked) {
            pick(picked);
          }
          // Emptied so that picking the same file again after removing it is a change.
          e.target.value = "";
        },
      }}
      dropProps={{ onDragEnter: dragEnter, onDragLeave: dragLeave, onDragOver: (e) => e.preventDefault(), onDrop: drop }}
      dragging={dragging}
      text={text}
      file={file}
      onClearFile={() => {
        setFile(null);
        setError(null);
      }}
      lifetimes={LIFETIMES}
      ttl={ttl}
      onTtl={setTtl}
      phase={phase}
      busy={busy}
      empty={empty}
      size={size}
      maxSize={MAX_ENVELOPE}
      tooLarge={tooLarge}
      error={error}
      onSubmit={(e) => {
        e.preventDefault();
        create();
      }}
    />
  );
}

const createError = (err: unknown, t: TFunction<"create">, lang: string): string => {
  if (err instanceof APIError) {
    switch (err.kind) {
      case "tooLarge":
        return t("errors.tooLarge", { max: formatBytes(MAX_ENVELOPE, lang) });
      case "serverFull":
        return t("errors.serverFull");
      case "network":
        return t("errors.network");
      case "badRequest":
        return t("errors.rejected", { message: err.message });
      default:
        return t("errors.server", { status: err.status });
    }
  }

  if (err instanceof SecretError) {
    return t("errors.encrypt");
  }

  if (err instanceof DOMException && err.name === "NotReadableError") {
    return t("errors.readFile");
  }

  return t("errors.encrypt");
};

const selectAll = (e: FocusEvent<HTMLInputElement> | MouseEvent<HTMLInputElement>) => e.currentTarget.select();

interface SealedLinkProps {
  sealed: Sealed;
  onReset: () => void;
}

function SealedLink({ sealed, onReset }: SealedLinkProps) {
  const design = useDesign();

  // A screen reader lands on the result, not on the button that is gone.
  useEffect(focusHeading, []);

  const share = async () => {
    try {
      await navigator.share({ url: sealed.link });
    } catch {
      // Closing the share sheet rejects too, and needs no message.
    }
  };

  return (
    <design.Sealed
      link={sealed.link}
      id={sealed.id}
      size={sealed.size}
      ttl={sealed.ttl}
      fileName={sealed.fileName}
      hasText={sealed.hasText}
      expiresAt={sealed.expiresAt}
      linkProps={{ readOnly: true, value: sealed.link, dir: "ltr", onFocus: selectAll, onClick: selectAll }}
      canShare={typeof navigator.share === "function"}
      onShare={share}
      onReset={onReset}
    />
  );
}
