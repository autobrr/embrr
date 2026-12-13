import { useEffect, useRef, useState, type DragEvent, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import { ArrowRight, CircleAlert, Flame, LockKeyhole, Maximize2, Minimize2, Plus, Share2, ShieldCheck, Timer } from "lucide-react";

import { APIClient, APIError } from "@api/client";
import { currentLanguage } from "@app/i18n";
import { FileField, LifetimePicker } from "@components/inputs";
import { CopyButton, Notice, Spinner } from "@components/ui";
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
import { BUTTON_GHOST, BUTTON_PRIMARY, BUTTON_SECONDARY, CARD, ICON_BUTTON } from "@utils/styles";
import {
  appConfig,
  classNames,
  fitName,
  formatBytes,
  formatDateTime,
  formatDuration,
  formatRelative,
  serverUrl,
  utf8Length
} from "@utils/utils";

const POINTS = [
  { name: "encrypted", Icon: LockKeyhole },
  { name: "once", Icon: Flame },
  { name: "expires", Icon: Timer },
] as const;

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

type Phase = "idle" | "encrypting" | "uploading";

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
  const [text, setText] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [ttl, setTtl] = useState(appConfig.ttl.default);
  const [phase, setPhase] = useState<Phase>("idle");
  const [error, setError] = useState<string | null>(null);
  const [dragging, setDragging] = useState(false);
  const [expanded, setExpanded] = useState(false);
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

      onSealed({ link: buildLink(serverUrl(), stored.id, key, currentLanguage()), expiresAt: stored.expiresAt });
    } catch (err) {
      setError(createError(err, t, lang));
      setPhase("idle");
    }
  };

  const submit = (e: FormEvent) => {
    e.preventDefault();
    create();
  };

  const expandLabel = expanded ? t("shrink") : t("expand");
  const ExpandIcon = expanded ? Minimize2 : Maximize2;

  return (
    <div className="landing">
      <div className="intro">
        <h1>{t("hero.share")} <em>{t("hero.vanish")}</em></h1>
        <p>{t("lead")}</p>
      </div>

      <form
        onSubmit={submit}
        onDragEnter={dragEnter}
        onDragLeave={dragLeave}
        onDragOver={(e) => e.preventDefault()}
        onDrop={drop}
        aria-busy={busy}
        className={classNames("composer", dragging && "dragging")}
      >
        <div>
          <div className="editor-heading">
            <label htmlFor="secret-text">
              <LockKeyhole className="size-[18px] text-ember" aria-hidden="true"/>
              {t("text.label")}
            </label>
            <button type="button" className={ICON_BUTTON} title={expandLabel} aria-label={expandLabel} aria-controls="secret-text" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
              <ExpandIcon className="size-4" aria-hidden="true"/>
            </button>
          </div>
          <div className="editor">
            <textarea
              id="secret-text"
              value={text}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                  e.preventDefault();
                  e.currentTarget.form?.requestSubmit();
                }
              }}
              readOnly={busy}
              required={!file}
              rows={expanded ? 14 : 5}
              spellCheck={false}
              autoComplete="off"
              autoCapitalize="off"
              autoCorrect="off"
              dir="auto"
              placeholder={t("text.placeholder")}
              aria-describedby="secret-text-hint"
            />
            <p id="secret-text-hint" className="sr-only">{t("text.hint")}</p>
            <div className="attachments">
              <FileField
                file={file}
                dragging={dragging}
                maxBytes={MAX_ENVELOPE}
                disabled={busy}
                onPick={pick}
                onClear={() => {
                  setFile(null);
                  setError(null);
                }}
              />
              {(!file || tooLarge) && (
                <span className={classNames("usage", tooLarge && "text-danger")}>
                  {t("text.size", { size: formatBytes(file || text ? size : 0, lang), max: formatBytes(MAX_ENVELOPE, lang) })}
                </span>
              )}
            </div>
          </div>
        </div>

        {error && (
          <Notice tone="danger" className="mt-4" icon={<CircleAlert className="size-4" aria-hidden="true"/>}>{error}</Notice>
        )}
        <div className="controls">
          <LifetimePicker
            options={LIFETIMES}
            value={ttl}
            onChange={setTtl}
            disabled={busy}
            format={(s) => formatDuration(s, lang)}
          />
          <button type="submit" disabled={busy} className={classNames(BUTTON_PRIMARY, "submit")} title={t("text.hint")}>
            {busy && <Spinner/>}
            {phase === "encrypting" ? t("submit.encrypting") : phase === "uploading" ? t("submit.uploading") : t("submit.idle")}
            {!busy && <ArrowRight className="size-[19px] rtl:-scale-x-100" aria-hidden="true"/>}
          </button>
          {phase === "uploading" && (
            <div className="h-1 overflow-hidden rounded-full bg-surface-2" aria-hidden="true">
              <div className="animate-progress h-full w-2/5 rounded-full bg-ember-strong"/>
            </div>
          )}
        </div>
      </form>

      <p className="assurance">
        <ShieldCheck className="size-4" aria-hidden="true"/>
        {t("encrypted")}
      </p>

      <ul className="benefits">
        {POINTS.map(({ name, Icon }) => (
          <li key={name}>
            <span className="benefit-icon"><Icon aria-hidden="true"/></span>
            <div>
              <h2>{t(`points.${name}.title`)}</h2>
              <p>{t(`points.${name}.body`)}</p>
            </div>
          </li>
        ))}
      </ul>
    </div>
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

interface SealedLinkProps {
  sealed: Sealed;
  onReset: () => void;
}

function SealedLink({ sealed, onReset }: SealedLinkProps) {
  const { t, i18n } = useTranslation("create");
  const headingRef = useRef<HTMLHeadingElement>(null);
  const lang = i18n.language;
  const canShare = typeof navigator.share === "function";

  // A screen reader lands on the result, not on the button that is gone.
  useEffect(() => {
    headingRef.current?.focus();
  }, []);

  const share = async () => {
    try {
      await navigator.share({ url: sealed.link });
    } catch {
      // Closing the share sheet rejects too, and needs no message.
    }
  };

  return (
    <div className="result mx-auto max-w-2xl">
      <div className={classNames(CARD, "p-5 sm:p-8")}>
        <div className="flex items-start gap-4">
          <div className="animate-ember-glow flex size-12 shrink-0 items-center justify-center rounded-2xl bg-ember-soft text-ember">
            <Flame className="size-6" aria-hidden="true"/>
          </div>
          <div className="min-w-0">
            <h1 ref={headingRef} tabIndex={-1} className="text-2xl font-semibold tracking-tight text-ink focus:outline-none">{t("sealed.title")}</h1>
            <p className="mt-1.5 text-pretty text-[15px] leading-relaxed text-ink-2">{t("sealed.lead")}</p>
          </div>
        </div>

        <div className="mt-7">
          <label htmlFor="share-link" className="mb-2 block text-sm font-medium text-ink">{t("sealed.linkLabel")}</label>
          <input
            id="share-link"
            readOnly
            value={sealed.link}
            dir="ltr"
            onFocus={(e) => e.currentTarget.select()}
            onClick={(e) => e.currentTarget.select()}
            className="block w-full truncate rounded-xl border border-line bg-surface-2 px-4 py-3 font-mono text-sm text-ink focus:border-ember focus:outline-none focus:ring-4 focus:ring-ember/15"
          />
          <div className="mt-3 flex flex-col gap-2 sm:flex-row">
            <CopyButton
              text={sealed.link}
              label={t("sealed.copy")}
              copiedMessage={t("sealed.copied")}
              variant="primary"
              className="sm:flex-1"
            />
            {canShare && (
              <button type="button" onClick={share} className={classNames(BUTTON_SECONDARY, "sm:w-auto")}>
                <Share2 className="size-4" aria-hidden="true"/>
                {t("sealed.share")}
              </button>
            )}
          </div>
        </div>

        <dl className="mt-7 grid gap-4 border-t border-line pt-6 text-sm sm:grid-cols-2">
          <div>
            <dt className="text-ink-3">{t("sealed.expires")}</dt>
            <dd className="mt-1 font-medium text-ink">
              {formatRelative(sealed.expiresAt, lang)}
              <span className="block text-xs font-normal text-ink-3">{formatDateTime(sealed.expiresAt, lang)}</span>
            </dd>
          </div>
          <div>
            <dt className="text-ink-3">{t("sealed.views")}</dt>
            <dd className="mt-1 font-medium text-ink">
              {t("sealed.once")}
              <span className="block text-xs font-normal text-ink-3">{t("sealed.onceDetail")}</span>
            </dd>
          </div>
        </dl>

        <Notice tone="warning" className="mt-6" icon={<CircleAlert className="size-4 text-ember" aria-hidden="true"/>}>
          {t("sealed.onlyNow")}
        </Notice>
      </div>

      <div className="mt-6 flex justify-center">
        <button type="button" onClick={onReset} className={BUTTON_GHOST}>
          <Plus className="size-4" aria-hidden="true"/>
          {t("sealed.another")}
        </button>
      </div>
    </div>
  );
}
