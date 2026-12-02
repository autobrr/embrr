import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import type { ViewProps, ViewState } from "@designs/types";
import { useFileURLs } from "@hooks/useFileURLs";
import type { Envelope, EnvelopeFile } from "@lib/secret";
import { formatBytes, formatDateTime, formatRelative, serverUrl } from "@utils/utils";

import { viewCommand } from "./command";
import { CopyKey, Cursor, Echo, Line } from "./ui";

// The id comes from the address, so a mangled one is cut to a length that fits a line.
const MAX_ID = 24;

export function View({ id, state, onReveal, onRetry }: ViewProps) {
  // Nothing is left to light once a secret is gone, so that screen has no amber on it.
  const quiet = state.kind === "gone";

  return (
    <div className="space-y-5.5">
      <Echo command={viewCommand(serverUrl(), id.slice(0, MAX_ID))} quiet={quiet}/>
      {state.kind === "revealed"
        ? <Revealed envelope={state.envelope}/>
        : <StateView state={state} onReveal={onReveal} onRetry={onRetry}/>}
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
    <Link to="/" className="tty-btn">
      <span>{t("actions.newSecret")}</span>
    </Link>
  );

  switch (state.kind) {
    case "checking":
      return (
        <Line glyph=">" className="text-ink">
          <p role="status">
            {t("checking")}
            <Cursor/>
          </p>
        </Line>
      );

    case "waiting":
    case "revealing":
      return (
        <>
          <Message title={t("waiting.title")}>
            <p>{t("waiting.body")}</p>
            {state.expiresAt && (
              <p>{t("waiting.expires", { relative: formatRelative(state.expiresAt, lang), date: formatDateTime(state.expiresAt, lang) })}</p>
            )}
            <p>{t("waiting.notYet")}</p>
          </Message>
          {/* While it decrypts, the button is a line of output: there is nothing to press. */}
          {state.kind === "revealing"
            ? (
              <button type="button" disabled className="flex gap-x-[1ch] py-2.75 text-ink cursor-progress">
                <span aria-hidden="true" className="text-ink-3">&gt;</span>
                <span>
                  {t("waiting.revealing")}
                  <Cursor/>
                </span>
              </button>
            )
            : (
              <button type="button" onClick={onReveal} className="tty-btn tty-btn-primary">
                <span>{t("waiting.reveal")}</span>
              </button>
            )}
        </>
      );

    case "gone":
      return (
        <>
          <Failure title={t("gone.title")}>
            <p>{t("gone.body")}</p>
            <p>{t("gone.next")}</p>
          </Failure>
          {newSecret}
        </>
      );

    case "invalid":
      return (
        <>
          <Failure title={t("invalid.title")}>
            <p>{t("invalid.body")}</p>
            <p>{t("invalid.next")}</p>
          </Failure>
          {newSecret}
        </>
      );

    case "unreachable":
      return (
        <>
          <Failure title={t("unreachable.title")}>
            <p>{state.during === "check" ? t("unreachable.check") : t("unreachable.reveal")}</p>
          </Failure>
          <button type="button" onClick={onRetry} className="tty-btn tty-btn-primary">
            <span>{t("actions.retry")}</span>
          </button>
        </>
      );

    case "unreadable":
      return (
        <>
          <Failure title={t("unreadable.title")}>
            <p>{t("unreadable.body")}</p>
            <p>{t("unreadable.next")}</p>
          </Failure>
          {newSecret}
        </>
      );
  }
}

interface MessageProps {
  title: string;
  children: ReactNode;
}

// Message is what the program says about itself: the heading and its explanation, as comments.
const Message = ({ title, children }: MessageProps) => (
  <header>
    <Line glyph="#">
      <h1 tabIndex={-1} className="font-semibold text-ink focus:outline-none">{title}</h1>
    </Line>
    <Line glyph="#" className="text-ink-2">
      <div className="space-y-0">{children}</div>
    </Line>
  </header>
);

// Failure is the same for a command that did not work.
const Failure = ({ title, children }: MessageProps) => (
  <header>
    <Line glyph="×">
      <h1 tabIndex={-1} className="font-semibold text-danger focus:outline-none">{title}</h1>
    </Line>
    <Line glyph="#" className="text-ink-2">
      <div className="space-y-0">{children}</div>
    </Line>
  </header>
);

interface RevealedProps {
  envelope: Envelope;
}

function Revealed({ envelope }: RevealedProps) {
  const { t } = useTranslation("view");

  return (
    <>
      <Message title={t("revealed.title")}>
        <p>{t("revealed.burned")}</p>
      </Message>

      {envelope.text !== "" && (
        <section aria-labelledby="tty-secret-text">
          <div className="flex items-baseline justify-between gap-x-[2ch]">
            <h2 id="tty-secret-text" className="text-ink-3 lowercase">{t("revealed.text")}</h2>
            <CopyKey text={envelope.text}/>
          </div>
          <pre dir="auto" className="tty-box max-h-[462px] overflow-auto break-words whitespace-pre-wrap">{envelope.text}</pre>
        </section>
      )}

      {envelope.file && <FileOutput file={envelope.file}/>}

      <Line glyph="!" className="text-ink">
        <p>{t("revealed.keep")}</p>
      </Line>

      <Link to="/" className="tty-btn">
        <span>{t("actions.newSecret")}</span>
      </Link>
    </>
  );
}

interface FileOutputProps {
  file: EnvelopeFile;
}

// FileOutput lists the file the way ls would: size, type, name.
function FileOutput({ file }: FileOutputProps) {
  const { t, i18n } = useTranslation("view");
  const urls = useFileURLs(file);

  return (
    <section aria-labelledby="tty-secret-file">
      <h2 id="tty-secret-file" className="text-ink-3 lowercase">{t("revealed.file")}</h2>
      <div className="flex flex-wrap items-baseline gap-x-[2ch] border-y border-line py-[10px]">
        <p className="shrink-0 text-ink-2 tabular-nums">{formatBytes(file.data.length, i18n.language)}</p>
        <p className="max-w-full truncate text-ink-3" dir="ltr">{file.mime}</p>
        <p className="max-w-full min-w-0 break-all text-ink" dir="auto">{file.name}</p>
      </div>
      {urls?.preview && (
        <img src={urls.preview} alt={t("revealed.preview", { name: file.name })} className="mt-2.75 max-h-[352px] w-auto max-w-full border border-line-strong"/>
      )}
      <div className="flex flex-wrap gap-x-[2ch]">
        {urls && (
          <a href={urls.download} download={file.name} className="tty-btn tty-btn-primary">
            <span>{t("revealed.download")}</span>
          </a>
        )}
        {urls?.pdf && (
          <a href={urls.pdf} target="_blank" rel="noopener" className="tty-btn">
            <span>{t("revealed.open")}</span>
          </a>
        )}
      </div>
    </section>
  );
}
