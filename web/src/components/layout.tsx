import type { MouseEvent } from "react";
import { Link, Outlet } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ChevronDown, Languages, Monitor, Moon, Sun } from "lucide-react";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { Wordmark } from "@components/logo";
import { Toaster } from "@components/ui";
import { ICON_BUTTON } from "@utils/styles";
import { setTheme, useTheme, type ThemeChoice } from "@utils/theme";
import { appConfig } from "@utils/utils";

const REPO_URL = "https://github.com/autobrr/embrr";

const NAV_LINK =
  "rounded-lg px-3 py-2 text-sm font-medium text-ink-2 transition hover:bg-surface-2 hover:text-ink cursor-pointer data-[status=active]:text-ink data-[status=active]:bg-surface-2";

// The page has a <base href>, which a bare "#main" resolves against, so following the skip link
// would load the create page. The click moves the focus itself.
const skipToMain = (e: MouseEvent<HTMLAnchorElement>) => {
  e.preventDefault();
  document.getElementById("main")?.focus();
};

export function Layout() {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#main" onClick={skipToMain} className="sr-only focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-50 focus:rounded-lg focus:bg-surface focus:px-4 focus:py-2 focus:text-sm focus:shadow-lg">
        {t("nav.skip")}
      </a>
      <header className="mx-auto flex w-full max-w-5xl flex-wrap items-center gap-x-4 gap-y-2 px-4 pt-4 pb-2 sm:px-6 sm:pt-6">
        <Link to="/" className="-m-1 rounded-lg p-1 cursor-pointer" aria-label={t("nav.home")}>
          <Wordmark/>
        </Link>
        <nav aria-label={t("nav.label")} className="order-last -mx-3 flex w-full gap-1 overflow-x-auto sm:order-none sm:mx-0 sm:ms-4 sm:w-auto">
          <Link to="/" className={NAV_LINK} activeOptions={{ exact: true }}>{t("nav.create")}</Link>
          <Link to="/how-it-works" className={NAV_LINK}>{t("nav.howItWorks")}</Link>
          <Link to="/cli" className={NAV_LINK}>{t("nav.cli")}</Link>
        </nav>
        <div className="ms-auto flex items-center gap-1">
          <LanguageSelect/>
          <ThemeToggle/>
        </div>
      </header>

      <main id="main" tabIndex={-1} className="flex-1 px-4 pt-6 pb-16 focus:outline-none sm:px-6 sm:pt-10">
        <Outlet/>
      </main>

      <footer className="mx-auto w-full max-w-5xl px-4 pb-8 sm:px-6">
        <div className="flex flex-col gap-2 border-t border-line pt-6 text-sm text-ink-3 sm:flex-row sm:items-center sm:justify-between">
          <p>{t("footer.tagline")}</p>
          <p className="flex items-center gap-3">
            {appConfig.version && <span dir="ltr" className="font-mono text-xs">embrr {appConfig.version}</span>}
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className="underline decoration-line-strong underline-offset-4 hover:text-ink hover:decoration-ink-3 cursor-pointer">
              {t("footer.source")}
            </a>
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
    <label className="relative inline-flex items-center rounded-lg text-ink-2 transition hover:bg-surface-2 hover:text-ink focus-within:bg-surface-2">
      <span className="sr-only">{t("nav.language")}</span>
      <Languages className="pointer-events-none absolute start-2.5 size-4" aria-hidden="true"/>
      <select
        value={language}
        onChange={(e) => pickLanguage(e.target.value as LanguageCode)}
        className="h-9 appearance-none rounded-lg bg-transparent ps-8 pe-7 text-sm font-medium text-inherit outline-offset-2 cursor-pointer"
      >
        {LANGUAGES.map((l) => (
          <option key={l.code} value={l.code} lang={l.code} className="bg-surface text-ink">{l.name}</option>
        ))}
      </select>
      <ChevronDown className="pointer-events-none absolute end-2 size-3.5" aria-hidden="true"/>
    </label>
  );
}

const THEME_ORDER: ThemeChoice[] = ["system", "light", "dark"];

const THEME_ICONS = { system: Monitor, light: Sun, dark: Moon } as const;

function ThemeToggle() {
  const { t } = useTranslation();
  const theme = useTheme();
  const next = THEME_ORDER[(THEME_ORDER.indexOf(theme) + 1) % THEME_ORDER.length];
  const Icon = THEME_ICONS[theme];
  const label = t("theme.switch", { current: t(`theme.${theme}`), next: t(`theme.${next}`) });

  return (
    <button type="button" onClick={() => setTheme(next)} className={ICON_BUTTON} title={label}>
      <Icon className="size-4" aria-hidden="true"/>
      <span className="sr-only">{label}</span>
    </button>
  );
}
