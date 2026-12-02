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

import { TEXT_LINK } from "./styles";
import { CodeBlock } from "./ui";

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();

  return (
    <article data-heat="cold">
      <header>
        <p className="burn-label mb-4 text-ink-3">{t("eyebrow")}</p>
        <h1 tabIndex={-1} className="burn-poster focus:outline-none">{t("title")}</h1>
        <p className="mt-6 max-w-[60ch] text-lg text-pretty text-ink-2 sm:mt-8">{t("lead")}</p>
      </header>

      <Section n={1} title={t("install.title")}>
        <p>
          {t("install.release")}{" "}
          <a href={RELEASES_URL} target="_blank" rel="noopener noreferrer" className={classNames(TEXT_LINK, "text-ink decoration-1")}>{t("install.releasesLink")}</a>
        </p>
        <p>{t("install.go")}</p>
        <CodeBlock code={INSTALL_COMMAND}/>
      </Section>

      <Section n={2} title={t("server.title")}>
        <p>{t("server.body")}</p>
        <CodeBlock code={serverEnv(server)}/>
        <p>{t("server.config")}</p>
        <CodeBlock code={serverConfig(server)}/>
        <p className="text-sm text-ink-3">{t("server.order")}</p>
      </Section>

      <Section n={3} title={t("create.title")}>
        <p>{t("create.body")}</p>
        {createExamples(currentLanguage()).map((example) => (
          <Example key={example.key} label={t(`create.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={CREATE_FLAGS}/>
      </Section>

      <Section n={4} title={t("view.title")}>
        <p>{t("view.body")}</p>
        {viewExamples(server).map((example) => (
          <Example key={example.key} label={t(`view.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={VIEW_FLAGS}/>
        <p className="border-s-4 border-line-strong ps-5 text-ink">{t("view.quote")}</p>
      </Section>

      <Section n={5} title={t("version.title")}>
        <p>{t("version.body")}</p>
        <CodeBlock code={VERSION_COMMAND}/>
      </Section>
    </article>
  );
}

interface SectionProps {
  n: number;
  title: string;
  children: ReactNode;
}

const Section = ({ n, title, children }: SectionProps) => (
  <section className="mt-16 grid gap-x-8 gap-y-5 border-t-2 border-line-strong pt-5 lg:grid-cols-12">
    <div className="flex min-w-0 items-baseline gap-4 lg:col-span-4 lg:block">
      <p className="burn-figure text-ink-3" dir="ltr" aria-hidden="true">{String(n).padStart(2, "0")}</p>
      <h2 className="burn-head text-balance lg:mt-3">{title}</h2>
    </div>
    <div className="min-w-0 max-w-[68ch] space-y-4 text-ink-2 lg:col-span-8 lg:pt-1.5">{children}</div>
  </section>
);

interface ExampleProps {
  label: string;
  code: string;
}

const Example = ({ label, code }: ExampleProps) => (
  <div>
    <p className="mb-1.5 text-sm text-ink-3">{label}</p>
    <CodeBlock code={code}/>
  </div>
);

interface FlagsProps {
  flags: ReadonlyArray<CliFlag>;
}

function Flags({ flags }: FlagsProps) {
  const { t } = useTranslation("cli");

  return (
    <table className="w-full border-t-2 border-line-strong">
      <tbody>
        {flags.map((flag) => (
          <tr key={flag} className="flex flex-col gap-1 border-b border-line py-3 sm:table-row sm:py-0">
            <th scope="row" className="text-start font-mono text-[0.8125rem] font-medium whitespace-nowrap text-ink sm:w-2/5 sm:py-3 sm:pe-6 sm:align-top" dir="ltr">{FLAG_NAMES[flag]}</th>
            <td className="text-sm sm:py-3">{t(`flags.${flag}`)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
