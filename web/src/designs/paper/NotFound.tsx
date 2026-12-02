import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import { H1, SHEET, TEXT_BUTTON } from "./styles";

export function NotFound() {
  const { t } = useTranslation();

  return (
    <div className={SHEET}>
      <h1 tabIndex={-1} className={H1}>{t("notFound.title")}</h1>
      <p className="mt-3.5 text-pretty text-ink-2">{t("notFound.body")}</p>
      <p className="mt-3.5 text-base">
        <Link to="/" className={TEXT_BUTTON}>{t("notFound.home")}</Link>
      </p>
    </div>
  );
}
