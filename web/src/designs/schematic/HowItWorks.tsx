import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, Check, ChevronDown, Monitor, Server, X } from "lucide-react";

import { currentLanguage } from "@app/i18n";
import { CAVEATS, CRYPTO_ROWS, FAQ, LINK_PARTS, NEVER, PROTOCOL_URL, SAMPLE_ID, SAMPLE_KEY, STEPS, STORED } from "@content/about";
import { OVERHEAD } from "@lib/secret";
import { appConfig, formatBytes, formatDuration, serverUrl } from "@utils/utils";

import { DocsPage, DocsSection, DocsTable } from "./docs";
import { BUTTON_SECONDARY, LABEL, LINK } from "./styles";
import { LinkAnatomy } from "./ui";

const SECTIONS = ["flow", "server", "link", "crypto", "once", "token", "limits", "caveats", "faq"] as const;

// Where each step of the flow happens: in the browser, or across the boundary one way or the other.
const STEP_SIDES = { key: "here", encrypt: "here", upload: "out", link: "here", open: "back" } as const;

export function HowItWorks() {
  const { t, i18n } = useTranslation("about");
  const lang = i18n.language;
  const sampleLink = `${serverUrl()}/s/${SAMPLE_ID}?lng=${currentLanguage()}#${SAMPLE_KEY}`;

  return (
    <DocsPage
      route="/how-it-works"
      eyebrow={t("eyebrow")}
      title={t("title")}
      lead={t("lead")}
      sections={SECTIONS.map((id) => ({ id, title: t(`${id}.title`) }))}
    >
      <DocsSection id="flow" title={t("flow.title")}>
        <ol className="divide-y divide-line rounded-md border border-line bg-surface">
          {STEPS.map((step, i) => (
            <li key={step} className="flex gap-3 px-3 py-3 sm:px-4">
              <span className="flex size-6 shrink-0 items-center justify-center rounded-sm border border-line-strong font-mono text-xs text-ink-2 tabular-nums">{i + 1}</span>
              <div className="min-w-0 flex-1">
                <div className="flex items-start justify-between gap-3">
                  <h3 className="font-medium text-ink">{t(`flow.${step}.title`)}</h3>
                  <Side side={STEP_SIDES[step]}/>
                </div>
                <p className="mt-1">{t(`flow.${step}.body`)}</p>
              </div>
            </li>
          ))}
        </ol>
      </DocsSection>

      <DocsSection id="server" title={t("server.title")}>
        <div className="grid overflow-hidden rounded-md border border-line bg-surface sm:grid-cols-2">
          <div className="schematic-there p-4">
            <h3 className={LABEL}>{t("server.stored")}</h3>
            <ul className="mt-2.5 space-y-1.5">
              {STORED.map((item) => (
                <li key={item} className="flex items-start gap-2">
                  <Check className="mt-[3px] size-3.5 shrink-0 text-ok" aria-hidden="true"/>
                  {t(`server.storedItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
          <div className="border-t border-line p-4 sm:border-s sm:border-t-0">
            <h3 className={LABEL}>{t("server.never")}</h3>
            <ul className="mt-2.5 space-y-1.5">
              {NEVER.map((item) => (
                <li key={item} className="flex items-start gap-2">
                  <X className="mt-[3px] size-3.5 shrink-0 text-ink-3" aria-hidden="true"/>
                  {t(`server.neverItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
        </div>
        <p className="text-xs text-ink-3">{t("server.note")}</p>
      </DocsSection>

      <DocsSection id="link" title={t("link.title")}>
        <p>{t("link.body")}</p>
        <LinkAnatomy link={sampleLink}/>
        <dl className="grid gap-x-8 gap-y-3 pt-1 sm:grid-cols-2">
          {LINK_PARTS.map((part) => (
            <div key={part}>
              <dt className="font-medium text-ink">{t(`link.parts.${part}.name`)}</dt>
              <dd className="mt-0.5">{t(`link.parts.${part}.body`)}</dd>
            </div>
          ))}
        </dl>
      </DocsSection>

      <DocsSection id="crypto" title={t("crypto.title")}>
        <p>{t("crypto.body")}</p>
        <DocsTable code="value" rows={CRYPTO_ROWS.map((row) => ({ key: row.key, name: t(`crypto.rows.${row.key}`), value: row.value }))}/>
        <p className="text-xs text-ink-3">
          {t("crypto.spec")}{" "}
          <a href={PROTOCOL_URL} target="_blank" rel="noopener noreferrer" className={LINK} dir="ltr">docs/protocol.md</a>
        </p>
      </DocsSection>

      <DocsSection id="once" title={t("once.title")}>
        <p>{t("once.read")}</p>
        <p>{t("once.load")}</p>
        <p>{t("once.expiry", { min: formatDuration(appConfig.ttl.min, lang), max: formatDuration(appConfig.ttl.max, lang) })}</p>
      </DocsSection>

      <DocsSection id="token" title={t("token.title")}>
        <p>{t("token.body")}</p>
        <p>{t("token.wrong")}</p>
      </DocsSection>

      <DocsSection id="limits" title={t("limits.title")}>
        <dl className="grid divide-y divide-line rounded-md border border-line bg-surface sm:grid-cols-3 sm:divide-x sm:divide-y-0 rtl:sm:divide-x-reverse">
          <Limit label={t("limits.size")} value={formatBytes(appConfig.maxSecretSize - OVERHEAD, lang)}/>
          <Limit label={t("limits.default")} value={formatDuration(appConfig.ttl.default, lang)}/>
          <Limit label={t("limits.range")} value={`${formatDuration(appConfig.ttl.min, lang)} – ${formatDuration(appConfig.ttl.max, lang)}`}/>
        </dl>
        <p className="text-xs text-ink-3">{t("limits.note")}</p>
      </DocsSection>

      <DocsSection id="caveats" title={t("caveats.title")}>
        <ul className="divide-y divide-line rounded-md border border-line bg-surface">
          {CAVEATS.map((item) => (
            <li key={item} className="px-3 py-3 sm:px-4">
              <h3 className="font-medium text-ink">{t(`caveats.${item}.title`)}</h3>
              <p className="mt-1">{t(`caveats.${item}.body`)}</p>
            </li>
          ))}
        </ul>
      </DocsSection>

      <DocsSection id="faq" title={t("faq.title")}>
        <div className="divide-y divide-line rounded-md border border-line bg-surface">
          {FAQ.map((item) => (
            <details key={item} className="group">
              <summary className="flex min-h-11 list-none items-center justify-between gap-4 px-3 py-2.5 font-medium text-ink transition-colors hover:bg-surface-2 sm:px-4 cursor-pointer [&::-webkit-details-marker]:hidden">
                {t(`faq.${item}.q`)}
                <ChevronDown className="size-4 shrink-0 text-ink-3 transition-transform group-open:rotate-180" aria-hidden="true"/>
              </summary>
              <p className="px-3 pb-3 sm:px-4">{t(`faq.${item}.a`)}</p>
            </details>
          ))}
        </div>
      </DocsSection>

      <p className="mt-8 border-t border-line pt-6">
        <Link to="/" className={BUTTON_SECONDARY}>
          {t("cta")}
          <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
        </Link>
      </p>
    </DocsPage>
  );
}

interface SideProps {
  side: "here" | "out" | "back";
}

// Side marks a step with the icons of the two panes, in the order the bytes travel.
const Side = ({ side }: SideProps) => {
  const { t } = useTranslation("schematic");
  const browser = <Monitor className="size-3.5" aria-hidden="true"/>;
  const server = <Server className="size-3.5" aria-hidden="true"/>;
  const arrow = <ArrowRight className="size-3 rtl:-scale-x-100" aria-hidden="true"/>;

  return (
    <span className="mt-[3px] flex shrink-0 items-center gap-1 text-ink-3">
      {side === "here" && browser}
      {side === "out" && <>{browser}{arrow}{server}</>}
      {side === "back" && <>{server}{arrow}{browser}</>}
      <span className="sr-only">
        {side === "here" ? t("pane.browser") : side === "out" ? `${t("pane.browser")} → ${t("pane.server")}` : `${t("pane.server")} → ${t("pane.browser")}`}
      </span>
    </span>
  );
};

interface LimitProps {
  label: string;
  value: string;
}

const Limit = ({ label, value }: LimitProps) => (
  <div className="px-4 py-3">
    <dt className={LABEL}>{label}</dt>
    <dd className="mt-1 text-base leading-snug font-semibold text-ink tabular-nums">{value}</dd>
  </div>
);
