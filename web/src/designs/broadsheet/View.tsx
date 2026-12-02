import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, Download, ExternalLink, Paperclip, RotateCw } from "lucide-react";

import type { ViewProps } from "@designs/types";
import { useFileURLs } from "@hooks/useFileURLs";
import type { Envelope, EnvelopeFile } from "@lib/secret";
import { classNames, formatBytes, formatDateTime, formatRelative } from "@utils/utils";

import { BANNER, BLOCK, LINK, OUTLINE } from "./styles";
import { Brief, Columns, CopyButton, Note, ProgressRule, Screen } from "./ui";

export function View({ state, onReveal, onRetry }: ViewProps) {
  const { t, i18n } = useTranslation(["view", "broadsheet"]);
  const lang = i18n.language;

  switch (state.kind) {
    case "checking":
      return (
        <div role="status" className="max-w-[44rem] pt-6">
          <h1 tabIndex={-1} className="broadsheet-deck text-ink-2 focus:outline-none">{t("checking")}</h1>
          <ProgressRule className="mt-6"/>
        </div>
      );

    case "waiting":
    case "revealing": {
      const revealing = state.kind === "revealing";

      return (
        <Screen kicker={t("broadsheet:status.waiting")} title={t("waiting.title")} deck={<p>{t("waiting.body")}</p>}>
          <Columns
            aside={(
              <>
                {state.expiresAt && (
                  <Brief first>
                    <p className="broadsheet-small text-ink-2">
                      {t("waiting.expires", { relative: formatRelative(state.expiresAt, lang), date: formatDateTime(state.expiresAt, lang) })}
                    </p>
                  </Brief>
                )}
                <Brief first={!state.expiresAt}>
                  <p className="broadsheet-small text-ink-2">{t("waiting.notYet")}</p>
                </Brief>
              </>
            )}
          >
            <button type="button" onClick={onReveal} disabled={revealing} className={BANNER}>
              {revealing ? t("waiting.revealing") : t("waiting.reveal")}
              <ArrowRight className="size-6 shrink-0 rtl:-scale-x-100" aria-hidden="true"/>
            </button>
            <ProgressRule className={classNames("mt-2", !revealing && "invisible")}/>
          </Columns>
        </Screen>
      );
    }

    case "revealed":
      return <Revealed envelope={state.envelope}/>;

    case "gone":
      return (
        <Screen kicker={t("broadsheet:status.gone")} tone="muted" faded title={t("gone.title")} deck={<p>{t("gone.body")}</p>}>
          <p className="max-w-[36rem] text-ink-2">{t("gone.next")}</p>
          <NewSecret/>
        </Screen>
      );

    case "invalid":
      return (
        <Screen kicker={t("broadsheet:status.error")} tone="muted" faded title={t("invalid.title")} deck={<p>{t("invalid.body")}</p>}>
          <p className="max-w-[36rem] text-ink-2">{t("invalid.next")}</p>
          <NewSecret/>
        </Screen>
      );

    case "unreachable":
      return (
        <Screen
          kicker={t("broadsheet:status.error")}
          tone="danger"
          title={t("unreachable.title")}
          deck={<p>{state.during === "check" ? t("unreachable.check") : t("unreachable.reveal")}</p>}
        >
          <button type="button" onClick={onRetry} className={classNames(BLOCK, "w-full sm:w-auto sm:min-w-56")}>
            <RotateCw className="size-4" aria-hidden="true"/>
            {t("actions.retry")}
          </button>
        </Screen>
      );

    case "unreadable":
      return (
        <Screen kicker={t("broadsheet:status.error")} tone="danger" title={t("unreadable.title")} deck={<p>{t("unreadable.body")}</p>}>
          <p className="max-w-[36rem] text-ink-2">{t("unreadable.next")}</p>
          <NewSecret/>
        </Screen>
      );
  }
}

// NewSecret leads on from a screen with nothing left on it. It is outlined, so a screen without
// colour stays without.
const NewSecret = () => {
  const { t } = useTranslation("view");

  return (
    <p className="mt-8">
      <Link to="/" className={classNames(OUTLINE, "w-full sm:w-auto sm:min-w-56")}>
        {t("actions.newSecret")}
        <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
      </Link>
    </p>
  );
};

interface RevealedProps {
  envelope: Envelope;
}

function Revealed({ envelope }: RevealedProps) {
  const { t } = useTranslation(["view", "broadsheet"]);

  return (
    <Screen kicker={t("broadsheet:status.revealed")} title={t("revealed.title")} deck={<p>{t("revealed.burned")}</p>}>
      <Columns
        aside={(
          <>
            <Brief first>
              <Note className="mt-1">{t("revealed.keep")}</Note>
            </Brief>
            <div className="border-t border-line pt-1">
              <Link to="/" className={classNames(LINK, "inline-flex min-h-11 items-center gap-2 italic")}>
                {t("actions.newSecret")}
                <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
              </Link>
            </div>
          </>
        )}
      >
        {envelope.text !== "" && (
          <section aria-labelledby="secret-text-label" className="border-t-[3px] border-ink">
            <div className="flex min-h-11 items-center justify-between gap-4">
              <h2 id="secret-text-label" className="broadsheet-kicker text-ink">{t("revealed.text")}</h2>
              <CopyButton text={envelope.text}/>
            </div>
            <pre dir="auto" className="max-h-[32rem] overflow-auto border-y border-line py-4 font-mono text-[0.9375rem] leading-[1.6] break-words whitespace-pre-wrap text-ink">{envelope.text}</pre>
          </section>
        )}

        {envelope.file && <Attachment file={envelope.file} first={envelope.text === ""}/>}
      </Columns>
    </Screen>
  );
}

interface AttachmentProps {
  file: EnvelopeFile;
  first: boolean;
}

// Attachment is the file of a secret. A picture is run as a figure over its caption, anything else
// is a line.
function Attachment({ file, first }: AttachmentProps) {
  const { t, i18n } = useTranslation("view");
  const urls = useFileURLs(file);

  return (
    <section aria-labelledby="secret-file-label" className={classNames("border-ink", first ? "border-t-[3px]" : "mt-10 border-t-[3px]")}>
      <div className="flex min-h-11 items-center">
        <h2 id="secret-file-label" className="broadsheet-kicker text-ink">{t("revealed.file")}</h2>
      </div>
      <figure>
        {urls?.preview && (
          <img src={urls.preview} alt={t("revealed.preview", { name: file.name })} className="mb-4 max-h-[32rem] w-auto max-w-full object-contain"/>
        )}
        <figcaption className="flex flex-col gap-4 border-y border-line py-4 sm:flex-row sm:items-center">
          <div className="flex min-w-0 flex-1 items-baseline gap-3">
            {!urls?.preview && <Paperclip className="size-4 shrink-0 translate-y-0.5 text-ink-3" aria-hidden="true"/>}
            <div className="min-w-0">
              <p className="truncate font-semibold text-ink" dir="auto" title={file.name}>{file.name}</p>
              <p className="truncate broadsheet-small text-ink-3">
                {formatBytes(file.data.length, i18n.language)} · <span dir="ltr">{file.mime}</span>
              </p>
            </div>
          </div>
          <div className="flex shrink-0 gap-3">
            {urls?.pdf && (
              <a href={urls.pdf} target="_blank" rel="noopener" className={classNames(OUTLINE, "flex-1 sm:flex-none")}>
                <ExternalLink className="size-4" aria-hidden="true"/>
                {t("revealed.open")}
              </a>
            )}
            {urls && (
              <a href={urls.download} download={file.name} className={classNames(BLOCK, "flex-1 sm:flex-none")}>
                <Download className="size-4" aria-hidden="true"/>
                {t("revealed.download")}
              </a>
            )}
          </div>
        </figcaption>
      </figure>
    </section>
  );
}
