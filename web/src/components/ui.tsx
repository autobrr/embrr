import { useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Check, CircleAlert, Copy, LoaderCircle, X } from "lucide-react";

import { copyText } from "@utils/clipboard";
import { BUTTON_PRIMARY, BUTTON_SECONDARY, ICON_BUTTON } from "@utils/styles";
import { dismissToast, toast, useToasts } from "@utils/toast";
import { classNames } from "@utils/utils";

export const Toaster = () => {
  const toasts = useToasts();
  const { t } = useTranslation();

  return (
    <div
      className="pointer-events-none fixed inset-x-0 bottom-4 z-50 flex flex-col items-center gap-2 px-4 sm:bottom-6"
      role="status"
      aria-live="polite"
    >
      {toasts.map((item) => (
        <div
          key={item.id}
          className="animate-toast-in pointer-events-auto flex max-w-sm items-center gap-3 rounded-xl border border-line-strong bg-surface py-2.5 ps-3.5 pe-1.5 text-sm text-ink shadow-lg shadow-black/15"
        >
          {item.type === "success"
            ? <Check className="size-4 shrink-0 text-ok" aria-hidden="true"/>
            : <CircleAlert className="size-4 shrink-0 text-danger" aria-hidden="true"/>}
          <span>{item.message}</span>
          <button type="button" onClick={() => dismissToast(item.id)} className="rounded-md p-1 text-ink-3 hover:bg-surface-2 hover:text-ink cursor-pointer">
            <X className="size-3.5" aria-hidden="true"/>
            <span className="sr-only">{t("actions.dismiss")}</span>
          </button>
        </div>
      ))}
    </div>
  );
};

interface SpinnerProps {
  className?: string;
}

export const Spinner = ({ className }: SpinnerProps) => (
  <LoaderCircle className={classNames("animate-spin", className ?? "size-4")} aria-hidden="true"/>
);

interface CopyButtonProps {
  text: string;
  label?: string;
  copiedMessage?: string;
  variant?: "primary" | "secondary" | "icon";
  className?: string;
}

export function CopyButton({ text, label, copiedMessage, variant = "secondary", className }: CopyButtonProps) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);

  const copy = async () => {
    if (await copyText(text)) {
      setCopied(true);
      toast(copiedMessage ?? t("copy.copied"));
      setTimeout(() => setCopied(false), 1800);
    } else {
      toast(t("copy.failed"), "error");
    }
  };

  const Icon = copied ? Check : Copy;
  const text_ = label ?? t("actions.copy");

  if (variant === "icon") {
    return (
      <button type="button" onClick={copy} className={classNames(ICON_BUTTON, className)} title={text_}>
        <Icon className={classNames("size-4", copied && "text-ok")} aria-hidden="true"/>
        <span className="sr-only">{text_}</span>
      </button>
    );
  }

  return (
    <button type="button" onClick={copy} className={classNames(variant === "primary" ? BUTTON_PRIMARY : BUTTON_SECONDARY, className)}>
      <Icon className={classNames("size-4", copied && variant !== "primary" && "text-ok")} aria-hidden="true"/>
      {copied ? t("copy.done") : text_}
    </button>
  );
}

interface CodeBlockProps {
  code: string;
  className?: string;
}

// CodeBlock is a shell command. Commands read left to right in every language.
export const CodeBlock = ({ code, className }: CodeBlockProps) => (
  <div className={classNames("flex items-start rounded-xl border border-line bg-surface-2", className)} dir="ltr">
    <pre className="min-w-0 flex-1 overflow-x-auto py-3 ps-4 pe-2 font-mono text-[13px] leading-relaxed text-ink"><code>{code}</code></pre>
    <CopyButton text={code} variant="icon" className="m-1.5 shrink-0"/>
  </div>
);

interface NoticeProps {
  tone?: "info" | "warning" | "danger";
  icon?: ReactNode;
  children: ReactNode;
  className?: string;
}

export const Notice = ({ tone = "info", icon, children, className }: NoticeProps) => (
  <div
    className={classNames(
      "flex gap-3 rounded-xl px-4 py-3 text-sm leading-relaxed",
      tone === "danger" && "bg-danger-soft text-danger",
      tone === "warning" && "bg-ember-soft text-ink",
      tone === "info" && "bg-surface-2 text-ink-2",
      className
    )}
    role={tone === "danger" ? "alert" : undefined}
  >
    {icon && <span className="mt-0.5 shrink-0">{icon}</span>}
    <div className="min-w-0">{children}</div>
  </div>
);

interface StatePanelProps {
  icon: ReactNode;
  title: string;
  children?: ReactNode;
  actions?: ReactNode;
  tone?: "ember" | "muted" | "danger";
}

// StatePanel is a screen of one state: an icon, a heading, a few lines and what to do next.
export const StatePanel = ({ icon, title, children, actions, tone = "ember" }: StatePanelProps) => (
  <div className="flex flex-col items-center px-2 py-4 text-center">
    <div
      className={classNames(
        "mb-5 flex size-14 items-center justify-center rounded-2xl",
        tone === "ember" && "state-icon bg-ember-soft text-ember",
        tone === "muted" && "bg-surface-2 text-ink-3",
        tone === "danger" && "bg-danger-soft text-danger"
      )}
    >
      {icon}
    </div>
    <h1 tabIndex={-1} className="text-balance text-2xl font-semibold tracking-tight text-ink focus:outline-none">{title}</h1>
    {children && <div className="mt-3 max-w-md space-y-3 text-pretty text-[15px] leading-relaxed text-ink-2">{children}</div>}
    {actions && <div className="mt-7 flex w-full flex-col items-center justify-center gap-3 sm:flex-row">{actions}</div>}
  </div>
);
