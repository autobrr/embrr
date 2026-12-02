import { useId } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, Paperclip, Share2, X } from "lucide-react";

import type { ComposeProps, SealedProps } from "@designs/types";
import { appConfig, classNames, formatBytes, formatDateTime, formatDuration, formatRelative } from "@utils/utils";

import { BLOCK_OUTLINE, BLOCK_SOLID, TEXT_LINK } from "./styles";
import { CopyButton, Countdown, Note } from "./ui";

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
  const fileId = useId();
  const ttlName = useId();

  return (
    <div data-heat="cold" {...dropProps}>
      <h1 tabIndex={-1} className="burn-poster focus:outline-none">{t("title")}</h1>
      <p className="mt-5 max-w-[40ch] text-lg text-pretty text-ink-2 sm:mt-6">{t("lead")}</p>

      <form onSubmit={onSubmit} aria-busy={busy} className="mt-10 grid gap-x-8 gap-y-6 lg:grid-cols-12">
        <div className="flex min-w-0 flex-col lg:col-span-7">
          <div className="mb-2 flex items-baseline justify-between gap-4">
            <label htmlFor="burn-secret" className="burn-label">{t("text.label")}</label>
            {size > maxSize * 0.8 && (
              <span className={classNames("font-mono text-xs tabular-nums", tooLarge ? "text-danger" : "text-ink-3")}>
                {t("text.size", { size: formatBytes(size, lang), max: formatBytes(maxSize, lang) })}
              </span>
            )}
          </div>
          <textarea
            {...textProps}
            id="burn-secret"
            rows={7}
            placeholder={t("text.placeholder")}
            aria-describedby="burn-secret-hint"
            className="block min-h-48 w-full flex-1 resize-y border-2 border-line-strong bg-transparent px-4 py-3.5 font-mono text-[0.9375rem] leading-[1.6] text-ink placeholder:font-sans placeholder:text-ink-3 read-only:text-ink-2"
          />
          <p id="burn-secret-hint" className="mt-2 text-sm text-ink-3">{t("text.hint")}</p>
        </div>

        <div className="flex min-w-0 flex-col gap-5 lg:col-span-5 lg:pt-[1.4375rem]">
          {file ? (
            <div className="flex min-h-14 items-center gap-3 border-2 border-line-strong ps-4 pe-1.5">
              <Paperclip className="size-4 shrink-0 text-ink-2" strokeWidth={2.5} aria-hidden="true"/>
              <div className="min-w-0 flex-1 py-2">
                <p className="truncate font-medium" dir="auto" title={file.name}>{file.name}</p>
                <p className="font-mono text-xs text-ink-3">{formatBytes(file.size, lang)}</p>
              </div>
              <button type="button" onClick={onClearFile} disabled={busy} className="inline-flex size-10 shrink-0 items-center justify-center text-ink-2 hover:bg-ink hover:text-canvas cursor-pointer disabled:cursor-not-allowed">
                <X className="size-5" strokeWidth={2.5} aria-hidden="true"/>
                <span className="sr-only">{t("file.remove", { name: file.name })}</span>
              </button>
            </div>
          ) : (
            <div>
              <input {...fileProps} id={fileId} className="peer sr-only"/>
              <label
                htmlFor={fileId}
                className={classNames(
                  "flex min-h-14 flex-wrap items-center gap-x-3 gap-y-1 border-2 border-dashed border-ink-3 px-4 py-3 transition-colors peer-focus-visible:outline-2 peer-focus-visible:outline-offset-[3px] peer-focus-visible:outline-ink",
                  busy ? "cursor-not-allowed opacity-60" : "hover:border-ink cursor-pointer"
                )}
              >
                <Paperclip className="size-4 shrink-0" strokeWidth={2.5} aria-hidden="true"/>
                <span className="flex-1">
                  <span className="burn-label">{t("file.choose")}</span>{" "}
                  <span className="text-sm text-ink-2">{t("file.orDrop")}</span>
                </span>
                <span className="text-xs whitespace-nowrap text-ink-3">{t("file.limit", { size: formatBytes(maxSize, lang) })}</span>
              </label>
            </div>
          )}

          <fieldset disabled={busy} className="min-w-0">
            <legend className="burn-label mb-2">{t("lifetime.label")}</legend>
            <div className="flex flex-wrap gap-0.5 border-2 border-line-strong bg-line-strong">
              {lifetimes.map((seconds) => (
                <label key={seconds} className="relative flex-1 basis-[30%] sm:basis-0 cursor-pointer has-disabled:cursor-not-allowed">
                  <input
                    type="radio"
                    name={ttlName}
                    value={seconds}
                    checked={seconds === ttl}
                    onChange={() => onTtl(seconds)}
                    className="peer sr-only"
                  />
                  <span className="burn-label flex h-12 items-center justify-center bg-canvas px-2 whitespace-nowrap text-ink-2 transition-colors hover:text-ink peer-checked:bg-ink peer-checked:text-canvas peer-focus-visible:relative peer-focus-visible:z-10 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-[3px] peer-focus-visible:outline-ink">
                    {formatDuration(seconds, lang, "short")}
                  </span>
                </label>
              ))}
            </div>
          </fieldset>

          {error && (
            <p role="alert" className="border-s-4 border-danger ps-4 text-sm font-medium text-pretty text-danger">{error}</p>
          )}

          <button
            type="submit"
            disabled={empty || busy}
            className={classNames(
              "burn-head relative mt-auto min-h-[4.5rem] w-full overflow-hidden px-6 py-3",
              empty && !busy ? "inline-flex items-center justify-center gap-3 bg-burn-unlit text-center text-burn-unlit-ink cursor-not-allowed" : BLOCK_SOLID
            )}
          >
            {phase === "encrypting" ? t("submit.encrypting") : phase === "uploading" ? t("submit.uploading") : t("submit.idle")}
            {!busy && <ArrowRight className="size-7 shrink-0 rtl:-scale-x-100" strokeWidth={3} aria-hidden="true"/>}
            {busy && (
              <span className="absolute inset-x-0 bottom-0 h-1.5 bg-accent-ink/25" aria-hidden="true">
                <span className="animate-progress block h-full w-2/5 bg-accent-ink"/>
              </span>
            )}
          </button>
        </div>
      </form>

      <ul className="mt-16 border-t-2 border-line-strong">
        {POINTS.map((point) => (
          <li key={point} className="grid gap-x-8 gap-y-1.5 border-b border-line py-5 sm:grid-cols-12 sm:items-baseline">
            <h2 className="burn-subhead sm:col-span-4">{t(`points.${point}.title`)}</h2>
            <p className="max-w-[56ch] text-ink-2 sm:col-span-8">
              {point === "expires" ? t("points.expires.body", { max: formatDuration(appConfig.ttl.max, lang) }) : t(`points.${point}.body`)}
            </p>
          </li>
        ))}
      </ul>
      <p className="mt-4">
        <Link to="/how-it-works" className={classNames(TEXT_LINK, "burn-label inline-flex min-h-10 items-center gap-2")}>
          {t("points.more")}
          <ArrowRight className="size-4 rtl:-scale-x-100" strokeWidth={2.5} aria-hidden="true"/>
        </Link>
      </p>

      {dragging && (
        <div className="pointer-events-none fixed inset-0 z-40 flex items-center justify-center border-[6px] border-burn-ember bg-canvas/90 p-8">
          <p className="burn-poster max-w-[12ch] text-center">{t("file.drop")}</p>
        </div>
      )}
    </div>
  );
}

export function Sealed({ link, expiresAt, canShare, onShare, onReset }: SealedProps) {
  const { t, i18n } = useTranslation("create");
  const lang = i18n.language;

  return (
    <div data-heat="live">
      <h1 tabIndex={-1} className="burn-poster focus:outline-none">{t("sealed.title")}</h1>
      <p className="mt-5 max-w-[44ch] text-lg font-medium text-pretty sm:mt-6">{t("sealed.lead")}</p>

      <div className="mt-10 grid gap-x-12 gap-y-10 lg:grid-cols-12">
        <section className="min-w-0 lg:col-span-7" aria-labelledby="burn-link-label">
          <h2 id="burn-link-label" className="burn-label mb-2">{t("sealed.linkLabel")}</h2>
          <p dir="ltr" className="border-y-2 border-line-strong py-5 font-mono text-[0.9375rem] leading-[1.6] font-medium break-all select-all sm:text-[1.0625rem]">{link}</p>
          <div className="mt-5 flex flex-col gap-3 sm:flex-row">
            <CopyButton text={link} label={t("sealed.copy")} copiedMessage={t("sealed.copied")} variant="solid" className="burn-head min-h-[4.5rem] px-6 py-3 sm:flex-1"/>
            {canShare && (
              <button type="button" onClick={onShare} className={classNames(BLOCK_OUTLINE, "burn-subhead min-h-14 px-6 py-3 sm:min-h-[4.5rem]")}>
                <Share2 className="size-5 shrink-0" strokeWidth={2.5} aria-hidden="true"/>
                {t("sealed.share")}
              </button>
            )}
          </div>
        </section>

        <dl className="min-w-0 space-y-8 lg:col-span-5">
          <div>
            <dt className="burn-label mb-2">{t("sealed.expires")}</dt>
            <dd>
              <Countdown until={expiresAt}/>
              <p className="mt-3 font-medium">
                {formatRelative(expiresAt, lang)}
                <span className="text-ink-2"> · {formatDateTime(expiresAt, lang)}</span>
              </p>
            </dd>
          </div>
          <div>
            <dt className="burn-label mb-2">{t("sealed.views")}</dt>
            <dd>
              <p className="burn-head">{t("sealed.once")}</p>
              <p className="mt-1.5 font-medium text-ink-2">{t("sealed.onceDetail")}</p>
            </dd>
          </div>
        </dl>
      </div>

      <Note className="mt-12 font-medium">{t("sealed.onlyNow")}</Note>

      <p className="mt-8">
        <button type="button" onClick={onReset} className={classNames(TEXT_LINK, "burn-label inline-flex min-h-10 items-center")}>{t("sealed.another")}</button>
      </p>
    </div>
  );
}
