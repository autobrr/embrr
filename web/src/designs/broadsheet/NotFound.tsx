import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ArrowRight } from "lucide-react";

import { classNames } from "@utils/utils";

import { OUTLINE } from "./styles";
import { Screen } from "./ui";

export function NotFound() {
  const { t } = useTranslation();

  return (
    <Screen kicker={<span dir="ltr">404</span>} tone="muted" faded title={t("notFound.title")} deck={<p>{t("notFound.body")}</p>}>
      <Link to="/" className={classNames(OUTLINE, "w-full sm:w-auto sm:min-w-56")}>
        {t("notFound.home")}
        <ArrowRight className="size-4 rtl:-scale-x-100" aria-hidden="true"/>
      </Link>
    </Screen>
  );
}
