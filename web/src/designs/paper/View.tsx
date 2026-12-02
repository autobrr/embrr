import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import type { ViewProps, ViewState } from "@designs/types";
import { useFileURLs } from "@hooks/useFileURLs";
import type { Envelope, EnvelopeFile } from "@lib/secret";
import { classNames, formatBytes, formatDateTime, formatRelative } from "@utils/utils";

import { BESIDE, BUTTON_INK, CODE, H1, LABEL, LEAD, NOTE, SHEET, SHEET_FOLDED, TEXT_BUTTON } from "./styles";
import { CopyButton, Crease, Slip } from "./ui";

export function View({ state, onReveal, onRetry }: ViewProps) {
  if (state.kind === "revealed") {
    return <Revealed envelope={state.envelope}/>;
  }

  return <StateView state={state} onReveal={onReveal} onRetry={onRetry}/>;
}

interface StateViewProps {
  state: Exclude<ViewState, { kind: "revealed" }>;
  onReveal: () => void;
  onRetry: () => void;
}

// Each state is told by the sheet itself: folded while the secret waits, torn where the link was
// cut off, and not there at all once the secret is gone.
function StateView({ state, onReveal, onRetry }: StateViewProps) {
  const { t, i18n } = useTranslation("view");
  const lang = i18n.language;

  const newSecret = <Link to="/" className={TEXT_BUTTON}>{t("actions.newSecret")}</Link>;

  switch (state.kind) {
    case "checking":
      return (
        <div className={SHEET_FOLDED}>
          <div className="h-12"/>
          <Crease/>
          <p role="status" className="py-3.5 text-ink-2 italic">{t("checking")}</p>
          <Crease/>
          <div className="h-12"/>
        </div>
      );

    case "waiting":
    case "revealing":
      return (
        <div className={SHEET_FOLDED}>
          <h1 tabIndex={-1} className={H1}>{t("waiting.title")}</h1>
          <p className={LEAD}>{t("waiting.body")}</p>

          <Crease/>

          <button type="button" onClick={onReveal} disabled={state.kind === "revealing"} className={BUTTON_INK}>
            {state.kind === "revealing" ? t("waiting.revealing") : t("waiting.reveal")}
          </button>
          {state.expiresAt && (
            <p className="mt-3.5 text-base text-ink-2">
              {t("waiting.expires", { relative: formatRelative(state.expiresAt, lang), date: formatDateTime(state.expiresAt, lang) })}
            </p>
          )}

          <Crease/>

          <p className="text-base text-ink-3">{t("waiting.notYet")}</p>
        </div>
      );

    case "gone":
      return (
        <div className={classNames("paper-absent px-5 py-8 sm:px-12 sm:py-10")}>
          <h1 tabIndex={-1} className={classNames(H1, "text-ink-2")}>{t("gone.title")}</h1>
          <Lines first={t("gone.body")} second={t("gone.next")} muted/>
          <p className="mt-3.5 text-base">{newSecret}</p>
        </div>
      );

    case "invalid":
      return (
        <div className="paper-torn-shadow">
          <div className="paper-torn px-5 pt-8 pb-14 sm:px-12 sm:pt-10 sm:pb-16">
            <h1 tabIndex={-1} className={H1}>{t("invalid.title")}</h1>
            <Lines first={t("invalid.body")} second={t("invalid.next")}/>
            <p className="mt-3.5 text-base">{newSecret}</p>
          </div>
        </div>
      );

    case "unreachable":
      return (
        <div className={SHEET}>
          <h1 tabIndex={-1} className={classNames(H1, "text-danger")}>{t("unreachable.title")}</h1>
          <p className="mt-3.5 text-pretty text-ink-2">{state.during === "check" ? t("unreachable.check") : t("unreachable.reveal")}</p>
          <button type="button" onClick={onRetry} className={classNames(BUTTON_INK, "mt-7")}>{t("actions.retry")}</button>
        </div>
      );

    case "unreadable":
      return (
        <div className={SHEET}>
          <h1 tabIndex={-1} className={classNames(H1, "text-danger")}>{t("unreadable.title")}</h1>
          <Lines first={t("unreadable.body")} second={t("unreadable.next")}/>
          <p className="mt-3.5 text-base">{newSecret}</p>
        </div>
      );
  }
}

interface LinesProps {
  first: string;
  second: string;
  muted?: boolean;
}

// Lines are the two paragraphs under a heading: what happened, then what to do about it.
const Lines = ({ first, second, muted }: LinesProps) => (
  <div className="mt-3.5 space-y-3.5 text-pretty">
    <p className={muted ? "text-ink-2" : "text-ink"}>{first}</p>
    <p className="text-base text-ink-3">{second}</p>
  </div>
);

interface RevealedProps {
  envelope: Envelope;
}

function Revealed({ envelope }: RevealedProps) {
  const { t } = useTranslation("view");

  return (
    <>
      <div className={classNames(SHEET, "paper-unfold-in")}>
        <h1 tabIndex={-1} className={H1}>{t("revealed.title")}</h1>
        <p className={LEAD}>{t("revealed.burned")}</p>

        {envelope.text !== "" && (
          <Part id="secret-text-label" label={t("revealed.text")} action={<CopyButton text={envelope.text} className="text-base"/>}>
            <pre dir="auto" className={classNames(NOTE, "max-h-[31.5rem] w-full overflow-auto break-words whitespace-pre-wrap")}>{envelope.text}</pre>
          </Part>
        )}

        {envelope.file && <FilePart file={envelope.file}/>}

        <p className="mt-7 border-t border-line pt-3.5 text-base text-ink-2 italic">{t("revealed.keep")}</p>
      </div>

      <p className={classNames(BESIDE, "mt-3.5 text-base")}>
        <Link to="/" className={TEXT_BUTTON}>{t("actions.newSecret")}</Link>
      </p>
    </>
  );
}

interface PartProps {
  id: string;
  label: string;
  action?: ReactNode;
  children: ReactNode;
}

// Part is one thing the secret holds, under its name.
const Part = ({ id, label, action, children }: PartProps) => (
  <section className="mt-7" aria-labelledby={id}>
    <div className="flex min-h-10 items-center justify-between gap-x-4">
      <h2 id={id} className={LABEL}>{label}</h2>
      {action}
    </div>
    {children}
  </section>
);

interface FilePartProps {
  file: EnvelopeFile;
}

function FilePart({ file }: FilePartProps) {
  const { t, i18n } = useTranslation("view");
  const urls = useFileURLs(file);

  const details = (
    <p className="text-base text-ink-3">
      {formatBytes(file.data.length, i18n.language)} · <span dir="ltr">{file.mime}</span>
    </p>
  );

  const actions = (
    <>
      {urls?.pdf && <a href={urls.pdf} target="_blank" rel="noopener" className={TEXT_BUTTON}>{t("revealed.open")}</a>}
      {urls && <a href={urls.download} download={file.name} className={TEXT_BUTTON}>{t("revealed.download")}</a>}
    </>
  );

  // A picture is laid on the sheet as a print with its caption. Any other file is clipped to it.
  if (urls?.preview) {
    return (
      <Part id="secret-file-label" label={t("revealed.file")}>
        <figure>
          <div className="flex justify-center px-1 pt-1.5 pb-3.5">
            <img src={urls.preview} alt={t("revealed.preview", { name: file.name })} className="paper-print max-h-96 w-auto max-w-full object-contain"/>
          </div>
          <figcaption className="flex flex-wrap items-center justify-between gap-x-6">
            <div className="min-w-0">
              <p className={classNames(CODE, "break-all text-ink")} dir="auto">{file.name}</p>
              {details}
            </div>
            <div className="flex gap-x-6 text-base">{actions}</div>
          </figcaption>
        </figure>
      </Part>
    );
  }

  return (
    <Part id="secret-file-label" label={t("revealed.file")}>
      <Slip className="mt-2 flex-wrap py-2.5 pe-4">
        <div className="min-w-0 flex-1">
          <p className={classNames(CODE, "break-all text-ink")} dir="auto">{file.name}</p>
          {details}
        </div>
        <div className="flex gap-x-6 text-base">{actions}</div>
      </Slip>
    </Part>
  );
}
