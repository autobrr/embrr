import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Download, ExternalLink } from "lucide-react";

import type { ViewProps } from "@designs/types";
import { useFileURLs } from "@hooks/useFileURLs";
import type { Envelope, EnvelopeFile } from "@lib/secret";
import { classNames, formatBytes, formatDateTime, formatRelative } from "@utils/utils";

import { BLOCK_OUTLINE, BLOCK_SOLID } from "./styles";
import { CopyButton, Countdown, Fuse, Note } from "./ui";

export function View({ state, onReveal, onRetry }: ViewProps) {
  const { t, i18n } = useTranslation("view");
  const lang = i18n.language;

  const newSecret = (
    <Link to="/" className={classNames(BLOCK_OUTLINE, "burn-subhead min-h-14 px-6 py-3")}>{t("actions.newSecret")}</Link>
  );

  switch (state.kind) {
    case "checking":
      return (
        <div data-heat="cold" role="status">
          <h1 tabIndex={-1} className="burn-poster text-ink-3 focus:outline-none">{t("checking")}</h1>
          <div className="mt-10 h-0.5 overflow-hidden bg-line" aria-hidden="true">
            <div className="animate-progress h-full w-2/5 bg-ink-3"/>
          </div>
        </div>
      );

    case "waiting":
    case "revealing": {
      const revealing = state.kind === "revealing";

      return (
        <div data-heat="live" data-burn-white={revealing ? "" : undefined}>
          <h1 tabIndex={-1} className="burn-poster focus:outline-none">{t("waiting.title")}</h1>
          <p className="mt-5 max-w-[44ch] text-lg font-medium text-pretty sm:mt-6">{t("waiting.body")}</p>

          <div className="mt-10 grid gap-x-12 gap-y-10 lg:grid-cols-12">
            <div className="min-w-0 lg:col-span-7">
              <button type="button" onClick={onReveal} disabled={revealing} className={classNames(BLOCK_SOLID, "burn-action relative min-h-24 w-full overflow-hidden px-6 py-5 sm:min-h-32")}>
                {revealing ? t("waiting.revealing") : t("waiting.reveal")}
                {revealing && (
                  <span className="absolute inset-x-0 bottom-0 h-1.5 bg-accent-ink/25" aria-hidden="true">
                    <span className="animate-progress block h-full w-2/5 bg-accent-ink"/>
                  </span>
                )}
              </button>
              <p className="mt-4 max-w-[52ch] font-medium text-ink-2">{t("waiting.notYet")}</p>
            </div>

            {state.expiresAt && (
              <div className="min-w-0 lg:col-span-5">
                <Countdown until={state.expiresAt}/>
                <p className="mt-3 font-medium text-ink-2">
                  {t("waiting.expires", { relative: formatRelative(state.expiresAt, lang), date: formatDateTime(state.expiresAt, lang) })}
                </p>
              </div>
            )}
          </div>
        </div>
      );
    }

    case "revealed":
      return <Revealed envelope={state.envelope}/>;

    case "gone":
      return (
        <Stopped heat="ash" title={t("gone.title")} actions={newSecret}>
          <p>{t("gone.body")}</p>
          <p className="text-ink-3">{t("gone.next")}</p>
        </Stopped>
      );

    case "unreadable":
      return (
        <Stopped heat="ash" title={t("unreadable.title")} actions={newSecret}>
          <p>{t("unreadable.body")}</p>
          <p className="text-ink-3">{t("unreadable.next")}</p>
        </Stopped>
      );

    case "invalid":
      return (
        <Stopped heat="cold" title={t("invalid.title")} actions={newSecret}>
          <p>{t("invalid.body")}</p>
          <p className="text-ink-3">{t("invalid.next")}</p>
        </Stopped>
      );

    case "unreachable":
      return (
        <Stopped
          heat="cold"
          title={t("unreachable.title")}
          actions={(
            <button type="button" onClick={onRetry} className={classNames(BLOCK_SOLID, "burn-head min-h-[4.5rem] px-8 py-3")}>{t("actions.retry")}</button>
          )}
        >
          <p>{state.during === "check" ? t("unreachable.check") : t("unreachable.reveal")}</p>
        </Stopped>
      );
  }
}

interface StoppedProps {
  heat: "cold" | "ash";
  title: string;
  children: ReactNode;
  actions: ReactNode;
}

// Stopped is a screen with nothing to open: a headline, what happened and one way on. On ash the
// headline is the colour of what is left, under a fuse that has burned out.
const Stopped = ({ heat, title, children, actions }: StoppedProps) => (
  <div data-heat={heat}>
    {heat === "ash" && <Fuse/>}
    <h1 tabIndex={-1} className={classNames("burn-poster focus:outline-none", heat === "ash" && "text-burn-ash")}>{title}</h1>
    <div className="mt-6 max-w-[56ch] space-y-4 text-lg text-pretty text-ink-2 sm:mt-8">{children}</div>
    <div className="mt-10 flex">{actions}</div>
  </div>
);

interface RevealedProps {
  envelope: Envelope;
}

function Revealed({ envelope }: RevealedProps) {
  const { t } = useTranslation("view");

  return (
    <div data-heat="ash">
      <Fuse burning/>
      <h1 tabIndex={-1} className="burn-poster text-burn-ash focus:outline-none">{t("revealed.title")}</h1>
      <p className="mt-5 max-w-[52ch] text-lg text-pretty text-ink-2 sm:mt-6">{t("revealed.burned")}</p>

      {envelope.text !== "" && (
        <section className="mt-10" aria-labelledby="burn-text-label">
          <div className="mb-2 flex items-end justify-between gap-4">
            <h2 id="burn-text-label" className="burn-label text-ink-2">{t("revealed.text")}</h2>
            <CopyButton text={envelope.text} className="burn-label h-10 px-4"/>
          </div>
          <pre dir="auto" className="max-h-[32rem] overflow-auto border-y-2 border-line-strong py-5 font-mono text-[0.9375rem] leading-[1.6] break-words whitespace-pre-wrap text-ink">{envelope.text}</pre>
        </section>
      )}

      {envelope.file && <FileBlock file={envelope.file}/>}

      <Note className="mt-12 text-ink-2">{t("revealed.keep")}</Note>

      <div className="mt-10 flex">
        <Link to="/" className={classNames(BLOCK_OUTLINE, "burn-subhead min-h-14 px-6 py-3")}>{t("actions.newSecret")}</Link>
      </div>
    </div>
  );
}

interface FileBlockProps {
  file: EnvelopeFile;
}

function FileBlock({ file }: FileBlockProps) {
  const { t, i18n } = useTranslation("view");
  const urls = useFileURLs(file);

  return (
    <section className="mt-10" aria-labelledby="burn-file-label">
      <h2 id="burn-file-label" className="burn-label mb-2 text-ink-2">{t("revealed.file")}</h2>
      {urls?.preview && (
        <div className="flex justify-center border-2 border-b-0 border-line-strong bg-surface p-3 sm:p-5">
          <img src={urls.preview} alt={t("revealed.preview", { name: file.name })} className="max-h-[28rem] w-auto max-w-full object-contain"/>
        </div>
      )}
      <div className="flex flex-col gap-4 border-2 border-line-strong p-4 sm:flex-row sm:items-center sm:ps-5">
        <div className="min-w-0 flex-1">
          <p className="truncate text-lg font-medium text-ink" dir="auto" title={file.name}>{file.name}</p>
          <p className="mt-0.5 truncate font-mono text-xs text-ink-2">
            {formatBytes(file.data.length, i18n.language)} · <span dir="ltr">{file.mime}</span>
          </p>
        </div>
        <div className="flex gap-3">
          {urls?.pdf && (
            <a href={urls.pdf} target="_blank" rel="noopener" className={classNames(BLOCK_OUTLINE, "burn-subhead min-h-14 flex-1 px-5 py-2 sm:flex-none")}>
              <ExternalLink className="size-[0.9em] shrink-0" strokeWidth={2.5} aria-hidden="true"/>
              {t("revealed.open")}
            </a>
          )}
          {urls && (
            <a href={urls.download} download={file.name} className={classNames(BLOCK_SOLID, "burn-subhead min-h-14 flex-1 px-6 py-2 sm:flex-none")}>
              <Download className="size-[0.9em] shrink-0" strokeWidth={3} aria-hidden="true"/>
              {t("revealed.download")}
            </a>
          )}
        </div>
      </div>
    </section>
  );
}
