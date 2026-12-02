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

import { CODE, H1, LABEL, LINK, SHEET } from "./styles";
import { CodeBlock } from "./ui";

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();

  return (
    <article className={SHEET}>
      <header>
        <p className={LABEL}>{t("eyebrow")}</p>
        <h1 tabIndex={-1} className={classNames(H1, "mt-1")}>{t("title")}</h1>
        <p className="mt-3.5 text-pretty text-ink-2">{t("lead")}</p>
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
        <p className="text-base text-ink-3">{t("server.order")}</p>
      </Section>

      <Section title={t("create.title")}>
        <p>{t("create.body")}</p>
        {createExamples(currentLanguage()).map((example) => (
          <Example key={example.key} label={t(`create.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={CREATE_FLAGS}/>
      </Section>

      <Section title={t("view.title")}>
        <p>{t("view.body")}</p>
        {viewExamples(server).map((example) => (
          <Example key={example.key} label={t(`view.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={VIEW_FLAGS}/>
        <p className="text-base text-ink-3">{t("view.quote")}</p>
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
  <section className="mt-14">
    <h2 className="text-[1.375rem] leading-[1.3] text-balance text-ink">{title}</h2>
    <div className="mt-3.5 space-y-3.5 text-pretty text-ink">{children}</div>
  </section>
);

interface ExampleProps {
  label: string;
  code: string;
}

const Example = ({ label, code }: ExampleProps) => (
  <div>
    <p className={classNames(LABEL, "mb-1")}>{label}</p>
    <CodeBlock code={code}/>
  </div>
);

interface FlagsProps {
  flags: ReadonlyArray<CliFlag>;
}

function Flags({ flags }: FlagsProps) {
  const { t } = useTranslation("cli");

  return (
    <table className="w-full border-y border-line text-start">
      <tbody className="divide-y divide-line">
        {flags.map((flag) => (
          <tr key={flag} className="flex flex-col py-2 sm:table-row sm:py-0">
            <th scope="row" className={classNames(CODE, "text-start align-baseline font-normal whitespace-nowrap text-ink sm:w-2/5 sm:py-2 sm:pe-4")} dir="ltr">{FLAG_NAMES[flag]}</th>
            <td className="align-baseline text-ink-2 sm:py-2">{t(`flags.${flag}`)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
