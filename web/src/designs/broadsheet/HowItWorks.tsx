import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, Check, Minus, Plus, X } from "lucide-react";

import { currentLanguage } from "@app/i18n";
import { CAVEATS, CRYPTO_ROWS, FAQ, LINK_PARTS, NEVER, PROTOCOL_URL, SAMPLE_ID, SAMPLE_KEY, STEPS, STORED } from "@content/about";
import { OVERHEAD } from "@lib/secret";
import { appConfig, classNames, formatBytes, formatDuration, serverUrl } from "@utils/utils";

import { Article, Section, Small } from "./article";
import { BLOCK, LINK } from "./styles";
import { Kicker } from "./ui";

// How each part of the sample link is underlined, and its name with it, so the two can be matched
// by eye. Only the key takes the colour.
const PART_MARKS = {
  server: "underline decoration-ink-3 decoration-1 underline-offset-[6px]",
  id: "underline decoration-ink decoration-[3px] underline-offset-[6px]",
  lang: "underline decoration-ink-3 decoration-dotted decoration-2 underline-offset-[6px]",
  key: "text-accent underline decoration-accent decoration-[3px] underline-offset-[6px]",
} as const;

export function HowItWorks() {
  const { t, i18n } = useTranslation("about");
  const lang = i18n.language;
  const numeral = new Intl.NumberFormat(lang);

  return (
    <Article kicker={t("eyebrow")} title={t("title")} lead={t("lead")}>
      <Section number={1} title={t("flow.title")}>
        <ol className="space-y-6">
          {STEPS.map((step, i) => (
            <li key={step} className="grid grid-cols-[2rem_minmax(0,1fr)]">
              <span className="font-semibold text-ink tabular-nums" aria-hidden="true">{numeral.format(i + 1)}</span>
              <div>
                <h3 className="font-semibold text-ink">{t(`flow.${step}.title`)}</h3>
                <p className="mt-1">{t(`flow.${step}.body`)}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      <Section number={2} title={t("server.title")}>
        <div className="grid gap-y-8 sm:grid-cols-2">
          <div className="sm:pe-8">
            <Kicker tone="ink">{t("server.stored")}</Kicker>
            <ul className="mt-4 space-y-2">
              {STORED.map((item) => (
                <li key={item} className="flex gap-3">
                  <Check className="mt-1.5 size-4 shrink-0 text-ink-3" aria-hidden="true"/>
                  {t(`server.storedItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
          <div className="border-line sm:border-s sm:ps-8">
            <Kicker tone="ink">{t("server.never")}</Kicker>
            <ul className="mt-4 space-y-2">
              {NEVER.map((item) => (
                <li key={item} className="flex gap-3">
                  <X className="mt-1.5 size-4 shrink-0 text-ink" aria-hidden="true"/>
                  {t(`server.neverItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
        </div>
        <Small>{t("server.note")}</Small>
      </Section>

      <Section number={3} title={t("link.title")}>
        <p>{t("link.body")}</p>
        <p dir="ltr" className="border-t-[3px] border-b border-t-ink border-b-line pt-4 pb-5 font-mono text-[0.9375rem] leading-[2] break-all text-ink">
          <span className={PART_MARKS.server}>{serverUrl()}</span>
          <span className="text-ink-3">/s/</span>
          <span className={PART_MARKS.id}>{SAMPLE_ID}</span>
          <span className="text-ink-3">?lng=</span>
          <span className={PART_MARKS.lang}>{currentLanguage()}</span>
          <span className="text-ink-3">#</span>
          <span className={PART_MARKS.key}>{SAMPLE_KEY}</span>
        </p>
        <dl className="grid gap-x-10 gap-y-6 sm:grid-cols-2">
          {LINK_PARTS.map((part) => (
            <div key={part}>
              <dt className="font-semibold text-ink">
                <span className={PART_MARKS[part]}>{t(`link.parts.${part}.name`)}</span>
              </dt>
              <dd className="mt-2 broadsheet-small">{t(`link.parts.${part}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section number={4} title={t("crypto.title")}>
        <p>{t("crypto.body")}</p>
        <table className="w-full border-t-[3px] border-ink text-start">
          <tbody>
            {CRYPTO_ROWS.map((row) => (
              <tr key={row.key} className="flex flex-col gap-1 border-b border-line py-3 sm:table-row sm:py-0">
                <th scope="row" className="text-start align-baseline font-semibold text-ink sm:w-2/5 sm:py-3 sm:pe-6">{t(`crypto.rows.${row.key}`)}</th>
                <td className="align-baseline font-mono text-[0.9375rem] leading-[1.6] sm:py-3" dir="ltr">{row.value}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <Small>
          {t("crypto.spec")}{" "}
          <a href={PROTOCOL_URL} target="_blank" rel="noopener noreferrer" className={LINK} dir="ltr">docs/protocol.md</a>
        </Small>
      </Section>

      <Section number={5} title={t("once.title")}>
        <p>{t("once.read")}</p>
        <p>{t("once.load")}</p>
        <p>{t("once.expiry", { min: formatDuration(appConfig.ttl.min, lang), max: formatDuration(appConfig.ttl.max, lang) })}</p>
      </Section>

      <Section number={6} title={t("token.title")}>
        <p>{t("token.body")}</p>
        <p>{t("token.wrong")}</p>
      </Section>

      <Section number={7} title={t("limits.title")}>
        <dl className="border-t-[3px] border-ink">
          <Limit label={t("limits.size")} value={formatBytes(appConfig.maxSecretSize - OVERHEAD, lang)}/>
          <Limit label={t("limits.default")} value={formatDuration(appConfig.ttl.default, lang)}/>
          <Limit label={t("limits.range")} value={`${formatDuration(appConfig.ttl.min, lang)} – ${formatDuration(appConfig.ttl.max, lang)}`}/>
        </dl>
        <Small>{t("limits.note")}</Small>
      </Section>

      <Section number={8} title={t("caveats.title")}>
        <dl className="border-b border-line">
          {CAVEATS.map((item, i) => (
            <div key={item} className={classNames("pt-3 pb-5", i > 0 && "border-t border-line")}>
              <dt className="font-semibold text-ink">{t(`caveats.${item}.title`)}</dt>
              <dd className="mt-1">{t(`caveats.${item}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section number={9} title={t("faq.title")}>
        <div className="border-b border-line">
          {FAQ.map((item, i) => (
            <details key={item} className={classNames("group", i > 0 && "border-t border-line")}>
              <summary className="flex min-h-12 list-none items-center justify-between gap-6 py-3 font-semibold text-ink cursor-pointer [&::-webkit-details-marker]:hidden">
                {t(`faq.${item}.q`)}
                <Plus className="size-4 shrink-0 text-ink-3 group-open:hidden" aria-hidden="true"/>
                <Minus className="hidden size-4 shrink-0 text-ink-3 group-open:block" aria-hidden="true"/>
              </summary>
              <p className="pb-5">{t(`faq.${item}.a`)}</p>
            </details>
          ))}
        </div>
      </Section>

      <div className="border-t border-line pt-6">
        <Link to="/" className={classNames(BLOCK, "w-full sm:w-auto sm:min-w-56")}>
          {t("cta")}
          <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
        </Link>
      </div>
    </Article>
  );
}

interface LimitProps {
  label: string;
  value: string;
}

// A limit is a figure, so it is set like one: the label at the start of the row, the number at its end.
const Limit = ({ label, value }: LimitProps) => (
  <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 border-b border-line py-3">
    <dt className="broadsheet-kicker text-ink-3">{label}</dt>
    <dd className="broadsheet-head text-ink">{value}</dd>
  </div>
);
