import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight } from "lucide-react";

import { classNames } from "@utils/utils";

import { BLOCK_SOLID } from "./styles";

export function NotFound() {
  const { t } = useTranslation();

  return (
    <div data-heat="cold">
      <h1 tabIndex={-1} className="burn-poster focus:outline-none">{t("notFound.title")}</h1>
      <p className="mt-6 max-w-[56ch] text-lg text-pretty text-ink-2 sm:mt-8">{t("notFound.body")}</p>
      <div className="mt-10 flex">
        <Link to="/" className={classNames(BLOCK_SOLID, "burn-head min-h-[4.5rem] px-8 py-3")}>
          {t("notFound.home")}
          <ArrowRight className="size-7 shrink-0 rtl:-scale-x-100" strokeWidth={3} aria-hidden="true"/>
        </Link>
      </div>
    </div>
  );
}
