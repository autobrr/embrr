import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Plus } from "lucide-react";

import { classNames } from "@utils/utils";

import { BUTTON_SECONDARY } from "./styles";

// A page that does not exist has no secret and so no two sides to show: one plain pane.
export function NotFound() {
  const { t } = useTranslation();

  return (
    <div className="mx-auto max-w-xl rounded-lg border border-line bg-surface px-4 py-6 sm:px-5">
      <p className="font-mono text-xs text-ink-3" dir="ltr">404</p>
      <h1 tabIndex={-1} className="mt-1.5 text-xl leading-snug font-semibold text-balance text-ink focus:outline-none">{t("notFound.title")}</h1>
      <p className="mt-2 max-w-prose text-pretty text-ink-2">{t("notFound.body")}</p>
      <div className="mt-5 flex border-t border-line pt-4">
        <Link to="/" className={classNames(BUTTON_SECONDARY, "w-full sm:w-auto")}>
          <Plus className="size-4" aria-hidden="true"/>
          {t("notFound.home")}
        </Link>
      </div>
    </div>
  );
}
