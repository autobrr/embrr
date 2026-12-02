import { useId, type InputHTMLAttributes } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Paperclip, X } from "lucide-react";

import type { ComposeProps, SealedProps } from "@designs/types";
import { appConfig, classNames, formatBytes, formatDateTime, formatDuration, formatRelative } from "@utils/utils";

import { BESIDE, BUTTON_INK, CODE, H1, LABEL, LEAD, NOTE, SHEET, SHEET_FOLDED, TEXT_BUTTON } from "./styles";
import { CopyButton, Crease, Slip } from "./ui";

const POINTS = ["encrypted", "once", "expires"] as const;

export function Compose({
  textProps,
  fileProps,
  dropProps,
  dragging,
  file,
  onClearFile,
  lifetimes,
  ttl,
  onTtl,
  phase,
  busy,
  empty,
  size,
  maxSize,
  tooLarge,
  error,
  onSubmit,
}: ComposeProps) {
  const { t, i18n } = useTranslation("create");
  const lang = i18n.language;

  return (
    <>
      <form onSubmit={onSubmit} {...dropProps} aria-busy={busy} className={classNames(SHEET, dragging && "paper-lifted")}>
        <h1 tabIndex={-1} className={H1}>{t("title")}</h1>
        <p className={LEAD}>{t("lead")}</p>

        <label htmlFor="secret-text" className="sr-only">{t("text.label")}</label>
        {/* The bar in the margin is the focus mark: it shows while the note is being written. It is on
            a wrapper so it stays at the start edge of the page whichever way the note itself runs. */}
        <div className="-ms-4 mt-7 border-s-2 border-transparent ps-3.5 focus-within:border-accent">
          {/* An empty note has no direction of its own, so the placeholder takes the page's. */}
          <textarea
            {...textProps}
            id="secret-text"
            rows={8}
            placeholder={t("text.placeholder")}
            aria-describedby="secret-text-hint"
            className={classNames(
              NOTE,
              "paper-writing max-h-[70dvh] min-h-56 w-full placeholder:font-sans placeholder:text-[1.1875rem] placeholder:text-ink-3 placeholder:italic focus:outline-none"
            )}
          />
        </div>
        {size > maxSize * 0.8 && (
          <p className={classNames("mt-2 text-end text-base", tooLarge ? "text-danger" : "text-ink-3")}>
            {t("text.size", { size: formatBytes(size, lang), max: formatBytes(maxSize, lang) })}
          </p>
        )}

        <Attachment file={file} fileProps={fileProps} dragging={dragging} maxBytes={maxSize} disabled={busy} onClear={onClearFile}/>

        <Lifetime options={lifetimes} value={ttl} onChange={onTtl} disabled={busy} format={(s) => formatDuration(s, lang, "short")}/>

        {error && <p role="alert" className="mt-3.5 border-s-2 border-danger ps-3.5 text-danger">{error}</p>}

        <div className="mt-7 flex flex-wrap items-center justify-between gap-x-6 gap-y-3.5">
          <p id="secret-text-hint" className="min-w-48 flex-1 text-base text-ink-3 italic">{t("text.hint")}</p>
          <button type="submit" disabled={empty || busy} className={classNames(BUTTON_INK, "ms-auto")}>
            {phase === "encrypting" ? t("submit.encrypting") : phase === "uploading" ? t("submit.uploading") : t("submit.idle")}
          </button>
        </div>

        {phase === "uploading" && (
          <div className="absolute inset-x-0 bottom-0 h-0.5 overflow-hidden rounded-b-[2px]" aria-hidden="true">
            <div className="animate-progress h-full w-2/5 bg-accent"/>
          </div>
        )}
      </form>

      <dl className={classNames(BESIDE, "mt-7 space-y-1.5 text-base text-ink-3")}>
        {POINTS.map((point) => (
          <div key={point} className="sm:flex sm:gap-x-4">
            <dt className="shrink-0 text-ink-2 sm:w-36">{t(`points.${point}.title`)}</dt>
            <dd>{t(`points.${point}.body`, { max: formatDuration(appConfig.ttl.max, lang) })}</dd>
          </div>
        ))}
      </dl>
      <p className={classNames(BESIDE, "mt-2 text-base")}>
        <Link to="/how-it-works" className={TEXT_BUTTON}>{t("points.more")}</Link>
      </p>
    </>
  );
}

interface AttachmentProps {
  file: File | null;
  fileProps: InputHTMLAttributes<HTMLInputElement>;
  dragging: boolean;
  maxBytes: number;
  disabled: boolean;
  onClear: () => void;
}

// Attachment is the one file of a secret: a line that asks for it, or the file clipped to the sheet.
function Attachment({ file, fileProps, dragging, maxBytes, disabled, onClear }: AttachmentProps) {
  const { t, i18n } = useTranslation("create");
  const inputId = useId();

  if (file) {
    return (
      <Slip className="mt-7">
        <p className={classNames(CODE, "min-w-0 flex-1 truncate text-ink")} dir="auto" title={file.name}>{file.name}</p>
        <p className="shrink-0 text-base text-ink-3">{formatBytes(file.size, i18n.language)}</p>
        <button
          type="button"
          onClick={onClear}
          disabled={disabled}
          className="inline-flex size-10 shrink-0 items-center justify-center text-ink-3 transition-colors hover:text-ink disabled:opacity-50 cursor-pointer disabled:cursor-not-allowed"
        >
          <X className="size-4" aria-hidden="true"/>
          <span className="sr-only">{t("file.remove", { name: file.name })}</span>
        </button>
      </Slip>
    );
  }

  return (
    <div className="mt-3.5 flex flex-wrap items-center gap-x-2">
      <Paperclip className={classNames("size-[1.125rem] shrink-0", dragging ? "text-accent" : "text-ink-3")} strokeWidth={1.5} aria-hidden="true"/>
      <input {...fileProps} id={inputId} className="peer sr-only"/>
      {dragging
        ? <p className="flex min-h-10 items-center text-accent">{t("file.drop")}</p>
        : (
          <>
            <label
              htmlFor={inputId}
              className={classNames(
                TEXT_BUTTON,
                "peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent peer-disabled:opacity-60 peer-disabled:cursor-not-allowed"
              )}
            >
              {t("file.choose")}
            </label>
            <span className="text-ink-2">{t("file.orDrop")}</span>
          </>
        )}
      <span className="ms-auto text-base text-ink-3">{t("file.limit", { size: formatBytes(maxBytes, i18n.language) })}</span>
    </div>
  );
}

interface LifetimeProps {
  options: number[];
  value: number;
  onChange: (seconds: number) => void;
  disabled: boolean;
  format: (seconds: number) => string;
}

// Lifetime reads as a sentence: the label, then the lifetimes as words with the chosen one
// underlined. They are radios, so arrow keys move between them as a screen reader expects.
function Lifetime({ options, value, onChange, disabled, format }: LifetimeProps) {
  const { t } = useTranslation("create");
  const name = useId();

  return (
    <fieldset disabled={disabled} className="mt-1 disabled:opacity-60">
      <legend className="float-start me-4 flex min-h-10 items-center text-ink-2 italic">{t("lifetime.label")}</legend>
      {options.map((seconds) => (
        <label key={seconds} className="me-4 inline-block cursor-pointer last:me-0 has-disabled:cursor-not-allowed">
          <input type="radio" name={name} value={seconds} checked={seconds === value} onChange={() => onChange(seconds)} className="peer sr-only"/>
          <span className="flex min-h-10 items-center whitespace-nowrap text-ink-2 decoration-2 underline-offset-[0.3em] transition-colors peer-checked:text-ink peer-checked:underline peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent hover:text-ink">
            {format(seconds)}
          </span>
        </label>
      ))}
    </fieldset>
  );
}

export function Sealed({ link, expiresAt, canShare, onShare, onReset }: SealedProps) {
  const { t, i18n } = useTranslation("create");
  const lang = i18n.language;

  return (
    <>
      <div className={classNames(SHEET_FOLDED, "paper-fold-in")}>
        <h1 tabIndex={-1} className={H1}>{t("sealed.title")}</h1>
        <p className={LEAD}>{t("sealed.lead")}</p>

        <Crease/>

        <p id="share-link-label" className={LABEL}>{t("sealed.linkLabel")}</p>
        <p dir="ltr" aria-labelledby="share-link-label" className={classNames(CODE, "mt-1 break-all text-ink select-all")}>{link}</p>
        <div className="mt-3.5 flex flex-wrap items-center gap-x-6 gap-y-1">
          <CopyButton text={link} label={t("sealed.copy")} copiedMessage={t("sealed.copied")} variant="ink"/>
          {canShare && <button type="button" onClick={onShare} className={TEXT_BUTTON}>{t("sealed.share")}</button>}
        </div>

        <Crease/>

        <dl className="space-y-1.5">
          <div className="sm:flex sm:gap-x-4">
            <dt className="shrink-0 text-ink-2 italic sm:w-36">{t("sealed.expires")}</dt>
            <dd>
              {formatRelative(expiresAt, lang)}
              <span className="block text-base text-ink-3">{formatDateTime(expiresAt, lang)}</span>
            </dd>
          </div>
          <div className="sm:flex sm:gap-x-4">
            <dt className="shrink-0 text-ink-2 italic sm:w-36">{t("sealed.views")}</dt>
            <dd>
              {t("sealed.once")}
              <span className="block text-base text-ink-3">{t("sealed.onceDetail")}</span>
            </dd>
          </div>
        </dl>
        <p className="mt-3.5 flex gap-x-2 text-base text-ink-2 italic">
          <span className="text-[1.375rem] leading-none text-danger not-italic" aria-hidden="true">*</span>
          <span>{t("sealed.onlyNow")}</span>
        </p>
      </div>

      <p className={classNames(BESIDE, "mt-3.5 text-base")}>
        <button type="button" onClick={onReset} className={TEXT_BUTTON}>{t("sealed.another")}</button>
      </p>
    </>
  );
}
