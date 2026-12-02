// baseUrl is the path the app is served under, with a slash at each end. index.html carries it in
// <base href>, so it is where the browser resolves a relative URL from.
export function baseUrl(): string {
  return new URL(".", document.baseURI).pathname;
}

// serverUrl is the origin plus the base URL without its trailing slash: the server URL of a share
// link and what the CLI takes as --server.
export function serverUrl(): string {
  return window.location.origin + baseUrl().replace(/\/$/, "");
}

const FALLBACK_CONFIG: AppConfig = {
  version: "",
  maxSecretSize: 26 * 1024 * 1024,
  ttl: { min: 60, default: 24 * 3600, max: 7 * 24 * 3600 },
};

const readAppConfig = (): AppConfig => {
  try {
    const cfg = JSON.parse(document.getElementById("embrr-config")?.textContent ?? "") as Partial<AppConfig>;

    return { ...FALLBACK_CONFIG, ...cfg, ttl: { ...FALLBACK_CONFIG.ttl, ...cfg.ttl } };
  } catch {
    // The block still holds its template text when no server rendered index.html.
    return FALLBACK_CONFIG;
  }
};

export const appConfig = readAppConfig();

// focusHeading takes the focus to the heading of the screen now shown, so a screen reader announces
// it. Every design puts its screens in <main id="main"> under one <h1 tabIndex={-1}>.
export const focusHeading = () => {
  document.querySelector<HTMLElement>("#main h1")?.focus();
};

// skipToContent is the click handler of a skip link. The page has a <base href>, which a bare
// "#main" resolves against, so following the link would leave the page.
export const skipToContent = (e: { preventDefault: () => void }) => {
  e.preventDefault();
  focusHeading();
};

export function classNames(...classes: Array<string | false | null | undefined>) {
  return classes.filter(Boolean).join(" ");
}

const BYTE_UNITS = ["byte", "kilobyte", "megabyte", "gigabyte"] as const;

// formatBytes counts in 1024s, as the server's MiB limits do, with the short unit names people know.
export const formatBytes = (bytes: number, lang?: string): string => {
  let value = bytes;
  let unit = 0;

  while (value >= 1024 && unit < BYTE_UNITS.length - 1) {
    value /= 1024;
    unit++;
  }

  return new Intl.NumberFormat(lang, {
    style: "unit",
    unit: BYTE_UNITS[unit],
    unitDisplay: unit === 0 ? "long" : "short",
    maximumFractionDigits: value < 10 && unit > 0 ? 1 : 0,
  }).format(value);
};

const DURATION_UNITS = [
  { unit: "day", seconds: 86400 },
  { unit: "hour", seconds: 3600 },
  { unit: "minute", seconds: 60 },
] as const;

// formatDuration names a lifetime in the largest unit it is a whole number of, like "3 days".
export const formatDuration = (seconds: number, lang?: string, unitDisplay: "long" | "short" | "narrow" = "long"): string => {
  const match = DURATION_UNITS.find((u) => seconds >= u.seconds && seconds % u.seconds === 0) ?? DURATION_UNITS[2];

  return new Intl.NumberFormat(lang, { style: "unit", unit: match.unit, unitDisplay }).format(Math.round(seconds / match.seconds));
};

export const formatDateTime = (date: Date, lang?: string): string =>
  new Intl.DateTimeFormat(lang, { dateStyle: "medium", timeStyle: "short" }).format(date);

const RELATIVE_UNITS = [
  { unit: "day", seconds: 86400 },
  { unit: "hour", seconds: 3600 },
  { unit: "minute", seconds: 60 },
] as const;

// formatRelative says how far ahead date is, like "in 3 hours", rounded to the largest unit.
export const formatRelative = (date: Date, lang?: string, now = Date.now()): string => {
  const seconds = Math.max(0, (date.getTime() - now) / 1000);
  const match = RELATIVE_UNITS.find((u) => seconds >= u.seconds) ?? RELATIVE_UNITS[2];

  return new Intl.RelativeTimeFormat(lang, { numeric: "auto" }).format(Math.max(1, Math.round(seconds / match.seconds)), match.unit);
};

const utf8 = new TextEncoder();

export const utf8Length = (s: string): number => utf8.encode(s).length;

// fitName shortens a file name to at most max UTF-8 bytes, keeping its extension, so a long name
// does not stop a file from being shared.
export const fitName = (name: string, max: number): string => {
  if (utf8Length(name) <= max) {
    return name;
  }

  const dot = name.lastIndexOf(".");
  const ext = dot > 0 && name.length - dot <= 16 ? name.slice(dot) : "";
  const chars = Array.from(name.slice(0, name.length - ext.length));

  while (chars.length > 0 && utf8Length(chars.join("") + "…" + ext) > max) {
    chars.pop();
  }

  return chars.join("") + "…" + ext;
};
