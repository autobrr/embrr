import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, CircleAlert, EyeOff, Flame, Lock, Plus, Share2, ShieldCheck, Timer } from "lucide-react";

import type { ComposeProps, SealedProps } from "@designs/types";
import { appConfig, classNames, formatBytes, formatDateTime, formatDuration, formatRelative } from "@utils/utils";

import { FileField, LifetimePicker } from "./inputs";
import { BUTTON_GHOST, BUTTON_PRIMARY, BUTTON_SECONDARY, CARD, LINK } from "./styles";
import { CopyButton, Notice, Spinner } from "./ui";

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
    <div className="ember-compose mx-auto max-w-2xl">
      <div className="ember-compose-head mb-8 text-center sm:mb-10">
        <h1 tabIndex={-1} className="text-balance text-3xl font-semibold tracking-tight text-ink focus:outline-none sm:text-4xl">{t("title")}</h1>
        <p className="ember-compose-lead mx-auto mt-3 max-w-lg text-pretty text-[15px] leading-relaxed text-ink-2 sm:text-base">{t("lead")}</p>
      </div>

      <form
        onSubmit={onSubmit}
        {...dropProps}
        aria-busy={busy}
        className={classNames(CARD, "ember-compose-form space-y-6 p-5 transition sm:p-7", dragging && "border-accent ring-4 ring-accent/15")}
      >
        <div>
          <div className="mb-2 flex items-baseline justify-between gap-3">
            <label htmlFor="secret-text" className="text-sm font-medium text-ink">{t("text.label")}</label>
            {size > maxSize * 0.8 && (
              <span className={classNames("text-xs tabular-nums", tooLarge ? "text-danger" : "text-ink-3")}>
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
            className="block min-h-36 w-full resize-y rounded-xl border border-line bg-surface-2 px-4 py-3 font-mono text-sm leading-relaxed text-ink placeholder:font-sans placeholder:text-ink-3 focus:border-accent focus:bg-surface focus:outline-none focus:ring-4 focus:ring-accent/15"
          />
          <p id="secret-text-hint" className="mt-2 text-xs text-ink-3">{t("text.hint")}</p>
        </div>

        <FileField file={file} fileProps={fileProps} dragging={dragging} maxBytes={maxSize} disabled={busy} onClear={onClearFile}/>

        <LifetimePicker
          options={lifetimes}
          value={ttl}
          onChange={onTtl}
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
              <div className="animate-progress h-full w-2/5 rounded-full bg-accent-strong"/>
            </div>
          )}
        </div>
      </form>

      <ul className="ember-compose-points mt-8 grid gap-4 text-sm text-ink-2 sm:grid-cols-3">
        <Point icon={<ShieldCheck className="size-4" aria-hidden="true"/>} title={t("points.encrypted.title")} body={t("points.encrypted.body")}/>
        <Point icon={<EyeOff className="size-4" aria-hidden="true"/>} title={t("points.once.title")} body={t("points.once.body")}/>
        <Point icon={<Timer className="size-4" aria-hidden="true"/>} title={t("points.expires.title")} body={t("points.expires.body", { max: formatDuration(appConfig.ttl.max, lang) })}/>
      </ul>
      <p className="ember-compose-more mt-6 text-center text-sm">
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
    <span className="ember-tile-sm mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-accent">{icon}</span>
    <span>
      <span className="block font-medium text-ink">{title}</span>
      <span className="text-ink-3">{body}</span>
    </span>
  </li>
);

export function Sealed({ link, expiresAt, linkProps, canShare, onShare, onReset }: SealedProps) {
  const { t, i18n } = useTranslation("create");
  const lang = i18n.language;

  return (
    <div className="mx-auto max-w-2xl">
      <div className={classNames(CARD, "p-5 sm:p-8")}>
        <div className="flex items-start gap-4">
          <div className="ember-tile ember-glow flex size-12 shrink-0 items-center justify-center rounded-2xl bg-accent-soft text-accent">
            <Flame className="size-6" aria-hidden="true"/>
          </div>
          <div className="min-w-0">
            <h1 tabIndex={-1} className="text-2xl font-semibold tracking-tight text-ink focus:outline-none">{t("sealed.title")}</h1>
            <p className="mt-1.5 text-pretty text-[15px] leading-relaxed text-ink-2">{t("sealed.lead")}</p>
          </div>
        </div>

        <div className="mt-7">
          <label htmlFor="share-link" className="mb-2 block text-sm font-medium text-ink">{t("sealed.linkLabel")}</label>
          <input
            {...linkProps}
            id="share-link"
            className="block w-full truncate rounded-xl border border-line bg-surface-2 px-4 py-3 font-mono text-sm text-ink focus:border-accent focus:outline-none focus:ring-4 focus:ring-accent/15"
          />
          <div className="mt-3 flex flex-col gap-2 sm:flex-row">
            <CopyButton
              text={link}
              label={t("sealed.copy")}
              copiedMessage={t("sealed.copied")}
              variant="primary"
              className="sm:flex-1"
            />
            {canShare && (
              <button type="button" onClick={onShare} className={classNames(BUTTON_SECONDARY, "sm:w-auto")}>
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
              {formatRelative(expiresAt, lang)}
              <span className="block text-xs font-normal text-ink-3">{formatDateTime(expiresAt, lang)}</span>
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

        <Notice tone="warning" className="mt-6" icon={<CircleAlert className="size-4 text-accent" aria-hidden="true"/>}>
          {t("sealed.onlyNow")}
        </Notice>
      </div>

      <div className="ember-after mt-6 flex justify-center">
        <button type="button" onClick={onReset} className={BUTTON_GHOST}>
          <Plus className="size-4" aria-hidden="true"/>
          {t("sealed.another")}
        </button>
      </div>
    </div>
  );
}
