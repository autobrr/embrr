import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Check, X } from "lucide-react";

import { currentLanguage } from "@app/i18n";
import { CAVEATS, CRYPTO_ROWS, FAQ, LINK_PARTS, NEVER, PROTOCOL_URL, SAMPLE_ID, SAMPLE_KEY, STEPS, STORED } from "@content/about";
import { OVERHEAD } from "@lib/secret";
import { appConfig, classNames, formatBytes, formatDuration, serverUrl } from "@utils/utils";

import { CODE, H1, LABEL, LINK, SHEET, TEXT_BUTTON } from "./styles";

// The page is one long sheet set like a book: a narrow measure, run-in titles, and the step
// numbers hanging in the margin where there is one.
export function HowItWorks() {
  const { t, i18n } = useTranslation("about");
  const lang = i18n.language;
  const number = new Intl.NumberFormat(lang);

  return (
    <article className={SHEET}>
      <header>
        <p className={LABEL}>{t("eyebrow")}</p>
        <h1 tabIndex={-1} className={classNames(H1, "mt-1")}>{t("title")}</h1>
        <p className="mt-3.5 text-pretty text-ink-2">{t("lead")}</p>
      </header>

      <Section title={t("flow.title")}>
        <ol className="space-y-3.5">
          {STEPS.map((step, i) => (
            <li key={step} className="flex gap-x-3 sm:relative sm:block">
              <span className="w-4 shrink-0 text-ink-3 sm:absolute sm:-start-8 sm:w-5 sm:text-end" aria-hidden="true">{number.format(i + 1)}</span>
              <div>
                <h3 className="font-medium text-ink">{t(`flow.${step}.title`)}</h3>
                <p className="text-ink-2">{t(`flow.${step}.body`)}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      <Section title={t("server.title")}>
        <div className="grid gap-x-8 gap-y-5 sm:grid-cols-2">
          <div>
            <h3 className={LABEL}>{t("server.stored")}</h3>
            <ul className="mt-1.5 space-y-1.5">
              {STORED.map((item) => (
                <li key={item} className="flex gap-x-2.5">
                  <Check className="mt-[0.5em] size-3.5 shrink-0 text-ink-3" aria-hidden="true"/>
                  {t(`server.storedItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
          <div className="sm:border-s sm:border-line sm:ps-8">
            <h3 className={LABEL}>{t("server.never")}</h3>
            <ul className="mt-1.5 space-y-1.5">
              {NEVER.map((item) => (
                <li key={item} className="flex gap-x-2.5">
                  <X className="mt-[0.5em] size-3.5 shrink-0 text-danger" aria-hidden="true"/>
                  {t(`server.neverItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
        </div>
        <p className="text-base text-ink-3">{t("server.note")}</p>
      </Section>

      <Section title={t("link.title")}>
        <p>{t("link.body")}</p>
        <p className={classNames(CODE, "break-all text-ink-2")} dir="ltr">
          {serverUrl()}/s/
          <span className="text-ink underline decoration-ink-3 decoration-1 underline-offset-4">{SAMPLE_ID}</span>
          ?lng={currentLanguage()}#
          <span className="text-accent underline decoration-accent/50 decoration-1 underline-offset-4">{SAMPLE_KEY}</span>
        </p>
        <dl className="space-y-1.5">
          {LINK_PARTS.map((part) => (
            <div key={part} className="sm:flex sm:gap-x-4">
              <dt className={classNames("shrink-0 font-medium sm:w-24", part === "key" ? "text-accent" : "text-ink")}>{t(`link.parts.${part}.name`)}</dt>
              <dd className="text-ink-2">{t(`link.parts.${part}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section title={t("crypto.title")}>
        <p>{t("crypto.body")}</p>
        <table className="w-full border-y border-line text-start">
          <tbody className="divide-y divide-line">
            {CRYPTO_ROWS.map((row) => (
              <tr key={row.key} className="flex flex-col py-2 sm:table-row sm:py-0">
                <th scope="row" className="text-start align-baseline font-normal text-ink sm:w-2/5 sm:py-2 sm:pe-4">{t(`crypto.rows.${row.key}`)}</th>
                <td className={classNames(CODE, "align-baseline text-ink-2 sm:py-2")} dir="ltr">{row.value}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="text-base text-ink-3">
          {t("crypto.spec")}{" "}
          <a href={PROTOCOL_URL} target="_blank" rel="noopener noreferrer" className={LINK} dir="ltr">docs/protocol.md</a>
        </p>
      </Section>

      <Section title={t("once.title")}>
        <p>{t("once.read")}</p>
        <p>{t("once.load")}</p>
        <p>{t("once.expiry", { min: formatDuration(appConfig.ttl.min, lang), max: formatDuration(appConfig.ttl.max, lang) })}</p>
      </Section>

      <Section title={t("token.title")}>
        <p>{t("token.body")}</p>
        <p>{t("token.wrong")}</p>
      </Section>

      <Section title={t("limits.title")}>
        <dl className="space-y-1.5">
          <Limit label={t("limits.size")} value={formatBytes(appConfig.maxSecretSize - OVERHEAD, lang)}/>
          <Limit label={t("limits.default")} value={formatDuration(appConfig.ttl.default, lang)}/>
          <Limit label={t("limits.range")} value={`${formatDuration(appConfig.ttl.min, lang)} – ${formatDuration(appConfig.ttl.max, lang)}`}/>
        </dl>
        <p className="text-base text-ink-3">{t("limits.note")}</p>
      </Section>

      <Section title={t("caveats.title")}>
        <dl className="space-y-3.5">
          {CAVEATS.map((item) => (
            <div key={item}>
              <dt className="font-medium text-ink">{t(`caveats.${item}.title`)}</dt>
              <dd className="text-ink-2">{t(`caveats.${item}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section title={t("faq.title")}>
        <div className="divide-y divide-line border-y border-line">
          {FAQ.map((item) => (
            <details key={item}>
              <summary className="paper-question flex list-none items-baseline py-2.5 text-ink italic cursor-pointer [&::-webkit-details-marker]:hidden">
                {t(`faq.${item}.q`)}
              </summary>
              <p className="pb-3.5 text-ink-2">{t(`faq.${item}.a`)}</p>
            </details>
          ))}
        </div>
      </Section>

      <p className="mt-7">
        <Link to="/" className={TEXT_BUTTON}>{t("cta")}</Link>
      </p>
    </article>
  );
}

interface SectionProps {
  title: string;
  children: ReactNode;
}

const Section = ({ title, children }: SectionProps) => (
  <section className="mt-14">
    <h2 className="text-[1.375rem] leading-[1.3] text-balance text-ink">{title}</h2>
    <div className="mt-3.5 space-y-3.5 text-pretty text-ink">{children}</div>
  </section>
);

interface LimitProps {
  label: string;
  value: string;
}

const Limit = ({ label, value }: LimitProps) => (
  <div className="flex items-baseline">
    <dt className="paper-leader text-ink-2">{label}</dt>
    <dd className="text-end text-ink">{value}</dd>
  </div>
);
