import { useId, type CSSProperties, type InputHTMLAttributes } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, CircleAlert, File as FileIcon, Lock, Paperclip, Plus, Share2, TriangleAlert, Upload, X } from "lucide-react";

import type { ComposeProps, SealedProps } from "@designs/types";
import { OVERHEAD } from "@lib/secret";
import { appConfig, classNames, formatBytes, formatDateTime, formatDuration, formatRelative } from "@utils/utils";

import { BUTTON_GHOST, BUTTON_PRIMARY, BUTTON_SECONDARY, FIELD_LABEL, ICON_BUTTON, LABEL, LINK } from "./styles";
import { CopyButton, Frame, LinkAnatomy, NeverSent, Notice, Row, Spinner } from "./ui";

// The server keeps the SHA-256 of the access token, which is this long.
const TOKEN_HASH_BYTES = 32;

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
  const schematic = useTranslation("schematic").t;
  const about = useTranslation("about").t;
  const lang = i18n.language;

  return (
    <>
      <Frame
        boundary={phase === "uploading" ? "sending" : "idle"}
        browser={(
          <form
            onSubmit={onSubmit}
            {...dropProps}
            aria-busy={busy}
            className={classNames("space-y-5 rounded-sm outline-offset-[10px] outline-accent", dragging && "outline-2 outline-dashed")}
          >
            <div>
              <h1 tabIndex={-1} className="text-xl leading-snug font-semibold text-balance text-ink focus:outline-none">{t("title")}</h1>
              <p className="mt-1 max-w-prose text-pretty text-ink-2">{t("lead")}</p>
            </div>

            <div>
              <div className="mb-2 flex items-baseline justify-between gap-3">
                <label htmlFor="secret-text" className={FIELD_LABEL}>{t("text.label")}</label>
                {size > maxSize * 0.8 && (
                  <span className={classNames("font-mono text-xs tabular-nums", tooLarge ? "text-danger" : "text-ink-3")}>
                    {t("text.size", { size: formatBytes(size, lang), max: formatBytes(maxSize, lang) })}
                  </span>
                )}
              </div>
              <textarea
                {...textProps}
                id="secret-text"
                rows={7}
                placeholder={t("text.placeholder")}
                aria-describedby="secret-text-hint"
                className="block min-h-36 w-full resize-y rounded-md border border-line-strong bg-schematic-well px-3 py-2.5 font-mono text-[0.8125rem] leading-normal text-ink placeholder:font-sans placeholder:text-ink-3 focus:border-accent focus:ring-3 focus:ring-accent/20 focus:outline-none"
              />
              <p id="secret-text-hint" className="mt-1.5 text-xs text-ink-3">{t("text.hint")}</p>
            </div>

            <FileField file={file} fileProps={fileProps} dragging={dragging} maxBytes={maxSize} disabled={busy} onClear={onClearFile}/>

            <LifetimePicker options={lifetimes} value={ttl} onChange={onTtl} disabled={busy} format={(s) => formatDuration(s, lang, "short")}/>

            {error && (
              <Notice tone="danger" icon={<CircleAlert className="size-4" aria-hidden="true"/>}>{error}</Notice>
            )}

            <div className="flex justify-end border-t border-line pt-4">
              <button type="submit" disabled={empty || busy} aria-busy={busy} className={classNames(BUTTON_PRIMARY, "w-full sm:w-auto sm:min-w-36")}>
                {busy ? <Spinner/> : <Lock className="size-4" aria-hidden="true"/>}
                {phase === "encrypting" ? t("submit.encrypting") : phase === "uploading" ? t("submit.uploading") : t("submit.idle")}
              </button>
            </div>
          </form>
        )}
        server={(
          <div className="space-y-6">
            <div>
              <h2 className={LABEL}>{schematic("server.willStore")}</h2>
              <dl className="mt-1">
                <Row label={about("server.storedItems.blob")} mono>
                  {empty ? <span className="text-ink-3">—</span> : formatBytes(size + OVERHEAD, lang)}
                </Row>
                <Row label={about("server.storedItems.tokenHash")} mono>{formatBytes(TOKEN_HASH_BYTES, lang)}</Row>
                <Row label={t("lifetime.label")}>{formatDuration(ttl, lang)}</Row>
              </dl>
            </div>
            <NeverSent/>
          </div>
        )}
      />

      <ul className="mx-auto mt-5 grid max-w-5xl gap-x-8 gap-y-3 px-1 text-xs text-ink-3 md:grid-cols-[repeat(3,minmax(0,1fr))_auto]">
        <Point title={t("points.encrypted.title")} body={t("points.encrypted.body")}/>
        <Point title={t("points.once.title")} body={t("points.once.body")}/>
        <Point title={t("points.expires.title")} body={t("points.expires.body", { max: formatDuration(appConfig.ttl.max, lang) })}/>
        <li>
          <Link to="/how-it-works" className={classNames(LINK, "inline-flex items-center gap-1 whitespace-nowrap")}>
            {t("points.more")}
            <ArrowRight className="size-3.5 rtl:-scale-x-100" aria-hidden="true"/>
          </Link>
        </li>
      </ul>
    </>
  );
}

interface PointProps {
  title: string;
  body: string;
}

const Point = ({ title, body }: PointProps) => (
  <li>
    <span className="block font-medium text-ink-2">{title}</span>
    {body}
  </li>
);

interface FileFieldProps {
  file: File | null;
  fileProps: InputHTMLAttributes<HTMLInputElement>;
  dragging: boolean;
  maxBytes: number;
  disabled: boolean;
  onClear: () => void;
}

// FileField picks the one file of a secret. The form around it takes a drop anywhere.
function FileField({ file, fileProps, dragging, maxBytes, disabled, onClear }: FileFieldProps) {
  const { t, i18n } = useTranslation("create");
  const inputId = useId();

  if (file) {
    return (
      <div className="flex min-h-10 items-center gap-2.5 rounded-md border border-line-strong bg-schematic-well ps-3 pe-1 sm:pe-0.5">
        <FileIcon className="size-4 shrink-0 text-ink-3" aria-hidden="true"/>
        <p className="min-w-0 flex-1 truncate text-[0.8125rem] font-medium text-ink" dir="auto" title={file.name}>{file.name}</p>
        <p className="shrink-0 font-mono text-xs text-ink-3 tabular-nums">{formatBytes(file.size, i18n.language)}</p>
        <button type="button" onClick={onClear} disabled={disabled} className={ICON_BUTTON}>
          <X className="size-4" aria-hidden="true"/>
          <span className="sr-only">{t("file.remove", { name: file.name })}</span>
        </button>
      </div>
    );
  }

  return (
    <div>
      <input {...fileProps} id={inputId} className="peer sr-only"/>
      <label
        htmlFor={inputId}
        className={classNames(
          "flex min-h-10 flex-wrap items-center gap-x-2.5 gap-y-0.5 rounded-md border border-dashed px-3 py-2 text-[0.8125rem] transition-colors peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent",
          dragging ? "border-accent bg-accent-soft text-ink" : "border-line-strong text-ink-2 hover:border-ink-3 hover:bg-surface-2",
          disabled ? "cursor-not-allowed opacity-60" : "cursor-pointer"
        )}
      >
        {dragging
          ? <Upload className="size-4 shrink-0 text-accent" aria-hidden="true"/>
          : <Paperclip className="size-4 shrink-0 text-ink-3" aria-hidden="true"/>}
        <span className="flex-1">
          {dragging ? t("file.drop") : (
            <>
              <span className="font-medium text-ink">{t("file.choose")}</span>{" "}
              {t("file.orDrop")}
            </>
          )}
        </span>
        <span className="shrink-0 text-xs text-ink-3">{t("file.limit", { size: formatBytes(maxBytes, i18n.language) })}</span>
      </label>
    </div>
  );
}

interface LifetimePickerProps {
  options: number[];
  value: number;
  onChange: (seconds: number) => void;
  disabled: boolean;
  format: (seconds: number) => string;
}

// LifetimePicker is a radio group drawn as one segmented control. The cells grow to fill each
// row, so the lines between them hold whatever number of lifetimes the server allows. On a phone
// the rows are kept even: six lifetimes are three and three, not four and two.
function LifetimePicker({ options, value, onChange, disabled, format }: LifetimePickerProps) {
  const { t } = useTranslation("create");
  const name = useId();
  const perRow = Math.ceil(options.length / Math.ceil(options.length / 4));

  return (
    <fieldset disabled={disabled} className="min-w-0">
      <legend className={classNames(FIELD_LABEL, "mb-2")}>{t("lifetime.label")}</legend>
      <div
        className="flex flex-wrap gap-px overflow-hidden rounded-md border border-line-strong bg-line-strong"
        style={{ "--schematic-per-row": perRow } as CSSProperties}
      >
        {options.map((seconds) => (
          <label key={seconds} className="relative flex-1 basis-[calc(100%/var(--schematic-per-row)-1px)] cursor-pointer has-disabled:cursor-not-allowed sm:basis-[4.25rem]">
            <input type="radio" name={name} value={seconds} checked={seconds === value} onChange={() => onChange(seconds)} className="peer sr-only"/>
            <span className="flex h-10 items-center justify-center bg-schematic-well px-1 text-[0.8125rem] whitespace-nowrap text-ink-2 transition-colors peer-checked:bg-surface peer-checked:font-medium peer-checked:text-ink peer-checked:shadow-[inset_0_-2px_0_var(--accent)] peer-focus-visible:outline-2 peer-focus-visible:-outline-offset-2 peer-focus-visible:outline-accent hover:text-ink sm:h-8">
              {format(seconds)}
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}

export function Sealed({ link, id, size, expiresAt, canShare, onShare, onReset }: SealedProps) {
  const { t, i18n } = useTranslation("create");
  const schematic = useTranslation("schematic").t;
  const about = useTranslation("about").t;
  const lang = i18n.language;

  return (
    <Frame
      browser={(
        <div className="space-y-5">
          <div>
            <h1 tabIndex={-1} className="text-xl leading-snug font-semibold text-balance text-ink focus:outline-none">{t("sealed.title")}</h1>
            <p className="mt-1 max-w-prose text-pretty text-ink-2">{t("sealed.lead")}</p>
          </div>

          <div>
            <p id="share-link-label" className={classNames(FIELD_LABEL, "mb-2")}>{t("sealed.linkLabel")}</p>
            <LinkAnatomy link={link} labelledBy="share-link-label"/>
          </div>

          <Notice tone="warning" icon={<TriangleAlert className="size-4" aria-hidden="true"/>}>
            {t("sealed.onlyNow")}
          </Notice>

          <div className="flex flex-col gap-2 border-t border-line pt-4 sm:flex-row sm:items-center">
            <CopyButton text={link} label={t("sealed.copy")} copiedMessage={t("sealed.copied")} variant="primary" className="sm:min-w-36"/>
            {canShare && (
              <button type="button" onClick={onShare} className={BUTTON_SECONDARY}>
                <Share2 className="size-4" aria-hidden="true"/>
                {t("sealed.share")}
              </button>
            )}
            <button type="button" onClick={onReset} className={classNames(BUTTON_GHOST, "sm:ms-auto")}>
              <Plus className="size-4" aria-hidden="true"/>
              {t("sealed.another")}
            </button>
          </div>
        </div>
      )}
      server={(
        <div className="space-y-6">
          <div>
            <h2 className={LABEL}>{schematic("server.storedNow")}</h2>
            <dl className="mt-1">
              <Row label={about("link.parts.id.name")} mono><span dir="ltr">{id}</span></Row>
              <Row label={about("server.storedItems.blob")} mono>{formatBytes(size, lang)}</Row>
              <Row label={about("server.storedItems.tokenHash")} mono>{formatBytes(TOKEN_HASH_BYTES, lang)}</Row>
              <Row label={about("server.storedItems.expiry")} note={formatDateTime(expiresAt, lang)}>{formatRelative(expiresAt, lang)}</Row>
              <Row label={t("sealed.views")} note={t("sealed.onceDetail")}>{t("sealed.once")}</Row>
            </dl>
          </div>
          <NeverSent/>
        </div>
      )}
    />
  );
}
