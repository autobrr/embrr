import { useEffect, useRef, useState, type DragEvent, type FormEvent, type ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import { ArrowRight, CircleAlert, EyeOff, Flame, Lock, Plus, Share2, ShieldCheck, Timer } from "lucide-react";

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
import { BUTTON_GHOST, BUTTON_PRIMARY, BUTTON_SECONDARY, CARD, LINK } from "@utils/styles";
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

  return (
    <div className="mx-auto max-w-2xl">
      <div className="mb-8 text-center sm:mb-10">
        <h1 className="text-balance text-3xl font-semibold tracking-tight text-ink sm:text-4xl">{t("title")}</h1>
        <p className="mx-auto mt-3 max-w-lg text-pretty text-[15px] leading-relaxed text-ink-2 sm:text-base">{t("lead")}</p>
      </div>

      <form
        onSubmit={submit}
        onDragEnter={dragEnter}
        onDragLeave={dragLeave}
        onDragOver={(e) => e.preventDefault()}
        onDrop={drop}
        aria-busy={busy}
        className={classNames(CARD, "space-y-6 p-5 transition sm:p-7", dragging && "border-ember ring-4 ring-ember/15")}
      >
        <div>
          <div className="mb-2 flex items-baseline justify-between gap-3">
            <label htmlFor="secret-text" className="text-sm font-medium text-ink">{t("text.label")}</label>
            {size > MAX_ENVELOPE * 0.8 && (
              <span className={classNames("text-xs tabular-nums", tooLarge ? "text-danger" : "text-ink-3")}>
                {t("text.size", { size: formatBytes(size, lang), max: formatBytes(MAX_ENVELOPE, lang) })}
              </span>
            )}
          </div>
          <textarea
            id="secret-text"
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                e.preventDefault();
                create();
              }
            }}
            readOnly={busy}
            rows={6}
            spellCheck={false}
            autoComplete="off"
            autoCapitalize="off"
            autoCorrect="off"
            dir="auto"
            placeholder={t("text.placeholder")}
            aria-describedby="secret-text-hint"
            className="block min-h-36 w-full resize-y rounded-xl border border-line bg-surface-2 px-4 py-3 font-mono text-sm leading-relaxed text-ink placeholder:font-sans placeholder:text-ink-3 focus:border-ember focus:bg-surface focus:outline-none focus:ring-4 focus:ring-ember/15"
          />
          <p id="secret-text-hint" className="mt-2 text-xs text-ink-3">{t("text.hint")}</p>
        </div>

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

        <LifetimePicker
          options={LIFETIMES}
          value={ttl}
          onChange={setTtl}
          disabled={busy}
          format={(s) => formatDuration(s, lang, "short")}
        />

        {error && (
          <Notice tone="danger" icon={<CircleAlert className="size-4" aria-hidden="true"/>}>{error}</Notice>
        )}

        <div>
          <button type="submit" disabled={empty || busy} className={classNames(BUTTON_PRIMARY, "w-full py-3.5 text-[15px]")}>
            {busy ? <Spinner/> : <Lock className="size-4" aria-hidden="true"/>}
            {phase === "encrypting" ? t("submit.encrypting") : phase === "uploading" ? t("submit.uploading") : t("submit.idle")}
          </button>
          {phase === "uploading" && (
            <div className="mt-3 h-1 overflow-hidden rounded-full bg-surface-2" aria-hidden="true">
              <div className="animate-progress h-full w-2/5 rounded-full bg-ember-strong"/>
            </div>
          )}
        </div>
      </form>

      <ul className="mt-8 grid gap-4 text-sm text-ink-2 sm:grid-cols-3">
        <Point icon={<ShieldCheck className="size-4" aria-hidden="true"/>} title={t("points.encrypted.title")} body={t("points.encrypted.body")}/>
        <Point icon={<EyeOff className="size-4" aria-hidden="true"/>} title={t("points.once.title")} body={t("points.once.body")}/>
        <Point icon={<Timer className="size-4" aria-hidden="true"/>} title={t("points.expires.title")} body={t("points.expires.body", { max: formatDuration(appConfig.ttl.max, lang) })}/>
      </ul>
      <p className="mt-6 text-center text-sm">
        <Link to="/how-it-works" className={classNames(LINK, "inline-flex items-center gap-1")}>
          {t("points.more")}
          <ArrowRight className="size-3.5 rtl:-scale-x-100" aria-hidden="true"/>
        </Link>
      </p>
    </div>
  );
}

interface PointProps {
  icon: ReactNode;
  title: string;
  body: string;
}

const Point = ({ icon, title, body }: PointProps) => (
  <li className="flex gap-3 sm:flex-col sm:gap-2">
    <span className="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-lg bg-ember-soft text-ember">{icon}</span>
    <span>
      <span className="block font-medium text-ink">{title}</span>
      <span className="text-ink-3">{body}</span>
    </span>
  </li>
);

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
    <div className="mx-auto max-w-2xl">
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
