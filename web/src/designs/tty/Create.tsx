import { useId, type ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import type { ComposeProps, SealedProps } from "@designs/types";
import { appConfig, classNames, formatBytes, formatDateTime, formatDuration, formatRelative, serverUrl } from "@utils/utils";

import { createCommand, viewCommand } from "./command";
import { Command, CopyKey, Cursor, Echo, Line } from "./ui";

// The form is one grid, so every label sits in the same column and every field starts on the same
// character. On a phone the label goes above its field.
const FORM_GRID = "grid gap-y-2.75 sm:grid-cols-[fit-content(16ch)_minmax(0,1fr)] sm:gap-x-[2ch]";
const ROW = "sm:col-span-2 sm:grid sm:grid-cols-subgrid";
const LABEL = "text-ink-3 lowercase sm:pt-2.75";

export function Compose({
  textProps,
  fileProps,
  dropProps,
  dragging,
  text,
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
  const { t: tView } = useTranslation("view");
  const lang = i18n.language;
  const textId = useId();
  const fileId = useId();
  const lifetimeName = useId();
  const command = createCommand(ttl, file ? file.name : null, text !== "");

  return (
    <div className="space-y-5.5">
      <Echo command={command}/>

      <header>
        <Line glyph="#">
          <h1 tabIndex={-1} className="font-semibold text-ink focus:outline-none">{t("title")}</h1>
        </Line>
        <Line glyph="#" className="text-ink-2">
          <p>{t("lead")}</p>
        </Line>
      </header>

      <form
        onSubmit={onSubmit}
        {...dropProps}
        aria-busy={busy}
        className={classNames(FORM_GRID, "outline-offset-[10px] outline-accent outline-dashed", dragging ? "outline-1" : "outline-0")}
      >
        <div className={ROW}>
          <label htmlFor={textId} className={LABEL}>{t("text.label")}</label>
          <div className="min-w-0">
            <textarea
              {...textProps}
              id={textId}
              rows={6}
              placeholder={t("text.placeholder")}
              aria-describedby={`${textId}-hint`}
              className="tty-box tty-input block min-h-[154px] w-full resize-y"
            />
            <div className="flex flex-wrap justify-between gap-x-[2ch] text-ink-3">
              <p id={`${textId}-hint`}>{t("text.hint")}</p>
              {size > maxSize * 0.8 && (
                <p className={classNames("ms-auto tabular-nums", tooLarge && "text-danger")}>
                  {t("text.size", { size: formatBytes(size, lang), max: formatBytes(maxSize, lang) })}
                </p>
              )}
            </div>
          </div>
        </div>

        <div className={ROW}>
          <span className={LABEL} aria-hidden="true">{tView("revealed.file")}</span>
          <div className="tty-file min-w-0">
            <input {...fileProps} id={fileId} className="tty-peer sr-only"/>
            {file
              ? (
                <div className="flex items-baseline gap-x-[2ch]">
                  <label htmlFor={fileId} className="tty-name min-w-0 break-all" dir="auto">{file.name}</label>
                  <p className="shrink-0 text-ink-3">{formatBytes(file.size, lang)}</p>
                  <button type="button" onClick={onClearFile} disabled={busy} className="tty-btn shrink-0" aria-label={t("file.remove", { name: file.name })}>
                    <span aria-hidden="true">x</span>
                  </button>
                </div>
              )
              : dragging
                ? (
                  <Line glyph=">" glyphClassName="text-accent" className="py-2.75 text-ink">
                    <label htmlFor={fileId}>{t("file.drop")}</label>
                  </Line>
                )
                : (
                  <div className="flex flex-wrap items-baseline gap-x-[1ch]">
                    <label htmlFor={fileId} className="tty-btn" aria-disabled={busy}>
                      <span>{t("file.choose")}</span>
                    </label>
                    <p className="text-ink-2">{t("file.orDrop")}</p>
                    <p className="text-ink-3 sm:ms-auto">{t("file.limit", { size: formatBytes(maxSize, lang) })}</p>
                  </div>
                )}
          </div>
        </div>

        <div className={ROW}>
          <span className={LABEL} aria-hidden="true">{t("lifetime.label")}</span>
          <fieldset disabled={busy} className="min-w-0">
            <legend className="sr-only">{t("lifetime.label")}</legend>
            <div className="-mx-[1ch] flex flex-wrap sm:mx-0">
              {lifetimes.map((seconds) => (
                <label key={seconds}>
                  <input
                    type="radio"
                    name={lifetimeName}
                    value={seconds}
                    checked={seconds === ttl}
                    onChange={() => onTtl(seconds)}
                    className="tty-peer sr-only"
                  />
                  <span className="tty-opt">{formatDuration(seconds, lang, "short")}</span>
                </label>
              ))}
            </div>
          </fieldset>
        </div>

        <div className="min-w-0 sm:col-start-2">
          <button type="submit" disabled={empty || busy} className="tty-btn tty-btn-primary">
            <span>{t("submit.idle")}</span>
          </button>

          <div role="status">
            {busy && (
              <>
                <Output done={phase === "uploading"}>{t("submit.encrypting")}</Output>
                {phase === "uploading" && <Output>{t("submit.uploading")}</Output>}
              </>
            )}
          </div>

          {error && (
            <Line glyph="!" glyphClassName="text-danger" className="text-danger">
              <p role="alert">{error}</p>
            </Line>
          )}
        </div>
      </form>

      <section className="border-t border-line pt-[21px]">
        <ul className="grid gap-y-2.75 sm:grid-cols-[fit-content(24ch)_minmax(0,1fr)] sm:gap-x-[2ch] sm:gap-y-0">
          <Point title={t("points.encrypted.title")} body={t("points.encrypted.body")}/>
          <Point title={t("points.once.title")} body={t("points.once.body")}/>
          <Point title={t("points.expires.title")} body={t("points.expires.body", { max: formatDuration(appConfig.ttl.max, lang) })}/>
        </ul>
        <p className="mt-5.5 flex gap-x-[1ch]">
          <Link to="/how-it-works" className="tty-link">{t("points.more")}</Link>
          <span aria-hidden="true" className="text-ink-3">-&gt;</span>
        </p>
      </section>
    </div>
  );
}

interface OutputProps {
  // done is a step that is over: it stays on screen, dimmed, without the cursor.
  done?: boolean;
  children: ReactNode;
}

const Output = ({ done, children }: OutputProps) => (
  <Line glyph=">" className={done ? "text-ink-3" : "text-ink"}>
    <p>
      {children}
      {!done && <Cursor/>}
    </p>
  </Line>
);

interface PointProps {
  title: string;
  body: string;
}

const Point = ({ title, body }: PointProps) => (
  <li className={ROW}>
    <Line glyph="#" className="text-ink-2">{title}</Line>
    <p className="ps-[2ch] text-ink-3 sm:ps-0">{body}</p>
  </li>
);

export function Sealed({ link, id, size, ttl, fileName, hasText, expiresAt, canShare, onShare, onReset }: SealedProps) {
  const { t, i18n } = useTranslation("create");
  const { t: tAbout } = useTranslation("about");
  const lang = i18n.language;
  const hash = link.indexOf("#");

  return (
    <div className="space-y-5.5">
      <Echo command={createCommand(ttl, fileName, hasText)}/>

      <header>
        <Line glyph="#">
          <h1 tabIndex={-1} className="font-semibold text-ink focus:outline-none">{t("sealed.title")}</h1>
        </Line>
        <Line glyph="#" className="text-ink-2">
          <p>{t("sealed.lead")}</p>
        </Line>
      </header>

      <div>
        <p className="tty-box break-all" dir="ltr">
          <span className="sr-only">{t("sealed.linkLabel")}: </span>
          <span className="select-all">
            {link.slice(0, hash)}
            <span className="text-accent">{link.slice(hash)}</span>
          </span>
        </p>
        <div className="flex flex-wrap gap-x-[2ch]">
          <CopyKey text={link} label={t("sealed.copy")} copiedMessage={t("sealed.copied")} primary/>
          {canShare && (
            <button type="button" onClick={onShare} className="tty-btn">
              <span>{t("sealed.share")}</span>
            </button>
          )}
        </div>
      </div>

      <dl className="grid gap-y-2.75 sm:grid-cols-[fit-content(24ch)_minmax(0,1fr)] sm:gap-x-[2ch] sm:gap-y-0">
        <Fact label={t("sealed.expires")}>
          {formatRelative(expiresAt, lang)}
          <span className="text-ink-3"> · {formatDateTime(expiresAt, lang)}</span>
        </Fact>
        <Fact label={t("sealed.views")}>
          {t("sealed.once")}
          <span className="text-ink-3"> · {t("sealed.onceDetail")}</span>
        </Fact>
        <Fact label={tAbout("server.storedItems.blob")}>
          {formatBytes(size, lang)}
          <span className="text-ink-3"> · {tAbout("link.parts.id.name")} <span dir="ltr">{id}</span></span>
        </Fact>
      </dl>

      <Line glyph="!" className="text-ink">
        <p>{t("sealed.onlyNow")}</p>
      </Line>

      <Command code={viewCommand(serverUrl(), id)} copyText={viewCommand(serverUrl(), id, link)}/>

      <button type="button" onClick={onReset} className="tty-btn">
        <span>{t("sealed.another")}</span>
      </button>
    </div>
  );
}

interface FactProps {
  label: string;
  children: ReactNode;
}

const Fact = ({ label, children }: FactProps) => (
  <div className={ROW}>
    <dt className="text-ink-3 lowercase">{label}</dt>
    <dd className="text-ink">{children}</dd>
  </div>
);
