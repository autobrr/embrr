import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { NAV, REPO_URL } from "@content/site";
import type { LayoutProps } from "@designs/types";
import { nextTheme, setTheme, useTheme } from "@utils/theme";
import { appConfig, classNames, skipToContent } from "@utils/utils";

import { Toaster } from "./ui";

const NAV_LINK =
  "inline-flex min-h-10 items-center text-ink-2 decoration-1 underline-offset-[0.3em] transition-colors hover:text-ink data-[status=active]:text-ink data-[status=active]:underline cursor-pointer";

// A control that reads as a word. The dotted line under it says the word can be changed.
const WORD_CONTROL = "paper-word min-h-10 text-ink-2 transition-colors hover:text-ink cursor-pointer";

// The desk holds one sheet and nearly nothing else: a line above it and a line below.
export function Layout({ children }: LayoutProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-dvh flex-col px-2 sm:px-6">
      <a href="#main" onClick={skipToContent} className="sr-only focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-50 focus:bg-surface focus:px-4 focus:py-2 focus:text-base focus:text-ink focus:shadow-lg">
        {t("nav.skip")}
      </a>
      <header className="mx-auto flex w-full max-w-[38rem] flex-wrap items-center gap-x-6 px-3 pt-3 pb-3 text-base sm:px-0 sm:pt-8 sm:pb-6">
        <Link to="/" aria-label={t("nav.home")} dir="ltr" className="inline-flex min-h-10 items-center text-[1.1875rem] text-ink italic cursor-pointer">
          embrr
        </Link>
        <nav aria-label={t("nav.label")} className="order-last flex w-full flex-wrap gap-x-6 sm:order-none sm:w-auto">
          {NAV.map((item) => (
            <Link key={item.to} to={item.to} className={NAV_LINK} activeOptions={{ exact: item.exact }}>{t(item.label)}</Link>
          ))}
        </nav>
        <div className="ms-auto flex items-center gap-x-5">
          <LanguageSelect/>
          <ThemeToggle/>
        </div>
      </header>

      <main id="main" className="mx-auto w-full max-w-[38rem] flex-1 pb-14">
        {children}
      </main>

      <footer className="mx-auto flex w-full max-w-[38rem] flex-wrap items-center justify-center gap-x-6 px-3 pb-12 text-center text-base text-ink-3 sm:px-0 sm:pb-10">
        <span>{t("footer.tagline")}</span>
        {appConfig.version && <span dir="ltr">embrr {appConfig.version}</span>}
        <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-10 items-center underline decoration-line-strong underline-offset-[0.22em] transition-colors hover:text-ink hover:decoration-ink-3 cursor-pointer">
          {t("footer.source")}
        </a>
      </footer>

      <Toaster/>
    </div>
  );
}

function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const language = i18n.resolvedLanguage ? currentLanguage() : "en";

  return (
    <label>
      <span className="sr-only">{t("nav.language")}</span>
      <select
        value={language}
        onChange={(e) => pickLanguage(e.target.value as LanguageCode)}
        className={classNames(WORD_CONTROL, "appearance-none rounded-none")}
      >
        {LANGUAGES.map((l) => (
          <option key={l.code} value={l.code} lang={l.code} className="bg-surface text-ink">{l.name}</option>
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
    <button type="button" onClick={() => setTheme(next)} className={WORD_CONTROL} title={label} aria-label={label}>
      {t(`theme.${theme}`)}
    </button>
  );
}
