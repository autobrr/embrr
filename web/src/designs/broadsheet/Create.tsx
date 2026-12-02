import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, Paperclip, Share2, X } from "lucide-react";

import type { ComposeProps, SealedProps } from "@designs/types";
import { appConfig, classNames, formatBytes, formatDateTime, formatDuration, formatRelative } from "@utils/utils";

import { BANNER, BANNER_OUTLINE, COLUMNS, LINK, MAIN } from "./styles";
import { Brief, Columns, CopyButton, Kicker, Note, ProgressRule, Screen } from "./ui";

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
  const { t, i18n } = useTranslation(["create", "common", "view"]);
  const lang = i18n.language;
  const numeral = new Intl.NumberFormat(lang);

  return (
    <Screen kicker={t("common:nav.create")} title={t("title")} deck={<p>{t("lead")}</p>}>
      <form onSubmit={onSubmit} {...dropProps} aria-busy={busy} className={COLUMNS}>
        <div className={MAIN}>
          <Part numeral={numeral.format(1)} wide className="border-t-[3px] border-ink focus-within:border-accent">
            <div className="flex items-baseline justify-between gap-4">
              <label htmlFor="secret-text" className="broadsheet-kicker text-ink">{t("text.label")}</label>
              {size > maxSize * 0.8 && (
                <span className={classNames("text-[0.875rem] leading-none tabular-nums", tooLarge ? "text-danger" : "text-ink-3")}>
                  {t("text.size", { size: formatBytes(size, lang), max: formatBytes(maxSize, lang) })}
                </span>
              )}
            </div>
            <textarea
              {...textProps}
              id="secret-text"
              rows={6}
              placeholder={t("text.placeholder")}
              aria-describedby="secret-text-hint"
              className="mt-3 block min-h-40 w-full resize-y border-b border-line bg-transparent pb-3 font-mono text-[0.9375rem] leading-[1.6] text-ink placeholder:font-serif placeholder:text-[1.0625rem] placeholder:text-ink-3 placeholder:italic focus:border-accent focus:outline-none lg:min-h-[13.5rem]"
            />
            <p id="secret-text-hint" className="mt-2 broadsheet-small text-ink-3">{t("text.hint")}</p>
          </Part>
        </div>

        <div className="min-w-0 lg:col-span-4">
          <Part
            numeral={numeral.format(2)}
            className={classNames("lg:border-t-[3px]", dragging ? "border-t border-accent bg-accent-soft" : "border-t border-line lg:border-ink")}
          >
            <div className="flex items-baseline justify-between gap-4">
              <p className="broadsheet-kicker text-ink">{t("view:revealed.file")}</p>
              <span className="pe-1 text-[0.875rem] leading-none text-ink-3">{t("file.limit", { size: formatBytes(maxSize, lang) })}</span>
            </div>
            {file ? (
              <div className="mt-1 flex min-h-11 items-center gap-3">
                <Paperclip className="size-4 shrink-0 text-ink-3" aria-hidden="true"/>
                <p className="min-w-0 flex-1 truncate font-mono text-[0.9375rem] text-ink" dir="auto" title={file.name}>{file.name}</p>
                <span className="shrink-0 text-[0.875rem] whitespace-nowrap text-ink-3 tabular-nums">{formatBytes(file.size, lang)}</span>
                <button type="button" onClick={onClearFile} disabled={busy} className="-ms-2 inline-flex size-11 shrink-0 items-center justify-center text-ink-3 transition-colors hover:text-ink cursor-pointer disabled:cursor-not-allowed">
                  <X className="size-4" aria-hidden="true"/>
                  <span className="sr-only">{t("file.remove", { name: file.name })}</span>
                </button>
              </div>
            ) : (
              <div className="mt-1">
                <input {...fileProps} id="secret-file" className="peer sr-only"/>
                <label
                  htmlFor="secret-file"
                  className={classNames(
                    "flex min-h-11 items-center gap-3 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent",
                    busy ? "cursor-not-allowed opacity-60" : "cursor-pointer"
                  )}
                >
                  <Paperclip className={classNames("size-4 shrink-0", dragging ? "text-accent" : "text-ink-3")} aria-hidden="true"/>
                  {dragging
                    ? <span className="font-semibold text-ink">{t("file.drop")}</span>
                    : (
                      <span className="text-ink-2">
                        <span className="text-ink underline decoration-ink-3 decoration-1 underline-offset-4">{t("file.choose")}</span>{" "}
                        {t("file.orDrop")}
                      </span>
                    )}
                </label>
              </div>
            )}
          </Part>

          <Part numeral={numeral.format(3)} className="border-t border-line">
            <fieldset disabled={busy} className="min-w-0">
              <legend className="broadsheet-kicker text-ink">{t("lifetime.label")}</legend>
              <div className="mt-1 grid grid-cols-3 gap-x-4 sm:flex sm:flex-wrap sm:gap-x-8 lg:grid lg:gap-x-4">
                {lifetimes.map((seconds) => (
                  <label key={seconds} className="cursor-pointer has-disabled:cursor-not-allowed">
                    <input type="radio" name="lifetime" value={seconds} checked={seconds === ttl} onChange={() => onTtl(seconds)} className="peer sr-only"/>
                    <span className="inline-flex min-h-11 items-center border-b-[3px] border-transparent whitespace-nowrap text-ink-3 transition-colors hover:text-ink peer-checked:border-ink peer-checked:text-ink peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent">
                      {formatDuration(seconds, lang, "short")}
                    </span>
                  </label>
                ))}
              </div>
            </fieldset>
          </Part>

          {error && <Note tone="danger" role="alert" className="mb-5">{error}</Note>}

          <button type="submit" disabled={empty || busy} className={BANNER}>
            {phase === "encrypting" ? t("submit.encrypting") : phase === "uploading" ? t("submit.uploading") : t("submit.idle")}
            <ArrowRight className="size-6 shrink-0 rtl:-scale-x-100" aria-hidden="true"/>
          </button>
          <ProgressRule className={classNames("mt-2", !busy && "invisible")}/>
        </div>
      </form>

      <ul className="mt-10 border-t border-line lg:mt-12 lg:grid lg:grid-cols-4">
        {POINTS.map((point) => (
          <li key={point} className="border-b border-line pt-3 pb-5 lg:border-b-0 lg:pe-6 lg:not-first:border-s lg:not-first:ps-6">
            <h2 className="font-semibold text-ink">{t(`points.${point}.title`)}</h2>
            <p className="mt-1 broadsheet-small text-ink-2">
              {point === "expires" ? t("points.expires.body", { max: formatDuration(appConfig.ttl.max, lang) }) : t(`points.${point}.body`)}
            </p>
          </li>
        ))}
        <li className="pt-1 lg:border-s lg:border-line lg:ps-6">
          <Link to="/how-it-works" className={classNames(LINK, "inline-flex min-h-11 items-center gap-2 italic")}>
            {t("points.more")}
            <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
          </Link>
        </li>
      </ul>
    </Screen>
  );
}

interface PartProps {
  numeral: string;
  // wide gives the numeral the margin of the main column. The sidebar's is narrower.
  wide?: boolean;
  className?: string;
  children: ReactNode;
}

// Part is one step of the form. The form is a sequence, and its numerals say so.
const Part = ({ numeral, wide, className, children }: PartProps) => (
  <div className={classNames("grid grid-cols-[2.5rem_minmax(0,1fr)] pt-3 pb-5 transition-colors sm:grid-cols-[4.5rem_minmax(0,1fr)]", !wide && "lg:grid-cols-[2.5rem_minmax(0,1fr)]", className)}>
    <span className="broadsheet-numeral pt-0.5 text-ink-3" aria-hidden="true">{numeral}</span>
    <div className="min-w-0">{children}</div>
  </div>
);

export function Sealed({ link, expiresAt, canShare, onShare, onReset }: SealedProps) {
  const { t, i18n } = useTranslation(["create", "broadsheet"]);
  const lang = i18n.language;
  // Everything from the # on is the key, the one part of the link that is secret.
  const hash = link.indexOf("#");
  const address = hash < 0 ? link : link.slice(0, hash);
  const key = hash < 0 ? "" : link.slice(hash);

  return (
    <Screen kicker={t("broadsheet:status.sealed")} tone="ink" title={t("sealed.title")} deck={<p>{t("sealed.lead")}</p>}>
      <Columns
        aside={(
          <>
            <Brief first>
              <Kicker>{t("sealed.expires")}</Kicker>
              <p className="broadsheet-head mt-2 text-ink">{formatRelative(expiresAt, lang)}</p>
              <p className="mt-1 broadsheet-small text-ink-2">{formatDateTime(expiresAt, lang)}</p>
            </Brief>
            <Brief>
              <Kicker>{t("sealed.views")}</Kicker>
              <p className="broadsheet-head mt-2 text-ink">{t("sealed.once")}</p>
              <p className="mt-1 broadsheet-small text-ink-2">{t("sealed.onceDetail")}</p>
            </Brief>
          </>
        )}
      >
        <section aria-labelledby="share-link-label" className="border-t-[3px] border-ink pt-3">
          <h2 id="share-link-label" className="broadsheet-kicker text-ink">{t("sealed.linkLabel")}</h2>
          <p dir="ltr" className="mt-3 border-b border-line pb-4 font-mono text-[1.0625rem] leading-[1.6] break-all text-ink select-all">
            {address}
            <span className="text-accent">{key}</span>
          </p>
          <div className="mt-5 flex flex-col gap-3 sm:flex-row">
            <CopyButton text={link} label={t("sealed.copy")} copiedMessage={t("sealed.copied")} variant="banner" className="sm:flex-1"/>
            {canShare && (
              <button type="button" onClick={onShare} className={BANNER_OUTLINE}>
                <Share2 className="size-5" aria-hidden="true"/>
                {t("sealed.share")}
              </button>
            )}
          </div>
        </section>

        <Note className="mt-10 max-w-[36rem]">{t("sealed.onlyNow")}</Note>
      </Columns>

      <p className="mt-10 border-t border-line pt-1 lg:mt-12">
        <button type="button" onClick={onReset} className={classNames(LINK, "inline-flex min-h-11 items-center gap-2 italic")}>
          {t("sealed.another")}
          <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
        </button>
      </p>
    </Screen>
  );
}
