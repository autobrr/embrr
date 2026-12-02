import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Check, ChevronDown, X } from "lucide-react";

import { CARD, LINK } from "@utils/styles";
import { appConfig, classNames, formatBytes, formatDuration, serverUrl } from "@utils/utils";
import { OVERHEAD } from "@lib/secret";
import { currentLanguage } from "@app/i18n";

const PROTOCOL_URL = "https://github.com/autobrr/embrr/blob/main/docs/protocol.md";

const STEPS = ["key", "encrypt", "upload", "link", "open"] as const;
const STORED = ["blob", "tokenHash", "expiry", "size"] as const;
const NEVER = ["key", "plaintext", "fileName", "fileType"] as const;
const LINK_PARTS = ["server", "id", "lang", "key"] as const;
const CAVEATS = ["link", "first", "operator", "memory", "device", "metadata"] as const;
const FAQ = ["operator", "gone", "reveal", "recover", "delete", "files", "cli"] as const;

const SAMPLE_ID = "Kx7mP2nQa81Z";
const SAMPLE_KEY = "iZcjqbPIBnrWwHHkv_KDWeDcUr9hi3A0oMaVbgCVLrg";

const CRYPTO_ROWS = [
  { key: "masterKey", value: "256-bit random, crypto.getRandomValues" },
  { key: "derivation", value: "HKDF-SHA-256, empty salt" },
  { key: "encryption", value: "AES-256-GCM, 96-bit nonce, 128-bit tag" },
  { key: "aad", value: "version byte 0x01" },
  { key: "token", value: "HKDF info \"embrr/v1/access\"" },
  { key: "storedToken", value: "SHA-256(token)" },
  { key: "blob", value: "version ‖ nonce ‖ ciphertext ‖ tag" },
] as const;

export function HowItWorks() {
  const { t, i18n } = useTranslation("about");
  const lang = i18n.language;
  const server = serverUrl();

  return (
    <article className="mx-auto max-w-3xl">
      <header className="mb-12">
        <p className="text-sm font-medium text-ember">{t("eyebrow")}</p>
        <h1 className="mt-2 text-balance text-3xl font-semibold tracking-tight text-ink sm:text-4xl">{t("title")}</h1>
        <p className="mt-4 max-w-2xl text-pretty text-base leading-relaxed text-ink-2 sm:text-lg">{t("lead")}</p>
      </header>

      <Section title={t("flow.title")}>
        <ol className="space-y-5">
          {STEPS.map((step, i) => (
            <li key={step} className="flex gap-4">
              <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-ember-soft font-mono text-xs font-semibold text-ember">{i + 1}</span>
              <div>
                <h3 className="font-medium text-ink">{t(`flow.${step}.title`)}</h3>
                <p className="mt-1 text-ink-2">{t(`flow.${step}.body`)}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      <Section title={t("server.title")}>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className={classNames(CARD, "p-5")}>
            <h3 className="mb-3 text-sm font-semibold text-ink">{t("server.stored")}</h3>
            <ul className="space-y-2.5">
              {STORED.map((item) => (
                <li key={item} className="flex gap-2.5 text-sm text-ink-2">
                  <Check className="mt-0.5 size-4 shrink-0 text-ink-3" aria-hidden="true"/>
                  {t(`server.storedItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
          <div className={classNames(CARD, "p-5")}>
            <h3 className="mb-3 text-sm font-semibold text-ink">{t("server.never")}</h3>
            <ul className="space-y-2.5">
              {NEVER.map((item) => (
                <li key={item} className="flex gap-2.5 text-sm text-ink-2">
                  <X className="mt-0.5 size-4 shrink-0 text-ember" aria-hidden="true"/>
                  {t(`server.neverItems.${item}`)}
                </li>
              ))}
            </ul>
          </div>
        </div>
        <p className="mt-4 text-sm text-ink-3">{t("server.note")}</p>
      </Section>

      <Section title={t("link.title")}>
        <p>{t("link.body")}</p>
        <div className="mt-5 overflow-x-auto rounded-xl border border-line bg-surface-2 px-4 py-4 font-mono text-[13px] leading-loose" dir="ltr">
          <span className="whitespace-nowrap">
            <span className="text-ink-2">{server}</span>
            <span className="text-ink-3">/s/</span>
            <span className="rounded bg-surface px-1 text-ink ring-1 ring-line-strong">{SAMPLE_ID}</span>
            <span className="text-ink-3">?lng=</span>
            <span className="text-ink-2">{currentLanguage()}</span>
            <span className="text-ember">#</span>
            <span className="rounded bg-ember-soft px-1 text-ember">{SAMPLE_KEY}</span>
          </span>
        </div>
        <dl className="mt-5 grid gap-4 sm:grid-cols-2">
          {LINK_PARTS.map((part) => (
            <div key={part}>
              <dt className={classNames("text-sm font-medium", part === "key" ? "text-ember" : "text-ink")}>{t(`link.parts.${part}.name`)}</dt>
              <dd className="mt-1 text-sm text-ink-2">{t(`link.parts.${part}.body`)}</dd>
            </div>
          ))}
        </dl>
      </Section>

      <Section title={t("crypto.title")}>
        <p>{t("crypto.body")}</p>
        <div className={classNames(CARD, "mt-5 overflow-hidden")}>
          <table className="w-full text-start text-sm">
            <tbody className="divide-y divide-line">
              {CRYPTO_ROWS.map((row) => (
                <tr key={row.key} className="flex flex-col gap-1 px-4 py-3 sm:table-row sm:p-0">
                  <th scope="row" className="text-start font-medium text-ink sm:w-2/5 sm:px-5 sm:py-3">{t(`crypto.rows.${row.key}`)}</th>
                  <td className="font-mono text-[13px] text-ink-2 sm:px-5 sm:py-3" dir="ltr">{row.value}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="mt-4 text-sm text-ink-3">
          {t("crypto.spec")}{" "}
          <a href={PROTOCOL_URL} target="_blank" rel="noopener noreferrer" className={LINK}>docs/protocol.md</a>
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
        <dl className={classNames(CARD, "grid divide-y divide-line sm:grid-cols-3 sm:divide-x sm:divide-y-0 rtl:sm:divide-x-reverse")}>
          <Limit label={t("limits.size")} value={formatBytes(appConfig.maxSecretSize - OVERHEAD, lang)}/>
          <Limit label={t("limits.default")} value={formatDuration(appConfig.ttl.default, lang)}/>
          <Limit label={t("limits.range")} value={`${formatDuration(appConfig.ttl.min, lang)} – ${formatDuration(appConfig.ttl.max, lang)}`}/>
        </dl>
        <p className="mt-4 text-sm text-ink-3">{t("limits.note")}</p>
      </Section>

      <Section title={t("caveats.title")}>
        <ul className="space-y-4">
          {CAVEATS.map((item) => (
            <li key={item} className="border-s-2 border-ember/50 ps-4">
              <h3 className="font-medium text-ink">{t(`caveats.${item}.title`)}</h3>
              <p className="mt-1 text-ink-2">{t(`caveats.${item}.body`)}</p>
            </li>
          ))}
        </ul>
      </Section>

      <Section title={t("faq.title")}>
        <div className={classNames(CARD, "divide-y divide-line")}>
          {FAQ.map((item) => (
            <details key={item} className="group px-5 py-1">
              <summary className="flex list-none items-center justify-between gap-4 py-3.5 font-medium text-ink cursor-pointer [&::-webkit-details-marker]:hidden">
                {t(`faq.${item}.q`)}
                <ChevronDown className="size-4 shrink-0 text-ink-3 transition group-open:rotate-180" aria-hidden="true"/>
              </summary>
              <p className="pb-4 text-ink-2">{t(`faq.${item}.a`)}</p>
            </details>
          ))}
        </div>
      </Section>

      <p className="mt-12 text-center">
        <Link to="/" className={LINK}>{t("cta")}</Link>
      </p>
    </article>
  );
}

interface SectionProps {
  title: string;
  children: ReactNode;
}

const Section = ({ title, children }: SectionProps) => (
  <section className="mt-14 first-of-type:mt-0">
    <h2 className="mb-4 text-xl font-semibold tracking-tight text-ink">{title}</h2>
    <div className="space-y-3 text-[15px] leading-relaxed text-ink-2">{children}</div>
  </section>
);

interface LimitProps {
  label: string;
  value: string;
}

const Limit = ({ label, value }: LimitProps) => (
  <div className="px-5 py-4">
    <dt className="text-xs text-ink-3">{label}</dt>
    <dd className="mt-1 font-semibold text-ink">{value}</dd>
  </div>
);
