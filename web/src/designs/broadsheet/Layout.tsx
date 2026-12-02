import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ChevronDown, Monitor, Moon, Sun } from "lucide-react";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { NAV, REPO_URL } from "@content/site";
import type { LayoutProps } from "@designs/types";
import { nextTheme, setTheme, useTheme } from "@utils/theme";
import { appConfig, classNames, skipToContent } from "@utils/utils";

import { CONTAINER, LINK, QUIET } from "./styles";
import { Toaster } from "./ui";

// The section a reader is in carries a heavy rule that sits on the hairline above the row.
const NAV_LINK =
  "broadsheet-kicker -mt-px inline-flex min-h-11 items-center border-t-[3px] border-transparent text-ink-3 transition-colors hover:text-ink cursor-pointer data-[status=active]:border-ink data-[status=active]:text-ink max-[359px]:tracking-[0.08em]";

export function Layout({ children }: LayoutProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#main" onClick={skipToContent} className="broadsheet-kicker sr-only focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-50 focus:bg-ink focus:px-4 focus:py-3 focus:text-canvas">
        {t("nav.skip")}
      </a>

      <header className={CONTAINER}>
        <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-x-3 border-t-[3px] border-ink py-3">
          <div className="flex justify-start">
            <LanguageSelect/>
          </div>
          <Link to="/" aria-label={t("nav.home")} dir="ltr" className="broadsheet-head text-ink italic cursor-pointer sm:text-[2.75rem] sm:leading-none">
            embrr
          </Link>
          <div className="flex justify-end">
            <ThemeToggle/>
          </div>
        </div>
        <nav aria-label={t("nav.label")} className="broadsheet-double-rule flex flex-wrap justify-center gap-x-4 border-t border-t-line min-[360px]:gap-x-6 sm:gap-x-10">
          {NAV.map((item) => (
            <Link key={item.to} to={item.to} className={NAV_LINK} activeOptions={{ exact: item.exact }}>{t(item.label)}</Link>
          ))}
        </nav>
      </header>

      <main id="main" className={classNames(CONTAINER, "flex-1 pt-8 pb-24 sm:pt-10")}>
        {children}
      </main>

      <footer className={classNames(CONTAINER, "pb-10")}>
        <div className="flex flex-col gap-x-8 gap-y-2 border-t border-line pt-4 broadsheet-small text-ink-3 sm:flex-row sm:items-baseline sm:justify-between">
          <p className="text-ink-2 italic">{t("footer.tagline")}</p>
          <p className="flex items-baseline gap-5">
            {appConfig.version && <span dir="ltr" className="font-mono text-[0.8125rem]">embrr {appConfig.version}</span>}
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className={LINK}>{t("footer.source")}</a>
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
    <label className={classNames(QUIET, "relative focus-within:text-ink")}>
      <span className="sr-only">{t("nav.language")}</span>
      <select
        value={language}
        onChange={(e) => pickLanguage(e.target.value as LanguageCode)}
        className="h-10 appearance-none bg-transparent pe-5 [font:inherit] tracking-[inherit] text-inherit uppercase outline-offset-4 cursor-pointer"
      >
        {LANGUAGES.map((l) => (
          <option key={l.code} value={l.code} lang={l.code} className="bg-canvas text-ink normal-case">{l.name}</option>
        ))}
      </select>
      <ChevronDown className="pointer-events-none absolute end-0 size-3.5" aria-hidden="true"/>
    </label>
  );
}

const THEME_ICONS = { system: Monitor, light: Sun, dark: Moon } as const;

function ThemeToggle() {
  const { t } = useTranslation();
  const theme = useTheme();
  const next = nextTheme(theme);
  const Icon = THEME_ICONS[theme];
  const label = t("theme.switch", { current: t(`theme.${theme}`), next: t(`theme.${next}`) });

  return (
    <button type="button" onClick={() => setTheme(next)} title={label} className={classNames(QUIET, "ps-2")}>
      <span className="hidden sm:inline" aria-hidden="true">{t(`theme.${theme}`)}</span>
      <Icon className="size-4" aria-hidden="true"/>
      <span className="sr-only">{label}</span>
    </button>
  );
}
