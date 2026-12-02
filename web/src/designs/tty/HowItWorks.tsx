import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import { currentLanguage } from "@app/i18n";
import { CAVEATS, CRYPTO_ROWS, FAQ, LINK_PARTS, NEVER, PROTOCOL_URL, SAMPLE_ID, SAMPLE_KEY, STEPS, STORED } from "@content/about";
import { OVERHEAD } from "@lib/secret";
import { appConfig, classNames, formatBytes, formatDuration, serverUrl } from "@utils/utils";

import { Line, Section } from "./ui";

// Two columns that line up down a whole list: the name, then what it is. On a phone the name goes
// above.
const COLUMNS = "grid sm:grid-cols-[fit-content(24ch)_minmax(0,1fr)] sm:gap-x-[2ch]";
const COLUMNS_ROW = "grid sm:col-span-2 sm:grid-cols-subgrid";

// The same, ruled: a hairline over every row and one under the last.
const TABLE = classNames(COLUMNS, "border-b border-line");
const TABLE_ROW = classNames(COLUMNS_ROW, "border-t border-line py-[5px]");

export function HowItWorks() {
  const { t, i18n } = useTranslation("about");
  const lang = i18n.language;

  return (
    <article>
      <header>
        <p className="text-ink-3">{t("eyebrow")}</p>
        <h1 tabIndex={-1} className="font-semibold text-ink focus:outline-none">{t("title")}</h1>
        <p className="mt-2.75 ps-[2ch] text-ink-2 sm:ps-[4ch]">{t("lead")}</p>
      </header>

      <Section title={t("flow.title")}>
        <ol className="space-y-2.75">
          {STEPS.map((step, i) => (
            <li key={step} className="flex gap-x-[1ch]">
              <span aria-hidden="true" className="w-[2ch] shrink-0 text-ink-3">{i + 1}.</span>
              <div className="min-w-0">
                <h3 className="text-ink">{t(`flow.${step}.title`)}</h3>
                <p>{t(`flow.${step}.body`)}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      <Section title={t("server.title")}>
        <div className="grid gap-x-[4ch] gap-y-2.75 sm:grid-cols-2">
          <div>
            <h3 className="text-ink">{t("server.stored")}</h3>
            <ul>
              {STORED.map((item) => (
                <li key={item} className="flex gap-x-[1ch]">
                  <span aria-hidden="true" className="shrink-0 text-ink-3">+</span>
                  {t(`server.storedItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
          <div>
            <h3 className="text-ink">{t("server.never")}</h3>
            <ul>
              {NEVER.map((item) => (
                <li key={item} className="flex gap-x-[1ch]">
                  <span aria-hidden="true" className="shrink-0 text-accent">-</span>
                  {t(`server.neverItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
        </div>
        <p className="text-ink-3">{t("server.note")}</p>
      </Section>

      <Section title={t("link.title")}>
        <p>{t("link.body")}</p>
        <p className="tty-box break-all" dir="ltr">
          <span className="text-ink-2">{serverUrl()}</span>
          <span className="text-ink-3">/s/</span>
          <span className="font-semibold text-ink">{SAMPLE_ID}</span>
          <span className="text-ink-3">?lng=</span>
          <span className="text-ink-2">{currentLanguage()}</span>
          <span className="text-accent">#{SAMPLE_KEY}</span>
        </p>
        <dl className={COLUMNS}>
          {LINK_PARTS.map((part) => (
            <div key={part} className={COLUMNS_ROW}>
              <dt className={classNames("lowercase", part === "key" ? "text-accent" : "text-ink")}>{t(`link.parts.${part}.name`)}</dt>
              <dd className="ps-[2ch] sm:ps-0">{t(`link.parts.${part}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section title={t("crypto.title")}>
        <p>{t("crypto.body")}</p>
        <table className={classNames(TABLE, "w-full text-start")}>
          <tbody className="contents">
            {CRYPTO_ROWS.map((row) => (
              <tr key={row.key} className={TABLE_ROW}>
                <th scope="row" className="text-start font-normal text-ink">{t(`crypto.rows.${row.key}`)}</th>
                <td dir="ltr" className="rtl:text-right">{row.value}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="text-ink-3">
          {t("crypto.spec")}{" "}
          <a href={PROTOCOL_URL} target="_blank" rel="noopener noreferrer" className="tty-link" dir="ltr">docs/protocol.md</a>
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
        <dl className={TABLE}>
          <Limit label={t("limits.size")} value={formatBytes(appConfig.maxSecretSize - OVERHEAD, lang)}/>
          <Limit label={t("limits.default")} value={formatDuration(appConfig.ttl.default, lang)}/>
          <Limit label={t("limits.range")} value={`${formatDuration(appConfig.ttl.min, lang)} – ${formatDuration(appConfig.ttl.max, lang)}`}/>
        </dl>
        <p className="text-ink-3">{t("limits.note")}</p>
      </Section>

      <Section title={t("caveats.title")}>
        <ul className="space-y-2.75">
          {CAVEATS.map((item) => (
            <li key={item}>
              <Line glyph="!">
                <h3 className="text-ink">{t(`caveats.${item}.title`)}</h3>
                <p>{t(`caveats.${item}.body`)}</p>
              </Line>
            </li>
          ))}
        </ul>
      </Section>

      <Section title={t("faq.title")}>
        <div>
          {FAQ.map((item) => (
            <details key={item} className="tty-faq">
              <summary className="flex gap-x-[1ch] py-[5.5px] text-ink cursor-pointer">
                <span>{t(`faq.${item}.q`)}</span>
              </summary>
              <p className="pb-2.75 ps-[2ch]">{t(`faq.${item}.a`)}</p>
            </details>
          ))}
        </div>
      </Section>

      <p className="mt-11">
        <Link to="/" className="tty-btn tty-btn-primary">
          <span>{t("cta")}</span>
        </Link>
      </p>
    </article>
  );
}

interface LimitProps {
  label: string;
  value: string;
}

const Limit = ({ label, value }: LimitProps) => (
  <div className={TABLE_ROW}>
    <dt className="text-ink">{label}</dt>
    <dd>{value}</dd>
  </div>
);
