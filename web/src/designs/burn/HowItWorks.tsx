import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight, Check, Plus, X } from "lucide-react";

import { currentLanguage } from "@app/i18n";
import { CAVEATS, CRYPTO_ROWS, FAQ, LINK_PARTS, NEVER, PROTOCOL_URL, SAMPLE_ID, SAMPLE_KEY, STEPS, STORED } from "@content/about";
import { OVERHEAD } from "@lib/secret";
import { appConfig, classNames, formatBytes, formatDuration, serverUrl } from "@utils/utils";

import { BLOCK_SOLID, TEXT_LINK } from "./styles";

export function HowItWorks() {
  const { t, i18n } = useTranslation("about");
  const lang = i18n.language;
  const server = serverUrl();

  return (
    <article data-heat="cold">
      <header>
        <p className="burn-label mb-4 text-ink-3">{t("eyebrow")}</p>
        <h1 tabIndex={-1} className="burn-poster focus:outline-none">{t("title")}</h1>
        <p className="mt-6 max-w-[60ch] text-lg text-pretty text-ink-2 sm:mt-8">{t("lead")}</p>
      </header>

      <Section n={1} title={t("flow.title")}>
        <ol>
          {STEPS.map((step, i) => (
            <li key={step} className="flex gap-5 border-b border-line py-4 first:pt-0 last:border-b-0 last:pb-0">
              <span className="burn-subhead w-6 shrink-0 text-ink-3" aria-hidden="true">{i + 1}</span>
              <div>
                <h3 className="font-semibold text-ink">{t(`flow.${step}.title`)}</h3>
                <p className="mt-1">{t(`flow.${step}.body`)}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      <Section n={2} title={t("server.title")}>
        <div className="grid gap-x-8 gap-y-8 sm:grid-cols-2">
          <div>
            <h3 className="burn-label border-b-2 border-line-strong pb-2 text-ink">{t("server.stored")}</h3>
            <ul>
              {STORED.map((item) => (
                <li key={item} className="flex gap-3 border-b border-line py-3">
                  <Check className="mt-1 size-4 shrink-0 text-ink-3" strokeWidth={2.5} aria-hidden="true"/>
                  {t(`server.storedItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
          <div>
            <h3 className="burn-label border-b-2 border-line-strong pb-2 text-ink">{t("server.never")}</h3>
            <ul>
              {NEVER.map((item) => (
                <li key={item} className="flex gap-3 border-b border-line py-3 text-ink">
                  <X className="mt-1 size-4 shrink-0" strokeWidth={3} aria-hidden="true"/>
                  {t(`server.neverItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
        </div>
        <p className="text-sm text-ink-3">{t("server.note")}</p>
      </Section>

      <Section n={3} title={t("link.title")}>
        <p>{t("link.body")}</p>
        <p className="border-y-2 border-line-strong py-4 font-mono text-[0.8125rem] leading-[2.2] break-all sm:text-[0.9375rem]" dir="ltr">
          <span>{server}</span>
          <span className="text-ink-3">/s/</span>
          <span className="box-decoration-clone border border-ink-2 px-1 py-0.5 text-ink">{SAMPLE_ID}</span>
          <span className="text-ink-3">?lng=</span>
          <span>{currentLanguage()}</span>
          <span className="text-ink">#</span>
          <span className="box-decoration-clone bg-ink px-1 py-0.5 font-medium text-canvas">{SAMPLE_KEY}</span>
        </p>
        <dl className="grid gap-x-8 gap-y-5 sm:grid-cols-2">
          {LINK_PARTS.map((part) => (
            <div key={part}>
              <dt className="burn-label text-ink">
                <span className={classNames(part === "key" && "bg-ink px-1.5 py-0.5 text-canvas")}>{t(`link.parts.${part}.name`)}</span>
              </dt>
              <dd className="mt-1.5 text-sm">{t(`link.parts.${part}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section n={4} title={t("crypto.title")}>
        <p>{t("crypto.body")}</p>
        <table className="w-full border-t-2 border-line-strong text-start">
          <tbody>
            {CRYPTO_ROWS.map((row) => (
              <tr key={row.key} className="flex flex-col gap-1 border-b border-line py-3 sm:table-row sm:py-0">
                <th scope="row" className="text-start font-semibold text-ink sm:w-2/5 sm:py-3 sm:pe-6 sm:align-top">{t(`crypto.rows.${row.key}`)}</th>
                <td className="font-mono text-[0.8125rem] sm:py-3" dir="ltr">{row.value}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="text-sm text-ink-3">
          {t("crypto.spec")}{" "}
          <a href={PROTOCOL_URL} target="_blank" rel="noopener noreferrer" className={classNames(TEXT_LINK, "font-mono text-ink decoration-1")}>docs/protocol.md</a>
        </p>
      </Section>

      <Section n={5} title={t("once.title")}>
        <p>{t("once.read")}</p>
        <p>{t("once.load")}</p>
        <p>{t("once.expiry", { min: formatDuration(appConfig.ttl.min, lang), max: formatDuration(appConfig.ttl.max, lang) })}</p>
      </Section>

      <Section n={6} title={t("token.title")}>
        <p>{t("token.body")}</p>
        <p>{t("token.wrong")}</p>
      </Section>

      <Section n={7} title={t("limits.title")}>
        <dl className="grid border-t-2 border-line-strong sm:grid-cols-3 sm:gap-x-8">
          <Limit label={t("limits.size")} value={formatBytes(appConfig.maxSecretSize - OVERHEAD, lang)}/>
          <Limit label={t("limits.default")} value={formatDuration(appConfig.ttl.default, lang)}/>
          <Limit label={t("limits.range")} value={`${formatDuration(appConfig.ttl.min, lang)} – ${formatDuration(appConfig.ttl.max, lang)}`}/>
        </dl>
        <p className="text-sm text-ink-3">{t("limits.note")}</p>
      </Section>

      <Section n={8} title={t("caveats.title")}>
        <ul className="space-y-6">
          {CAVEATS.map((item) => (
            <li key={item} className="border-s-4 border-line-strong ps-5">
              <h3 className="font-semibold text-ink">{t(`caveats.${item}.title`)}</h3>
              <p className="mt-1">{t(`caveats.${item}.body`)}</p>
            </li>
          ))}
        </ul>
      </Section>

      <Section n={9} title={t("faq.title")}>
        <div className="border-t-2 border-line-strong">
          {FAQ.map((item) => (
            <details key={item} className="group border-b border-line">
              <summary className="flex list-none items-start justify-between gap-4 py-4 font-semibold text-ink cursor-pointer [&::-webkit-details-marker]:hidden">
                {t(`faq.${item}.q`)}
                <Plus className="mt-1 size-4 shrink-0 transition-transform group-open:rotate-45" strokeWidth={3} aria-hidden="true"/>
              </summary>
              <p className="pb-5">{t(`faq.${item}.a`)}</p>
            </details>
          ))}
        </div>
      </Section>

      <div className="mt-16 flex border-t-2 border-line-strong pt-8">
        <Link to="/" className={classNames(BLOCK_SOLID, "burn-head min-h-[4.5rem] px-8 py-3")}>
          {t("cta")}
          <ArrowRight className="size-7 shrink-0 rtl:-scale-x-100" strokeWidth={3} aria-hidden="true"/>
        </Link>
      </div>
    </article>
  );
}

interface SectionProps {
  n: number;
  title: string;
  children: ReactNode;
}

// A section is a numeral and its head in the margin, and the reading beside them.
const Section = ({ n, title, children }: SectionProps) => (
  <section className="mt-16 grid gap-x-8 gap-y-5 border-t-2 border-line-strong pt-5 lg:grid-cols-12">
    <div className="flex min-w-0 items-baseline gap-4 lg:col-span-4 lg:block">
      <p className="burn-figure text-ink-3" dir="ltr" aria-hidden="true">{String(n).padStart(2, "0")}</p>
      <h2 className="burn-head text-balance lg:mt-3">{title}</h2>
    </div>
    <div className="min-w-0 max-w-[68ch] space-y-4 text-ink-2 lg:col-span-8 lg:pt-1.5">{children}</div>
  </section>
);

interface LimitProps {
  label: string;
  value: string;
}

const Limit = ({ label, value }: LimitProps) => (
  <div className="border-b border-line py-4">
    <dt className="burn-label text-ink-3">{label}</dt>
    <dd className="burn-head mt-2 text-ink">{value}</dd>
  </div>
);
