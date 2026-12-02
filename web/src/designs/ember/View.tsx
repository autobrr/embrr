import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import {
  CircleAlert,
  Download,
  Eye,
  ExternalLink,
  File as FileIcon,
  FlameKindling,
  Link2Off,
  LockKeyhole,
  Plus,
  RotateCw,
  WifiOff
} from "lucide-react";

import type { ViewProps, ViewState } from "@designs/types";
import { useFileURLs } from "@hooks/useFileURLs";
import type { Envelope, EnvelopeFile } from "@lib/secret";
import { classNames, formatBytes, formatDateTime, formatRelative } from "@utils/utils";

import { BurnMark } from "./logo";
import { BUTTON_PRIMARY, BUTTON_SECONDARY, CARD } from "./styles";
import { CopyButton, Notice, Spinner, StatePanel } from "./ui";

export function View({ state, onReveal, onRetry }: ViewProps) {
  return (
    <div className="mx-auto max-w-2xl">
      {state.kind === "revealed"
        ? <Revealed envelope={state.envelope}/>
        : (
          <div className={classNames(CARD, "px-5 py-8 sm:px-10 sm:py-12")}>
            <StateView state={state} onReveal={onReveal} onRetry={onRetry}/>
          </div>
        )}
    </div>
  );
}

interface StateViewProps {
  state: Exclude<ViewState, { kind: "revealed" }>;
  onReveal: () => void;
  onRetry: () => void;
}

function StateView({ state, onReveal, onRetry }: StateViewProps) {
  const { t, i18n } = useTranslation("view");
  const lang = i18n.language;

  const newSecret = (
    <Link to="/" className={BUTTON_SECONDARY}>
      <Plus className="size-4" aria-hidden="true"/>
      {t("actions.newSecret")}
    </Link>
  );

  switch (state.kind) {
    case "checking":
      return (
        <div className="flex flex-col items-center gap-3 py-10 text-sm text-ink-3" role="status">
          <Spinner className="size-5"/>
          {t("checking")}
        </div>
      );

    case "waiting":
    case "revealing":
      return (
        <StatePanel
          icon={<LockKeyhole className="size-6" aria-hidden="true"/>}
          title={t("waiting.title")}
          actions={(
            <button type="button" onClick={onReveal} disabled={state.kind === "revealing"} className={classNames(BUTTON_PRIMARY, "w-full px-8 sm:w-auto")}>
              {state.kind === "revealing" ? <Spinner/> : <Eye className="size-4" aria-hidden="true"/>}
              {state.kind === "revealing" ? t("waiting.revealing") : t("waiting.reveal")}
            </button>
          )}
        >
          <p>{t("waiting.body")}</p>
          {state.expiresAt && (
            <p className="text-sm text-ink-3">
              {t("waiting.expires", { relative: formatRelative(state.expiresAt, lang), date: formatDateTime(state.expiresAt, lang) })}
            </p>
          )}
          <p className="text-sm text-ink-3">{t("waiting.notYet")}</p>
        </StatePanel>
      );

    case "gone":
      return (
        <StatePanel icon={<FlameKindling className="size-6" aria-hidden="true"/>} tone="muted" title={t("gone.title")} actions={newSecret}>
          <p>{t("gone.body")}</p>
          <p className="text-sm text-ink-3">{t("gone.next")}</p>
        </StatePanel>
      );

    case "invalid":
      return (
        <StatePanel icon={<Link2Off className="size-6" aria-hidden="true"/>} tone="muted" title={t("invalid.title")} actions={newSecret}>
          <p>{t("invalid.body")}</p>
          <p className="text-sm text-ink-3">{t("invalid.next")}</p>
        </StatePanel>
      );

    case "unreachable":
      return (
        <StatePanel
          icon={<WifiOff className="size-6" aria-hidden="true"/>}
          tone="danger"
          title={t("unreachable.title")}
          actions={(
            <button type="button" onClick={onRetry} className={BUTTON_PRIMARY}>
              <RotateCw className="size-4" aria-hidden="true"/>
              {t("actions.retry")}
            </button>
          )}
        >
          <p>{state.during === "check" ? t("unreachable.check") : t("unreachable.reveal")}</p>
        </StatePanel>
      );

    case "unreadable":
      return (
        <StatePanel icon={<CircleAlert className="size-6" aria-hidden="true"/>} tone="danger" title={t("unreadable.title")} actions={newSecret}>
          <p>{t("unreadable.body")}</p>
          <p className="text-sm text-ink-3">{t("unreadable.next")}</p>
        </StatePanel>
      );
  }
}

interface RevealedProps {
  envelope: Envelope;
}

function Revealed({ envelope }: RevealedProps) {
  const { t } = useTranslation("view");

  return (
    <>
      <div className={classNames(CARD, "p-5 sm:p-8")}>
        <div className="flex items-start gap-4">
          <div className="ember-tile flex size-12 shrink-0 items-center justify-center rounded-2xl bg-surface-2">
            <BurnMark burning className="size-7 overflow-visible"/>
          </div>
          <div className="min-w-0">
            <h1 tabIndex={-1} className="text-2xl font-semibold tracking-tight text-ink focus:outline-none">{t("revealed.title")}</h1>
            <p className="mt-1.5 text-pretty text-[15px] leading-relaxed text-ink-2">{t("revealed.burned")}</p>
          </div>
        </div>

        {envelope.text !== "" && (
          <section className="mt-7" aria-labelledby="secret-text-label">
            <div className="mb-2 flex items-center justify-between gap-3">
              <h2 id="secret-text-label" className="text-sm font-medium text-ink">{t("revealed.text")}</h2>
              <CopyButton text={envelope.text} className="px-3 py-1.5"/>
            </div>
            <pre dir="auto" className="max-h-[28rem] overflow-auto rounded-xl border border-line bg-surface-2 px-4 py-3 font-mono text-sm leading-relaxed whitespace-pre-wrap break-words text-ink">{envelope.text}</pre>
          </section>
        )}

        {envelope.file && <FileCard file={envelope.file}/>}

        <Notice className="mt-6" icon={<CircleAlert className="size-4" aria-hidden="true"/>}>
          {t("revealed.keep")}
        </Notice>
      </div>

      <div className="ember-after mt-6 flex justify-center">
        <Link to="/" className="inline-flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-ink-2 transition hover:bg-surface-2 hover:text-ink cursor-pointer">
          <Plus className="size-4" aria-hidden="true"/>
          {t("actions.newSecret")}
        </Link>
      </div>
    </>
  );
}

interface FileCardProps {
  file: EnvelopeFile;
}

function FileCard({ file }: FileCardProps) {
  const { t, i18n } = useTranslation("view");
  const urls = useFileURLs(file);

  return (
    <section className="mt-7" aria-labelledby="secret-file-label">
      <h2 id="secret-file-label" className="mb-2 text-sm font-medium text-ink">{t("revealed.file")}</h2>
      <div className="overflow-hidden rounded-xl border border-line bg-surface-2">
        {urls?.preview && (
          <div className="flex justify-center border-b border-line bg-[repeating-conic-gradient(var(--surface-2)_0_25%,var(--surface)_0_50%)] bg-[length:16px_16px] p-3">
            <img src={urls.preview} alt={t("revealed.preview", { name: file.name })} className="max-h-96 w-auto max-w-full rounded-md object-contain"/>
          </div>
        )}
        <div className="flex flex-col gap-3 p-3 sm:flex-row sm:items-center">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <div className="ember-tile-sm flex size-10 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-accent">
              <FileIcon className="size-5" aria-hidden="true"/>
            </div>
            <div className="min-w-0">
              <p className="truncate text-sm font-medium text-ink" dir="auto" title={file.name}>{file.name}</p>
              <p className="truncate text-xs text-ink-3">
                {formatBytes(file.data.length, i18n.language)} · <span dir="ltr">{file.mime}</span>
              </p>
            </div>
          </div>
          <div className="flex gap-2">
            {urls?.pdf && (
              <a href={urls.pdf} target="_blank" rel="noopener" className={classNames(BUTTON_SECONDARY, "flex-1 sm:flex-none")}>
                <ExternalLink className="size-4" aria-hidden="true"/>
                {t("revealed.open")}
              </a>
            )}
            {urls && (
              <a href={urls.download} download={file.name} className={classNames(BUTTON_PRIMARY, "flex-1 px-4 py-2.5 sm:flex-none")}>
                <Download className="size-4" aria-hidden="true"/>
                {t("revealed.download")}
              </a>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
