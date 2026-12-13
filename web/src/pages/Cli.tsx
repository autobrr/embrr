import { useTranslation } from "react-i18next";

import { Guide, Section } from "@components/guide";
import { currentLanguage } from "@app/i18n";
import { CodeBlock } from "@components/ui";
import { CARD, LINK } from "@utils/styles";
import { classNames, serverUrl } from "@utils/utils";

const RELEASES_URL = "https://github.com/autobrr/embrr/releases";

const CREATE_FLAGS = ["text", "file", "ttl", "lang", "json", "quiet", "server"] as const;
const VIEW_FLAGS = ["output", "json"] as const;

const FLAG_NAMES: Record<(typeof CREATE_FLAGS)[number] | (typeof VIEW_FLAGS)[number], string> = {
  text: "--text <secret>",
  file: "--file <path>",
  ttl: "--ttl <duration>",
  lang: "--lang <code>",
  json: "--json",
  quiet: "--quiet",
  server: "--server <url>",
  output: "--output <path | dir | ->",
};

export function Cli() {
  const { t } = useTranslation("cli");
  const server = serverUrl();
  const lang = currentLanguage();
  const sampleLink = `${server}/s/Kx7mP2nQa81Z#iZcjqbPIBnrWwHHkv_KDWeDcUr9hi3A0oMaVbgCVLrg`;

  const sections = {
    install: t("install.title"),
    server: t("server.title"),
    create: t("create.title"),
    view: t("view.title"),
    version: t("version.title"),
  };

  return (
    <Guide eyebrow={t("eyebrow")} title={t("title")} lead={t("lead")} sections={sections}>
      <Section id="install" title={sections.install}>
        <p>
          {t("install.release")}{" "}
          <a href={RELEASES_URL} target="_blank" rel="noopener noreferrer" className={LINK}>{t("install.releasesLink")}</a>
        </p>
        <p>{t("install.go")}</p>
        <CodeBlock code="go install github.com/autobrr/embrr/cmd/embrr@latest"/>
      </Section>

      <Section id="server" title={sections.server}>
        <p>{t("server.body")}</p>
        <CodeBlock code={`export EMBRR_SERVER=${server}`}/>
        <p>{t("server.config")}</p>
        <CodeBlock code={`# ~/.config/embrr/config.toml\nserver = "${server}"`}/>
        <p className="text-sm text-ink-3">{t("server.order")}</p>
      </Section>

      <Section id="create" title={sections.create}>
        <p>{t("create.body")}</p>
        <Example label={t("create.examples.text")} code={"embrr create --text 'correct horse battery staple'"}/>
        <Example label={t("create.examples.stdin")} code={"pass show db/prod | embrr create --ttl 1h"}/>
        <Example label={t("create.examples.file")} code={"embrr create --file ./id_ed25519 --text 'deploy key for ci'"}/>
        <Example label={t("create.examples.lang")} code={`embrr create --file report.pdf --lang ${lang} --quiet`}/>
        <Example label={t("create.examples.json")} code={"embrr create --text 's3cret' --json"}/>
        <Flags flags={CREATE_FLAGS} t={t}/>
      </Section>

      <Section id="view" title={sections.view}>
        <p>{t("view.body")}</p>
        <Example label={t("view.examples.print")} code={`embrr view '${sampleLink}'`}/>
        <Example label={t("view.examples.output")} code={`embrr view --output ~/Downloads/ '${sampleLink}'`}/>
        <Example label={t("view.examples.stdout")} code={`embrr view --output - '${sampleLink}' > backup.key`}/>
        <Example label={t("view.examples.stdin")} code={"pbpaste | embrr view"}/>
        <Flags flags={VIEW_FLAGS} t={t}/>
        <p className="text-sm text-ink-3">{t("view.quote")}</p>
      </Section>

      <Section id="version" title={sections.version}>
        <p>{t("version.body")}</p>
        <CodeBlock code="embrr version"/>
      </Section>
    </Guide>
  );
}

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
  flags: ReadonlyArray<keyof typeof FLAG_NAMES>;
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
