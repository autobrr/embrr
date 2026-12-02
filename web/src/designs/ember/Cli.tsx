import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { currentLanguage } from "@app/i18n";
import {
  CREATE_FLAGS,
  FLAG_NAMES,
  INSTALL_COMMAND,
  RELEASES_URL,
  VERSION_COMMAND,
  VIEW_FLAGS,
  createExamples,
  serverConfig,
  serverEnv,
  viewExamples,
  type CliFlag
} from "@content/cli";
import { classNames, serverUrl } from "@utils/utils";

import { CARD, LINK } from "./styles";
import { CodeBlock } from "./ui";

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();

  return (
    <article className="mx-auto max-w-3xl">
      <header className="mb-12">
        <p className="text-sm font-medium text-accent">{t("eyebrow")}</p>
        <h1 tabIndex={-1} className="mt-2 text-balance text-3xl font-semibold tracking-tight text-ink focus:outline-none sm:text-4xl">{t("title")}</h1>
        <p className="mt-4 max-w-2xl text-pretty text-base leading-relaxed text-ink-2 sm:text-lg">{t("lead")}</p>
      </header>

      <Section title={t("install.title")}>
        <p>
          {t("install.release")}{" "}
          <a href={RELEASES_URL} target="_blank" rel="noopener noreferrer" className={LINK}>{t("install.releasesLink")}</a>
        </p>
        <p>{t("install.go")}</p>
        <CodeBlock code={INSTALL_COMMAND}/>
      </Section>

      <Section title={t("server.title")}>
        <p>{t("server.body")}</p>
        <CodeBlock code={serverEnv(server)}/>
        <p>{t("server.config")}</p>
        <CodeBlock code={serverConfig(server)}/>
        <p className="text-sm text-ink-3">{t("server.order")}</p>
      </Section>

      <Section title={t("create.title")}>
        <p>{t("create.body")}</p>
        {createExamples(currentLanguage()).map((example) => (
          <Example key={example.key} label={t(`create.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={CREATE_FLAGS} t={t}/>
      </Section>

      <Section title={t("view.title")}>
        <p>{t("view.body")}</p>
        {viewExamples(server).map((example) => (
          <Example key={example.key} label={t(`view.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={VIEW_FLAGS} t={t}/>
        <p className="text-sm text-ink-3">{t("view.quote")}</p>
      </Section>

      <Section title={t("version.title")}>
        <p>{t("version.body")}</p>
        <CodeBlock code={VERSION_COMMAND}/>
      </Section>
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

interface ExampleProps {
  label: string;
  code: string;
}

const Example = ({ label, code }: ExampleProps) => (
  <div className="pt-1">
    <p className="mb-1.5 text-sm text-ink-3">{label}</p>
    <CodeBlock code={code}/>
  </div>
);

interface FlagsProps {
  flags: ReadonlyArray<CliFlag>;
  t: ReturnType<typeof useTranslation<"cli">>["t"];
}

const Flags = ({ flags, t }: FlagsProps) => (
  <div className={classNames(CARD, "mt-2 overflow-hidden")}>
    <table className="w-full text-sm">
      <tbody className="divide-y divide-line">
        {flags.map((flag) => (
          <tr key={flag} className="flex flex-col gap-1 px-4 py-3 sm:table-row sm:p-0">
            <th scope="row" className="text-start font-mono text-[13px] font-medium whitespace-nowrap text-ink sm:w-1/3 sm:px-5 sm:py-3" dir="ltr">{FLAG_NAMES[flag]}</th>
            <td className="text-ink-2 sm:px-5 sm:py-3">{t(`flags.${flag}`)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  </div>
);
