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
  viewExamples
} from "@content/cli";
import { serverUrl } from "@utils/utils";

import { DocsPage, DocsSection, DocsTable, Example } from "./docs";
import { LINK } from "./styles";
import { CodeBlock } from "./ui";

const SECTIONS = ["install", "server", "create", "view", "version"] as const;

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();

  return (
    <DocsPage
      route="/cli"
      eyebrow={t("eyebrow")}
      title={t("title")}
      lead={t("lead")}
      sections={SECTIONS.map((id) => ({ id, title: t(`${id}.title`) }))}
    >
      <DocsSection id="install" title={t("install.title")}>
        <p>
          {t("install.release")}{" "}
          <a href={RELEASES_URL} target="_blank" rel="noopener noreferrer" className={LINK}>{t("install.releasesLink")}</a>
        </p>
        <p>{t("install.go")}</p>
        <CodeBlock code={INSTALL_COMMAND}/>
      </DocsSection>

      <DocsSection id="server" title={t("server.title")}>
        <p>{t("server.body")}</p>
        <CodeBlock code={serverEnv(server)}/>
        <p>{t("server.config")}</p>
        <CodeBlock code={serverConfig(server)}/>
        <p className="text-xs text-ink-3">{t("server.order")}</p>
      </DocsSection>

      <DocsSection id="create" title={t("create.title")}>
        <p>{t("create.body")}</p>
        {createExamples(currentLanguage()).map((example) => (
          <Example key={example.key} label={t(`create.examples.${example.key}`)} code={example.code}/>
        ))}
        <DocsTable code="name" rows={CREATE_FLAGS.map((flag) => ({ key: flag, name: FLAG_NAMES[flag], value: t(`flags.${flag}`) }))}/>
      </DocsSection>

      <DocsSection id="view" title={t("view.title")}>
        <p>{t("view.body")}</p>
        {viewExamples(server).map((example) => (
          <Example key={example.key} label={t(`view.examples.${example.key}`)} code={example.code}/>
        ))}
        <DocsTable code="name" rows={VIEW_FLAGS.map((flag) => ({ key: flag, name: FLAG_NAMES[flag], value: t(`flags.${flag}`) }))}/>
        <p className="text-xs text-ink-3">{t("view.quote")}</p>
      </DocsSection>

      <DocsSection id="version" title={t("version.title")}>
        <p>{t("version.body")}</p>
        <CodeBlock code={VERSION_COMMAND}/>
      </DocsSection>
    </DocsPage>
  );
}
