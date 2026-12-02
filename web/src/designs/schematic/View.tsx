import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { CircleAlert, Download, ExternalLink, Eye, File as FileIcon, KeyRound, Plus, RotateCw, TriangleAlert } from "lucide-react";

import type { ViewProps, ViewState } from "@designs/types";
import { useFileURLs } from "@hooks/useFileURLs";
import type { Envelope, EnvelopeFile } from "@lib/secret";
import { classNames, formatBytes, formatDateTime, formatRelative } from "@utils/utils";

import { BUTTON_GHOST, BUTTON_PRIMARY, BUTTON_SECONDARY, FIELD_LABEL, LABEL } from "./styles";
import { CopyButton, EmptySlot, Frame, Notice, Row, Spinner, Stored, type BoundaryState } from "./ui";

const boundaryOf = (state: ViewState): BoundaryState => {
  if (state.kind === "revealing") {
    return "receiving";
  }

  return state.kind === "unreachable" ? "broken" : "idle";
};

// toneOf is how much the server's pane has to show: nothing once a secret is read or gone, and
// nothing known when the server was never asked or did not answer.
const toneOf = (state: ViewState) => {
  switch (state.kind) {
    case "revealed":
    case "unreadable":
    case "gone":
      return "empty";
    case "invalid":
    case "unreachable":
      return "dim";
    default:
      return "live";
  }
};

export function View({ id, state, onReveal, onRetry }: ViewProps) {
  return (
    <Frame
      boundary={boundaryOf(state)}
      tone={toneOf(state)}
      browser={state.kind === "revealed" ? <Revealed envelope={state.envelope}/> : <BrowserSide state={state} onReveal={onReveal} onRetry={onRetry}/>}
      server={<ServerSide id={id} state={state}/>}
    />
  );
}

interface BrowserSideProps {
  state: Exclude<ViewState, { kind: "revealed" }>;
  onReveal: () => void;
  onRetry: () => void;
}

function BrowserSide({ state, onReveal, onRetry }: BrowserSideProps) {
  const { t } = useTranslation("view");
  const schematic = useTranslation("schematic").t;

  const newSecret = (
    <Link to="/" className={classNames(BUTTON_SECONDARY, "w-full sm:w-auto")}>
      <Plus className="size-4" aria-hidden="true"/>
      {t("actions.newSecret")}
    </Link>
  );

  switch (state.kind) {
    case "checking":
      return (
        <p className="flex min-h-24 items-center gap-2.5 text-ink-2" role="status">
          <Spinner/>
          {t("checking")}
        </p>
      );

    case "waiting":
    case "revealing":
      return (
        <Screen
          title={t("waiting.title")}
          actions={(
            <button type="button" onClick={onReveal} disabled={state.kind === "revealing"} aria-busy={state.kind === "revealing"} className={classNames(BUTTON_PRIMARY, "w-full sm:w-auto sm:min-w-36")}>
              {state.kind === "revealing" ? <Spinner/> : <Eye className="size-4" aria-hidden="true"/>}
              {state.kind === "revealing" ? t("waiting.revealing") : t("waiting.reveal")}
            </button>
          )}
        >
          <p>{t("waiting.body")}</p>
          <p className="flex items-start gap-2 text-ink">
            <KeyRound className="mt-[3px] size-3.5 shrink-0 text-accent" aria-hidden="true"/>
            {schematic("browser.hasKey")}
          </p>
          <p className="text-xs text-ink-3">{t("waiting.notYet")}</p>
        </Screen>
      );

    case "gone":
      return (
        <Screen title={t("gone.title")} actions={newSecret}>
          <p>{t("gone.body")}</p>
          <p className="text-xs text-ink-3">{t("gone.next")}</p>
        </Screen>
      );

    case "invalid":
      return (
        <Screen title={t("invalid.title")} actions={newSecret}>
          <p>{t("invalid.body")}</p>
          <p className="text-xs text-ink-3">{t("invalid.next")}</p>
        </Screen>
      );

    case "unreachable":
      return (
        <Screen
          danger
          title={t("unreachable.title")}
          actions={(
            <button type="button" onClick={onRetry} className={classNames(BUTTON_PRIMARY, "w-full sm:w-auto sm:min-w-36")}>
              <RotateCw className="size-4" aria-hidden="true"/>
              {t("actions.retry")}
            </button>
          )}
        >
          <p>{state.during === "check" ? t("unreachable.check") : t("unreachable.reveal")}</p>
        </Screen>
      );

    case "unreadable":
      return (
        <Screen danger title={t("unreadable.title")} actions={newSecret}>
          <p>{t("unreadable.body")}</p>
          <p className="text-xs text-ink-3">{t("unreadable.next")}</p>
        </Screen>
      );
  }
}

interface ScreenProps {
  title: string;
  danger?: boolean;
  children: ReactNode;
  actions: ReactNode;
}

// Screen is one state of the view page on this browser's side: what happened, then what to do.
const Screen = ({ title, danger, children, actions }: ScreenProps) => (
  <div>
    <h1 tabIndex={-1} className="flex items-start gap-2 text-xl leading-snug font-semibold text-balance text-ink focus:outline-none">
      {danger && <CircleAlert className="mt-1 size-5 shrink-0 text-danger" aria-hidden="true"/>}
      {title}
    </h1>
    <div className="mt-2 max-w-prose space-y-3 text-pretty text-ink-2">{children}</div>
    <div className="mt-5 flex border-t border-line pt-4">{actions}</div>
  </div>
);

interface ServerSideProps {
  id: string;
  state: ViewState;
}

// ServerSide is what this browser knows of the server's side. It never guesses: a size or an
// expiry shows only when the server has said it.
function ServerSide({ id, state }: ServerSideProps) {
  const { t, i18n } = useTranslation("schematic");
  const about = useTranslation("about").t;
  const lang = i18n.language;

  const idRow = <Row label={about("link.parts.id.name")} mono muted={state.kind === "unreachable"}><span dir="ltr">{id}</span></Row>;

  switch (state.kind) {
    case "invalid":
      return <EmptySlot>{t("server.notContacted")}</EmptySlot>;

    case "checking":
    case "unreachable":
      return <dl>{idRow}</dl>;

    case "waiting":
    case "revealing":
      return (
        <div>
          <h2 className={LABEL}>{t("server.storedNow")}</h2>
          <dl className="mt-1">
            {idRow}
            <Row label={about("server.storedItems.blob")}><Stored/></Row>
            <Row label={about("server.storedItems.tokenHash")}><Stored/></Row>
            {state.expiresAt && (
              <Row label={about("server.storedItems.expiry")} note={formatDateTime(state.expiresAt, lang)}>{formatRelative(state.expiresAt, lang)}</Row>
            )}
          </dl>
        </div>
      );

    case "gone":
      return (
        <div>
          <dl className="mb-3">{idRow}</dl>
          <EmptySlot>{t("server.nothing")}</EmptySlot>
        </div>
      );

    case "revealed":
    case "unreadable":
      return (
        <div>
          <h2 className={LABEL}>{t("server.deleted")}</h2>
          <dl className="mt-1">
            {idRow}
            <Row label={about("server.storedItems.blob")} struck/>
            <Row label={about("server.storedItems.tokenHash")} struck/>
            <Row label={about("server.storedItems.expiry")} struck/>
          </dl>
          <p className="mt-3 text-xs text-ink-3">{t("server.nothingLeft")}</p>
        </div>
      );
  }
}

interface RevealedProps {
  envelope: Envelope;
}

function Revealed({ envelope }: RevealedProps) {
  const { t } = useTranslation("view");

  return (
    <div className="space-y-5">
      <div>
        <h1 tabIndex={-1} className="text-xl leading-snug font-semibold text-balance text-ink focus:outline-none">{t("revealed.title")}</h1>
        <p className="mt-1 max-w-prose text-pretty text-ink-2">{t("revealed.burned")}</p>
      </div>

      {envelope.text !== "" && (
        <section aria-labelledby="secret-text-label">
          <div className="mb-2 flex items-center justify-between gap-3">
            <h2 id="secret-text-label" className={FIELD_LABEL}>{t("revealed.text")}</h2>
            <CopyButton text={envelope.text} className="-my-1"/>
          </div>
          <pre dir="auto" className="max-h-[26rem] overflow-auto rounded-md border border-line-strong bg-schematic-well px-3 py-2.5 font-mono text-[0.8125rem] leading-normal break-words whitespace-pre-wrap text-ink">{envelope.text}</pre>
        </section>
      )}

      {envelope.file && <FileCard file={envelope.file}/>}

      <Notice tone="warning" icon={<TriangleAlert className="size-4" aria-hidden="true"/>}>
        {t("revealed.keep")}
      </Notice>

      <div className="flex border-t border-line pt-4">
        <Link to="/" className={classNames(BUTTON_GHOST, "-ms-3")}>
          <Plus className="size-4" aria-hidden="true"/>
          {t("actions.newSecret")}
        </Link>
      </div>
    </div>
  );
}

interface FileCardProps {
  file: EnvelopeFile;
}

function FileCard({ file }: FileCardProps) {
  const { t, i18n } = useTranslation("view");
  const urls = useFileURLs(file);

  return (
    <section aria-labelledby="secret-file-label">
      <h2 id="secret-file-label" className={classNames(FIELD_LABEL, "mb-2")}>{t("revealed.file")}</h2>
      <div className="overflow-hidden rounded-md border border-line-strong">
        {urls?.preview && (
          <div className="flex justify-center border-b border-line-strong bg-schematic-well p-3">
            <img src={urls.preview} alt={t("revealed.preview", { name: file.name })} className="max-h-80 w-auto max-w-full rounded-sm object-contain"/>
          </div>
        )}
        <div className="flex flex-col gap-3 p-3 sm:flex-row sm:items-center">
          <div className="flex min-w-0 flex-1 items-center gap-2.5">
            <FileIcon className="size-4 shrink-0 text-ink-3" aria-hidden="true"/>
            <div className="min-w-0">
              <p className="truncate text-[0.8125rem] font-medium text-ink" dir="auto" title={file.name}>{file.name}</p>
              <p className="truncate font-mono text-xs text-ink-3">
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
              <a href={urls.download} download={file.name} className={classNames(BUTTON_PRIMARY, "flex-1 sm:flex-none")}>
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
