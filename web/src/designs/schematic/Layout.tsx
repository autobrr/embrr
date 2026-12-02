import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ChevronDown, Languages, Monitor, Moon, Sun } from "lucide-react";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { NAV, REPO_URL } from "@content/site";
import type { LayoutProps } from "@designs/types";
import { nextTheme, setTheme, useTheme } from "@utils/theme";
import { appConfig, skipToContent } from "@utils/utils";

import { ICON_BUTTON } from "./styles";
import { Mark, Toaster } from "./ui";

const TAB =
  "-mb-px flex h-10 items-center border-b-2 border-transparent px-2.5 text-[0.8125rem] font-medium whitespace-nowrap text-ink-2 transition-colors hover:text-ink data-[status=active]:border-accent data-[status=active]:text-ink sm:h-12 cursor-pointer";

export function Layout({ children }: LayoutProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-dvh flex-col">
      <a
        href="#main"
        onClick={skipToContent}
        className="sr-only focus:not-sr-only focus:fixed focus:start-3 focus:top-3 focus:z-50 focus:rounded-md focus:border focus:border-line-strong focus:bg-surface focus:px-3 focus:py-2 focus:shadow-lg"
      >
        {t("nav.skip")}
      </a>
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-4 px-3 sm:px-6">
          <Link to="/" className="flex h-12 items-center gap-2 cursor-pointer" aria-label={t("nav.home")}>
            <Mark className="size-5"/>
            <span className="text-[0.9375rem] font-semibold tracking-tight text-ink" dir="ltr">embrr</span>
          </Link>
          <nav aria-label={t("nav.label")} className="order-last -mx-2.5 flex w-[calc(100%+1.25rem)] overflow-x-auto px-0.5 sm:order-none sm:mx-0 sm:w-auto sm:px-0">
            {NAV.map((item) => (
              <Link key={item.to} to={item.to} className={TAB} activeOptions={{ exact: item.exact }}>{t(item.label)}</Link>
            ))}
          </nav>
          <div className="ms-auto flex items-center gap-0.5">
            <LanguageSelect/>
            <ThemeToggle/>
          </div>
        </div>
      </header>

      <main id="main" className="flex-1 px-3 pt-6 pb-12 sm:px-6 sm:pt-10 sm:pb-16">
        {children}
      </main>

      <footer className="border-t border-line">
        <div className="mx-auto flex max-w-6xl flex-col gap-1.5 px-3 py-4 text-xs text-ink-3 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <p>{t("footer.tagline")}</p>
          <p className="flex items-center gap-3">
            {appConfig.version && <span dir="ltr" className="font-mono">embrr {appConfig.version}</span>}
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className="underline decoration-line-strong underline-offset-[3px] hover:text-ink cursor-pointer">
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
    <label className="relative inline-flex items-center rounded-md text-ink-2 transition-colors focus-within:bg-surface-2 hover:bg-surface-2 hover:text-ink">
      <span className="sr-only">{t("nav.language")}</span>
      <Languages className="pointer-events-none absolute start-2 size-4" aria-hidden="true"/>
      <select
        value={language}
        onChange={(e) => pickLanguage(e.target.value as LanguageCode)}
        className="h-10 appearance-none rounded-md bg-transparent ps-8 pe-6 text-[0.8125rem] font-medium text-inherit sm:h-8 cursor-pointer"
      >
        {LANGUAGES.map((l) => (
          <option key={l.code} value={l.code} lang={l.code} className="bg-surface text-ink">{l.name}</option>
        ))}
      </select>
      <ChevronDown className="pointer-events-none absolute end-1.5 size-3.5" aria-hidden="true"/>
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
    <button type="button" onClick={() => setTheme(next)} className={ICON_BUTTON} title={label}>
      <Icon className="size-4" aria-hidden="true"/>
      <span className="sr-only">{label}</span>
    </button>
  );
}
