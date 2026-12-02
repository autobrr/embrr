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

import { Command, Line, Section } from "./ui";

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();

  return (
    <article>
      <header>
        <p className="text-ink-3">{t("eyebrow")}</p>
        <h1 tabIndex={-1} className="font-semibold text-ink focus:outline-none">{t("title")}</h1>
        <p className="mt-2.75 ps-[2ch] text-ink-2 sm:ps-[4ch]">{t("lead")}</p>
      </header>

      <Section title={t("install.title")}>
        <p>
          {t("install.release")}{" "}
          <a href={RELEASES_URL} target="_blank" rel="noopener noreferrer" className="tty-link">{t("install.releasesLink")}</a>
        </p>
        <p>{t("install.go")}</p>
        <Command code={INSTALL_COMMAND}/>
      </Section>

      <Section title={t("server.title")}>
        <p>{t("server.body")}</p>
        <Command code={serverEnv(server)}/>
        <p>{t("server.config")}</p>
        <Command code={serverConfig(server)} prompt={false}/>
        <p className="text-ink-3">{t("server.order")}</p>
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
        <Line glyph="!" className="text-ink">
          <p>{t("view.quote")}</p>
        </Line>
      </Section>

      <Section title={t("version.title")}>
        <p>{t("version.body")}</p>
        <Command code={VERSION_COMMAND}/>
      </Section>
    </article>
  );
}

interface ExampleProps {
  label: string;
  code: string;
}

// An example reads like a line of a shell script: the comment, then the command.
const Example = ({ label, code }: ExampleProps) => (
  <div>
    <Line glyph="#" className="text-ink-2">
      <p>{label}</p>
    </Line>
    <Command code={code}/>
  </div>
);

interface FlagsProps {
  flags: ReadonlyArray<CliFlag>;
}

function Flags({ flags }: FlagsProps) {
  const { t } = useTranslation("cli");

  return (
    <table className="grid w-full border-b border-line text-start sm:grid-cols-[max-content_minmax(0,1fr)] sm:gap-x-[2ch]">
      <tbody className="contents">
        {flags.map((flag) => (
          <tr key={flag} className="border-t border-line py-[5px] sm:col-span-2 sm:grid sm:grid-cols-subgrid">
            <th scope="row" dir="ltr" className="block text-start font-normal text-ink rtl:text-right sm:whitespace-nowrap">{FLAG_NAMES[flag]}</th>
            <td className="block ps-[2ch] sm:ps-0">{t(`flags.${flag}`)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
