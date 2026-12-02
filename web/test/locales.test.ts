import { describe, expect, it } from "vitest";

const files = import.meta.glob<Record<string, unknown>>("../src/i18n/locales/*/*.json", { eager: true, import: "default" });

const LANGUAGES = ["en", "zh", "es", "hi", "ar", "pt"];

// flatten turns nested messages into "a.b.c" keys with their text.
const flatten = (obj: Record<string, unknown>, prefix = ""): Record<string, string> =>
  Object.entries(obj).reduce<Record<string, string>>((out, [key, value]) => {
    const path = prefix ? `${prefix}.${key}` : key;

    if (typeof value === "string") {
      out[path] = value;
    } else {
      Object.assign(out, flatten(value as Record<string, unknown>, path));
    }

    return out;
  }, {});

const placeholders = (s: string) => (s.match(/\{\{\s*\w+\s*\}\}/g) ?? []).map((p) => p.replace(/\s/g, "")).sort();

const locale = (lang: string, ns: string) => files[`../src/i18n/locales/${lang}/${ns}.json`];

const namespaces = Object.keys(files)
  .filter((path) => path.includes("/en/"))
  .map((path) => path.match(/\/en\/(\w+)\.json$/)![1]);

describe.each(LANGUAGES.filter((l) => l !== "en"))("%s", (lang) => {
  it.each(namespaces)("has every key of en in %s, with the same placeholders", (ns) => {
    const en = flatten(locale("en", ns));
    const other = locale(lang, ns);
    expect(other, `${lang}/${ns}.json`).toBeDefined();

    const translated = flatten(other);
    expect(Object.keys(translated).sort()).toEqual(Object.keys(en).sort());

    for (const [key, text] of Object.entries(en)) {
      expect(placeholders(translated[key]), `${lang} ${ns}.${key}`).toEqual(placeholders(text));
      expect(translated[key].trim(), `${lang} ${ns}.${key}`).not.toBe("");
    }
  });
});
