import i18n, { type BackendModule, type ResourceKey } from "i18next";
import { initReactI18next } from "react-i18next";
import LanguageDetector from "i18next-browser-languagedetector";

import about from "./locales/en/about.json";
import cli from "./locales/en/cli.json";
import common from "./locales/en/common.json";
import create from "./locales/en/create.json";
import view from "./locales/en/view.json";

// A design may add words of its own, in a namespace named after it.
import broadsheet from "./locales/en/broadsheet.json";
import burn from "./locales/en/burn.json";
import paper from "./locales/en/paper.json";
import schematic from "./locales/en/schematic.json";
import tty from "./locales/en/tty.json";

export const LANGUAGES = [
  { code: "en", name: "English" },
  { code: "zh", name: "中文" },
  { code: "es", name: "Español" },
  { code: "hi", name: "हिन्दी" },
  { code: "ar", name: "العربية" },
  { code: "pt", name: "Português" },
] as const;

export type LanguageCode = (typeof LANGUAGES)[number]["code"];

const SUPPORTED_LANGUAGES: string[] = LANGUAGES.map((l) => l.code);

const LANGUAGE_STORAGE_KEY = "embrr-language";

// English is the fallback for any key another language lacks, so every visitor needs it and it
// ships in the main bundle.
const en = { about, cli, common, create, view, broadsheet, burn, paper, schematic, tty };

// Every other language is a chunk per namespace, loaded when the language is picked.
const localeChunks = import.meta.glob<ResourceKey>(
  ["./locales/*/*.json", "!./locales/en/*.json"],
  { import: "default" }
);

const localeChunkBackend: BackendModule = {
  type: "backend",
  callbackApi: false,
  init() {},
  read(language, namespace) {
    const load = localeChunks[`./locales/${language}/${namespace}.json`];

    return load ? load() : {};
  },
};

// The longest the app waits for a language's chunks before it renders in English and switches over
// when they arrive.
const LANGUAGE_WAIT_MS = 3000;

const waitForLanguage = (loading: Promise<unknown>) =>
  Promise.race([loading, new Promise<void>((resolve) => setTimeout(resolve, LANGUAGE_WAIT_MS))]);

// The page follows the language: Arabic sets the whole document right to left.
const applyDocumentLanguage = (language: string) => {
  document.documentElement.lang = language;
  document.documentElement.dir = i18n.dir(language);
};

i18n.on("languageChanged", applyDocumentLanguage);

const initialized = i18n
  .use(localeChunkBackend)
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    resources: { en },
    partialBundledLanguages: true,
    fallbackLng: "en",
    supportedLngs: SUPPORTED_LANGUAGES,
    nonExplicitSupportedLngs: true,
    load: "languageOnly",
    defaultNS: "common",
    ns: Object.keys(en),
    detection: {
      // A share link's ?lng= is the sender's language for this one page. It is not saved, so it
      // never overrides what the recipient picked for themselves.
      order: ["querystring", "localStorage", "navigator"],
      lookupQuerystring: "lng",
      lookupLocalStorage: LANGUAGE_STORAGE_KEY,
      caches: [],
    },
    interpolation: {
      escapeValue: false,
    },
    react: {
      useSuspense: false,
    },
  });

export const i18nReady = waitForLanguage(initialized);

// currentLanguage is the supported language the page shows, the one a new share link carries.
export const currentLanguage = (): LanguageCode => (i18n.resolvedLanguage ?? "en") as LanguageCode;

export const pickLanguage = async (language: LanguageCode) => {
  try {
    localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
  } catch {
    // Without storage the choice lasts until the page closes.
  }

  await waitForLanguage(i18n.changeLanguage(language));
};

export default i18n;
