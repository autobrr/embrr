// What the CLI page says, as keys of the cli namespace and the commands no language translates.
// A design decides how it reads.

import { SAMPLE_ID, SAMPLE_KEY } from "./about";

export const RELEASES_URL = "https://github.com/autobrr/embrr/releases";

export const INSTALL_COMMAND = "go install github.com/autobrr/embrr/cmd/embrr@latest";
export const VERSION_COMMAND = "embrr version";

export const serverEnv = (server: string) => `export EMBRR_SERVER=${server}`;
export const serverConfig = (server: string) => `# ~/.config/embrr/config.toml\nserver = "${server}"`;

export const CREATE_FLAGS = ["text", "file", "ttl", "lang", "json", "quiet", "server"] as const;
export const VIEW_FLAGS = ["output", "json"] as const;

export type CliFlag = (typeof CREATE_FLAGS)[number] | (typeof VIEW_FLAGS)[number];

export const FLAG_NAMES: Record<CliFlag, string> = {
  text: "--text <secret>",
  file: "--file <path>",
  ttl: "--ttl <duration>",
  lang: "--lang <code>",
  json: "--json",
  quiet: "--quiet",
  server: "--server <url>",
  output: "--output <path | dir | ->",
};

// createExamples are the commands under "Create a secret". lang is the language of the page, so the
// --lang example is one the reader would type.
export const createExamples = (lang: string) => [
  { key: "text", code: "embrr create --text 'correct horse battery staple'" },
  { key: "stdin", code: "pass show db/prod | embrr create --ttl 1h" },
  { key: "file", code: "embrr create --file ./id_ed25519 --text 'deploy key for ci'" },
  { key: "lang", code: `embrr create --file report.pdf --lang ${lang} --quiet` },
  { key: "json", code: "embrr create --text 's3cret' --json" },
] as const;

// viewExamples are the commands under "Open a secret", with a link to this server.
export const viewExamples = (server: string) => {
  const link = `${server}/s/${SAMPLE_ID}#${SAMPLE_KEY}`;

  return [
    { key: "print", code: `embrr view '${link}'` },
    { key: "output", code: `embrr view --output ~/Downloads/ '${link}'` },
    { key: "stdout", code: `embrr view --output - '${link}' > backup.key` },
    { key: "stdin", code: "pbpaste | embrr view" },
  ] as const;
};
