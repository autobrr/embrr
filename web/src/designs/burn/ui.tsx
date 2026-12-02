import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Check, Copy, TriangleAlert, X } from "lucide-react";

import { useCopy } from "@hooks/useCopy";
import { dismissToast, useToasts } from "@utils/toast";
import { classNames, formatDuration, formatRelative } from "@utils/utils";

import { BLOCK_OUTLINE, BLOCK_SOLID } from "./styles";
import { useNow } from "./useNow";

export const Toaster = () => {
  const toasts = useToasts();
  const { t } = useTranslation();

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-4 z-50 flex flex-col items-center gap-2 px-4 sm:bottom-6" role="status" aria-live="polite">
      {toasts.map((item) => (
        <div key={item.id} className="animate-toast-in pointer-events-auto flex max-w-md items-center gap-3 bg-ink py-1.5 ps-4 pe-1.5 text-canvas">
          {item.type === "success"
            ? <Check className="size-4 shrink-0" strokeWidth={3} aria-hidden="true"/>
            : <TriangleAlert className="size-4 shrink-0" strokeWidth={2.5} aria-hidden="true"/>}
          <span className="burn-label py-1.5">{item.message}</span>
          <button type="button" onClick={() => dismissToast(item.id)} className="inline-flex size-8 shrink-0 items-center justify-center hover:bg-canvas hover:text-ink focus-visible:outline-canvas cursor-pointer">
            <X className="size-4" strokeWidth={2.5} aria-hidden="true"/>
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
  variant?: "solid" | "outline" | "icon";
  className?: string;
}

export function CopyButton({ text, label, copiedMessage, variant = "outline", className }: CopyButtonProps) {
  const { t } = useTranslation();
  const { copied, copy } = useCopy(text, copiedMessage);

  const Icon = copied ? Check : Copy;
  const name = label ?? t("actions.copy");

  if (variant === "icon") {
    return (
      <button type="button" onClick={copy} title={name} className={classNames("inline-flex size-10 items-center justify-center text-ink-2 hover:bg-ink hover:text-canvas cursor-pointer", className)}>
        <Icon className="size-4" strokeWidth={2.5} aria-hidden="true"/>
        <span className="sr-only">{name}</span>
      </button>
    );
  }

  return (
    <button type="button" onClick={copy} className={classNames(variant === "solid" ? BLOCK_SOLID : BLOCK_OUTLINE, className)}>
      <Icon className="size-[0.8em] shrink-0" strokeWidth={3} aria-hidden="true"/>
      {copied ? t("copy.done") : name}
    </button>
  );
}

interface CodeBlockProps {
  code: string;
  className?: string;
}

// CodeBlock is a shell command. Commands read left to right in every language.
export const CodeBlock = ({ code, className }: CodeBlockProps) => (
  <div className={classNames("flex items-start border-s-2 border-ink bg-surface", className)} dir="ltr">
    <pre className="min-w-0 flex-1 overflow-x-auto py-3 ps-4 pe-2 font-mono text-[0.8125rem] leading-relaxed text-ink"><code>{code}</code></pre>
    <CopyButton text={code} variant="icon" className="shrink-0"/>
  </div>
);

interface NoteProps {
  children: ReactNode;
  className?: string;
}

// Note is a line the reader should not miss, held by a heavy rule at its start edge.
export const Note = ({ children, className }: NoteProps) => (
  <p className={classNames("max-w-[62ch] border-s-4 border-line-strong ps-5 text-pretty", className)}>{children}</p>
);

interface CountdownProps {
  until: Date;
  className?: string;
}

// Countdown is the fuse: the time left before the secret expires, to the second. It counts whole
// days in words and the rest on a clock, and a screen reader gets the rounded wording instead of
// every tick.
export function Countdown({ until, className }: CountdownProps) {
  const { i18n } = useTranslation();
  const now = useNow(1000);
  const left = Math.max(0, Math.floor((until.getTime() - now) / 1000));
  const days = Math.floor(left / 86400);
  const clock = [Math.floor((left % 86400) / 3600), Math.floor((left % 3600) / 60), left % 60]
    .map((n) => String(n).padStart(2, "0"))
    .join(":");

  return (
    <p role="timer" aria-label={formatRelative(until, i18n.language)} className={classNames("flex flex-wrap items-baseline gap-x-4 gap-y-2", className)}>
      {days > 0 && <span className="burn-head">{formatDuration(days * 86400, i18n.language)}</span>}
      <span dir="ltr" className="font-mono text-[clamp(2.75rem,7.5vw,5rem)] leading-none font-semibold tracking-tight tabular-nums">{clock}</span>
    </p>
  );
}

interface FuseProps {
  burning?: boolean;
}

// Fuse is the line across the top of an ash screen. It burns out once when a secret has just been
// read, and is already grey on a secret that was gone before the page opened.
export const Fuse = ({ burning }: FuseProps) => (
  <div className="fixed inset-x-0 top-0 z-30 h-1 bg-line-strong" aria-hidden="true">
    {burning && <div className="burn-fuse h-full origin-right bg-burn-ember rtl:origin-left"/>}
  </div>
);
