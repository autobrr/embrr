import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { NAV, REPO_URL } from "@content/site";
import type { LayoutProps } from "@designs/types";
import { nextTheme, setTheme, useTheme } from "@utils/theme";
import { appConfig, skipToContent } from "@utils/utils";

import { Toaster } from "./ui";

// The column is 80 characters, with two more of margin on each side.
const COLUMN = "mx-auto w-full max-w-[84ch] px-[2ch]";

export function Layout({ children }: LayoutProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#main" onClick={skipToContent} className="sr-only focus:not-sr-only focus:fixed focus:start-[2ch] focus:top-2.75 focus:z-50 focus:bg-accent focus:px-[1ch] focus:text-accent-ink focus:outline-none">
        {t("nav.skip")}
      </a>
      <header className="border-b border-line">
        <div className={`${COLUMN} flex flex-wrap items-center gap-x-[2ch]`}>
          <Link to="/" dir="ltr" className="tty-brand" aria-label={t("nav.home")}>
            embrr
          </Link>
          <nav aria-label={t("nav.label")} className="order-last -mx-[1ch] flex w-full flex-wrap sm:order-none sm:mx-0 sm:w-auto">
            {NAV.map((item) => (
              <Link key={item.to} to={item.to} className="tty-nav" activeOptions={{ exact: item.exact }}>{t(item.label)}</Link>
            ))}
          </nav>
          <div className="ms-auto -me-[1ch] flex items-center gap-x-[1ch] sm:me-0">
            <LanguageSelect/>
            <ThemeToggle/>
          </div>
        </div>
      </header>

      <main id="main" className={`${COLUMN} flex-1 pt-5.5 pb-16.5`}>
        {children}
      </main>

      <footer className="border-t border-line text-ink-3">
        <div className={`${COLUMN} flex flex-col gap-x-[2ch] py-2.75 sm:flex-row sm:justify-between`}>
          <p>{t("footer.tagline")}</p>
          <p className="flex gap-x-[2ch]">
            {appConfig.version && <span dir="ltr">embrr {appConfig.version}</span>}
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className="tty-link tty-link-quiet">{t("footer.source")}</a>
          </p>
        </div>
      </footer>

      <Toaster/>
    </div>
  );
}

function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const language = i18n.resolvedLanguage ? currentLanguage() : "en";

  return (
    <label className="tty-select">
      <span className="sr-only">{t("nav.language")}</span>
      <select value={language} onChange={(e) => pickLanguage(e.target.value as LanguageCode)}>
        {LANGUAGES.map((l) => (
          <option key={l.code} value={l.code} lang={l.code}>{l.name}</option>
        ))}
      </select>
    </label>
  );
}

function ThemeToggle() {
  const { t } = useTranslation();
  const theme = useTheme();
  const next = nextTheme(theme);
  const label = t("theme.switch", { current: t(`theme.${theme}`), next: t(`theme.${next}`) });

  return (
    <button type="button" onClick={() => setTheme(next)} className="tty-btn" title={label} aria-label={label}>
      <span>{t(`theme.${theme}`)}</span>
    </button>
  );
}
