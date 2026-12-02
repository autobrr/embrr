import { useState } from "react";
import { useTranslation } from "react-i18next";

import { copyText } from "@utils/clipboard";
import { toast } from "@utils/toast";

const COPIED_MS = 1800;

// useCopy copies text and says so in a toast. copied stays true for a moment, for a button that
// shows it.
export const useCopy = (text: string, copiedMessage?: string) => {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);

  const copy = async () => {
    if (await copyText(text)) {
      setCopied(true);
      toast(copiedMessage ?? t("copy.copied"));
      setTimeout(() => setCopied(false), COPIED_MS);
    } else {
      toast(t("copy.failed"), "error");
    }
  };

  return { copied, copy };
};
