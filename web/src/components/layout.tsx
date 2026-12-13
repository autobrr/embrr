import type { MouseEvent } from "react";
import { Link, Outlet, useMatch } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowUpRight, Globe, Monitor, Moon, SquareTerminal, Sun } from "lucide-react";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { Wordmark } from "@components/logo";
import { Toaster } from "@components/ui";
import { Afterglow } from "@components/afterglow";
import { setTheme, useTheme, type ThemeChoice } from "@utils/theme";
import { appConfig } from "@utils/utils";

const REPO_URL = "https://github.com/autobrr/embrr";

// The page has a <base href>, which a bare "#main" resolves against, so following the skip link
// would load the create page. The click moves the focus itself.
const skipToMain = (e: MouseEvent<HTMLAnchorElement>) => {
  e.preventDefault();
  document.getElementById("main")?.focus();
};

export function Layout() {
  const { t } = useTranslation();
  const home = useMatch({ from: "/", shouldThrow: false });
  const viewing = useMatch({ from: "/s/$id", shouldThrow: false });

  return (
    <div className="site flex min-h-dvh flex-col">
      {(home || viewing) && <Afterglow/>}
      <a href="#main" onClick={skipToMain} className="sr-only focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-50 focus:rounded-lg focus:bg-surface focus:px-4 focus:py-2 focus:text-sm focus:shadow-lg">
        {t("nav.skip")}
      </a>
      <header className="masthead frame">
        <Link to="/" className="me-auto flex rounded-lg cursor-pointer" aria-label={t("nav.home")}>
          <Wordmark/>
        </Link>
        <nav aria-label={t("nav.label")}>
          {!home && <Link to="/">{t("nav.create")}</Link>}
          <Link to="/how-it-works">{t("nav.howItWorks")}</Link>
          <Link to="/cli"><SquareTerminal className="size-4" aria-hidden="true"/>{t("nav.cli")}</Link>
        </nav>
        <div className="preferences">
          <LanguageSelect/>
          <ThemeSelect/>
        </div>
      </header>

      <main id="main" tabIndex={-1} className="frame flex-1 focus:outline-none">
        <Outlet/>
      </main>

      <footer className="frame flex flex-wrap items-center justify-between gap-2 text-sm text-ink-3">
        <span dir="ltr" className="font-medium">embrr {appConfig.version}</span>
        <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className="inline-flex items-center gap-1.5 hover:text-ink cursor-pointer">
          {t("footer.source")}
          <ArrowUpRight className="size-[18px]" aria-hidden="true"/>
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
    <label className="select-overlay language-select">
      <Globe className="size-[17px]" aria-hidden="true"/>
      <span>{language.toUpperCase()}</span>
      <select aria-label={t("nav.language")} value={language} onChange={(e) => pickLanguage(e.target.value as LanguageCode)}>
        {LANGUAGES.map((l) => <option key={l.code} value={l.code} lang={l.code}>{l.name}</option>)}
      </select>
    </label>
  );
}

const THEME_ICONS = { dark: Moon, light: Sun, system: Monitor } as const;
const THEMES: ThemeChoice[] = ["dark", "light", "system"];

function ThemeSelect() {
  const { t } = useTranslation();
  const theme = useTheme();
  const Icon = THEME_ICONS[theme];

  return (
    <label className="select-overlay theme-select" title={t("theme.label")}>
      <Icon className="size-[18px]" aria-hidden="true"/>
      <select aria-label={t("theme.label")} value={theme} onChange={(e) => setTheme(e.target.value as ThemeChoice)}>
        {THEMES.map((name) => <option key={name} value={name}>{t(`theme.${name}`)}</option>)}
      </select>
    </label>
  );
}
