import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Paperclip, X } from "lucide-react";

import { useCopy } from "@hooks/useCopy";
import { dismissToast, useToasts } from "@utils/toast";
import { classNames } from "@utils/utils";

import { BUTTON_INK, CODE, TEXT_BUTTON } from "./styles";

export const Toaster = () => {
  const toasts = useToasts();
  const { t } = useTranslation();

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-5 z-40 flex flex-col items-center gap-2 px-4" role="status" aria-live="polite">
      {toasts.map((item) => (
        <div
          key={item.id}
          className={classNames(
            "animate-toast-in paper-slip pointer-events-auto flex max-w-sm items-center gap-3 border-s-2 bg-surface py-1.5 ps-4 pe-1.5 text-base text-ink",
            item.type === "success" ? "border-ok" : "border-danger"
          )}
        >
          <span>{item.message}</span>
          <button
            type="button"
            onClick={() => dismissToast(item.id)}
            className="inline-flex size-9 shrink-0 items-center justify-center text-ink-3 transition-colors hover:text-ink cursor-pointer"
          >
            <X className="size-4" aria-hidden="true"/>
            <span className="sr-only">{t("actions.dismiss")}</span>
          </button>
        </div>
      ))}
    </div>
  );
};

interface CopyButtonProps {
  text: string;
  label?: string;
  copiedMessage?: string;
  variant?: "ink" | "text";
  className?: string;
}

export function CopyButton({ text, label, copiedMessage, variant = "text", className }: CopyButtonProps) {
  const { t } = useTranslation();
  const { copied, copy } = useCopy(text, copiedMessage);

  return (
    <button type="button" onClick={copy} className={classNames(variant === "ink" ? BUTTON_INK : TEXT_BUTTON, className)}>
      {copied ? t("copy.done") : label ?? t("actions.copy")}
    </button>
  );
}

interface CodeBlockProps {
  code: string;
  className?: string;
}

// CodeBlock is a shell command. Commands read left to right in every language. A long one wraps as
// typed text does: nothing on a sheet scrolls sideways, and Copy takes the command whole.
export const CodeBlock = ({ code, className }: CodeBlockProps) => (
  <div className={classNames("flex items-start gap-3 bg-surface-2 ps-4 pe-3", className)} dir="ltr">
    <pre className={classNames(CODE, "min-w-0 flex-1 py-3 wrap-anywhere whitespace-pre-wrap text-ink")}><code>{code}</code></pre>
    <CopyButton text={code} className="shrink-0 py-1 text-base"/>
  </div>
);

interface SlipProps {
  children: ReactNode;
  className?: string;
}

// Slip is a file held to the sheet with a paperclip.
export const Slip = ({ children, className }: SlipProps) => (
  <div className={classNames("paper-slip relative flex items-center gap-x-4 py-1.5 ps-10 pe-2", className)}>
    <Paperclip className="absolute -top-2.5 start-2.5 size-6 -rotate-12 text-ink-3 rtl:rotate-12" strokeWidth={1.25} aria-hidden="true"/>
    {children}
  </div>
);

// Crease is a fold across a folded sheet, from edge to edge.
export const Crease = () => <div className="paper-crease -mx-5 mt-7 mb-4 sm:-mx-12" aria-hidden="true"/>;
