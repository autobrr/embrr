import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import { Line } from "./ui";

export function NotFound() {
  const { t } = useTranslation();

  return (
    <div className="space-y-5.5">
      <header>
        <Line glyph="×">
          <h1 tabIndex={-1} className="font-semibold text-danger focus:outline-none">{t("notFound.title")}</h1>
        </Line>
        <Line glyph="#" className="text-ink-2">
          <p>{t("notFound.body")}</p>
        </Line>
      </header>
      <Link to="/" className="tty-btn tty-btn-primary">
        <span>{t("notFound.home")}</span>
      </Link>
    </div>
  );
}
