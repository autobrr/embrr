import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Compass, Plus } from "lucide-react";

import { StatePanel } from "@components/ui";
import { BUTTON_SECONDARY, CARD } from "@utils/styles";
import { classNames } from "@utils/utils";

export function NotFound() {
  const { t } = useTranslation();

  return (
    <div className="result mx-auto max-w-2xl">
      <div className={classNames(CARD, "px-5 py-8 sm:px-10 sm:py-12")}>
        <StatePanel
          icon={<Compass className="size-6" aria-hidden="true"/>}
          tone="muted"
          title={t("notFound.title")}
          actions={(
            <Link to="/" className={BUTTON_SECONDARY}>
              <Plus className="size-4" aria-hidden="true"/>
              {t("notFound.home")}
            </Link>
          )}
        >
          <p>{t("notFound.body")}</p>
        </StatePanel>
      </div>
    </div>
  );
}
