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
import { serverUrl } from "@utils/utils";

import { Article, Section, Small } from "./article";
import { LINK } from "./styles";
import { CodeBlock } from "./ui";

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();

  return (
    <Article kicker={t("eyebrow")} title={t("title")} lead={t("lead")}>
      <Section number={1} title={t("install.title")}>
        <p>
          {t("install.release")}{" "}
          <a href={RELEASES_URL} target="_blank" rel="noopener noreferrer" className={LINK}>{t("install.releasesLink")}</a>
        </p>
        <p>{t("install.go")}</p>
        <CodeBlock code={INSTALL_COMMAND}/>
      </Section>

      <Section number={2} title={t("server.title")}>
        <p>{t("server.body")}</p>
        <CodeBlock code={serverEnv(server)}/>
        <p>{t("server.config")}</p>
        <CodeBlock code={serverConfig(server)}/>
        <Small>{t("server.order")}</Small>
      </Section>

      <Section number={3} title={t("create.title")}>
        <p>{t("create.body")}</p>
        {createExamples(currentLanguage()).map((example) => (
          <Example key={example.key} label={t(`create.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={CREATE_FLAGS}/>
      </Section>

      <Section number={4} title={t("view.title")}>
        <p>{t("view.body")}</p>
        {viewExamples(server).map((example) => (
          <Example key={example.key} label={t(`view.examples.${example.key}`)} code={example.code}/>
        ))}
        <Flags flags={VIEW_FLAGS}/>
        <Small>{t("view.quote")}</Small>
      </Section>

      <Section number={5} title={t("version.title")}>
        <p>{t("version.body")}</p>
        <CodeBlock code={VERSION_COMMAND}/>
      </Section>
    </Article>
  );
}

interface ExampleProps {
  label: string;
  code: string;
}

const Example = ({ label, code }: ExampleProps) => (
  <figure className="pt-2">
    <figcaption className="mb-2 broadsheet-small text-ink-2 italic">{label}</figcaption>
    <CodeBlock code={code}/>
  </figure>
);

interface FlagsProps {
  flags: ReadonlyArray<CliFlag>;
}

function Flags({ flags }: FlagsProps) {
  const { t } = useTranslation("cli");

  return (
    <div className="pt-4">
      <table className="w-full border-t-[3px] border-ink text-start">
        <tbody>
          {flags.map((flag) => (
            <tr key={flag} className="flex flex-col gap-1 border-b border-line py-3 sm:table-row sm:py-0">
              <th scope="row" className="text-start align-baseline font-mono text-[0.9375rem] leading-[1.6] font-medium whitespace-nowrap text-ink sm:w-2/5 sm:py-3 sm:pe-6" dir="ltr">{FLAG_NAMES[flag]}</th>
              <td className="align-baseline sm:py-3">{t(`flags.${flag}`)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
