import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ChevronDown } from "lucide-react";

import { LANGUAGES, currentLanguage, pickLanguage, type LanguageCode } from "@app/i18n";
import { NAV, REPO_URL } from "@content/site";
import type { LayoutProps } from "@designs/types";
import { appConfig, classNames, skipToContent } from "@utils/utils";

import { CONTAINER, TEXT_LINK } from "./styles";
import { Toaster } from "./ui";

const NAV_LINK =
  "burn-label flex flex-auto items-center justify-center px-3 py-3.5 text-center text-ink-2 transition-colors hover:text-ink data-[status=active]:bg-ink data-[status=active]:text-canvas sm:flex-none sm:px-4 cursor-pointer";

export function Layout({ children }: LayoutProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#main" onClick={skipToContent} className="burn-label sr-only focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-50 focus:bg-ink focus:px-4 focus:py-3 focus:text-canvas">
        {t("nav.skip")}
      </a>

      <header className={CONTAINER}>
        <div className="flex flex-wrap items-stretch border-b-2 border-line-strong">
          <Link to="/" className="flex items-center py-4 pe-6 cursor-pointer" aria-label={t("nav.home")}>
            <Wordmark/>
          </Link>
          <nav aria-label={t("nav.label")} className="order-last flex w-full border-t border-line sm:order-none sm:w-auto sm:border-t-0">
            {NAV.map((item) => (
              <Link key={item.to} to={item.to} className={NAV_LINK} activeOptions={{ exact: item.exact }}>{t(item.label)}</Link>
            ))}
          </nav>
          <div className="ms-auto flex items-center">
            <LanguageSelect/>
          </div>
        </div>
      </header>

      <main id="main" className={classNames(CONTAINER, "flex-1 pt-8 pb-20 sm:pt-12 sm:pb-24")}>
        {children}
      </main>

      <footer className={CONTAINER}>
        <div className="flex flex-col gap-x-6 gap-y-1 border-t border-line pt-4 pb-14 text-sm text-ink-3 sm:flex-row sm:items-center sm:justify-between sm:pt-3 sm:pb-4">
          <p>{t("footer.tagline")}</p>
          <p className="flex items-center gap-4 sm:pe-28">
            {appConfig.version && <span dir="ltr" className="font-mono text-xs">embrr {appConfig.version}</span>}
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className={classNames(TEXT_LINK, "inline-flex min-h-10 items-center decoration-1 hover:text-ink hover:decoration-2")}>
              {t("footer.source")}
            </a>
          </p>
        </div>
      </footer>

      <Toaster/>
    </div>
  );
}

// The mark is the ember itself: orange while the page is cold, black while it is live, grey on ash.
const Wordmark = () => (
  <span className="inline-flex items-center gap-2.5" dir="ltr">
    <span className="size-3.5 bg-accent"/>
    <span className="text-[1.75rem] leading-none font-black uppercase [font-stretch:62%]">embrr</span>
  </span>
);

function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const language = i18n.resolvedLanguage ? currentLanguage() : "en";

  return (
    <label className="relative inline-flex items-center text-ink-2 transition-colors hover:text-ink focus-within:text-ink">
      <span className="sr-only">{t("nav.language")}</span>
      <select
        value={language}
        onChange={(e) => pickLanguage(e.target.value as LanguageCode)}
        className="burn-label h-11 appearance-none bg-transparent ps-2 pe-7 text-inherit cursor-pointer"
      >
        {LANGUAGES.map((l) => (
          <option key={l.code} value={l.code} lang={l.code} className="bg-canvas text-ink">{l.name}</option>
        ))}
      </select>
      <ChevronDown className="pointer-events-none absolute end-1.5 size-4" strokeWidth={2.5} aria-hidden="true"/>
    </label>
  );
}
