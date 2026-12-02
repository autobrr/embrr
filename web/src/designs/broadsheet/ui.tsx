import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Check, Copy, X } from "lucide-react";

import { useCopy } from "@hooks/useCopy";
import { dismissToast, useToasts } from "@utils/toast";
import { classNames } from "@utils/utils";

import { ASIDE, BANNER, COLUMNS, MAIN, QUIET } from "./styles";

type Tone = "accent" | "ink" | "muted" | "danger";

const TONES: Record<Tone, string> = {
  accent: "text-accent",
  ink: "text-ink",
  muted: "text-ink-3",
  danger: "text-danger",
};

interface KickerProps {
  tone?: Tone;
  className?: string;
  children: ReactNode;
}

export const Kicker = ({ tone = "muted", className, children }: KickerProps) => (
  <p className={classNames("broadsheet-kicker", TONES[tone], className)}>{children}</p>
);

interface ScreenProps {
  kicker: ReactNode;
  tone?: Tone;
  title: string;
  // faded sets the headline in grey under a heavy rule: the screen of something that is over.
  faded?: boolean;
  deck?: ReactNode;
  children?: ReactNode;
}

// Screen is the head every screen opens with, across the full measure: kicker, headline, deck.
// What follows is set in columns.
export const Screen = ({ kicker, tone = "accent", title, faded, deck, children }: ScreenProps) => (
  <article>
    <header className={classNames(faded && "border-t-[3px] border-ink pt-6")}>
      <Kicker tone={tone}>{kicker}</Kicker>
      <h1 tabIndex={-1} className={classNames("broadsheet-display mt-3 focus:outline-none", faded ? "text-ink-3" : "text-ink")}>{title}</h1>
      {deck && <div className="broadsheet-deck mt-5 max-w-[52rem] text-ink-2">{deck}</div>}
    </header>
    {children && <div className="mt-10 lg:mt-12">{children}</div>}
  </article>
);

interface ColumnsProps {
  aside?: ReactNode;
  children: ReactNode;
}

export const Columns = ({ aside, children }: ColumnsProps) => (
  <div className={COLUMNS}>
    <div className={MAIN}>{children}</div>
    {aside && <aside className={ASIDE}>{aside}</aside>}
  </div>
);

interface BriefProps {
  first?: boolean;
  className?: string;
  children: ReactNode;
}

// Brief is one item of a sidebar. The first hangs from a heavy rule, the rest from hairlines.
export const Brief = ({ first, className, children }: BriefProps) => (
  <div className={classNames("pt-3 pb-5", first ? "border-t-[3px] border-ink" : "border-t border-line", className)}>{children}</div>
);

interface NoteProps {
  tone?: "accent" | "danger" | "muted";
  role?: "alert";
  className?: string;
  children: ReactNode;
}

const NOTE_RULES = {
  accent: "border-accent",
  danger: "border-danger",
  muted: "border-ink-3",
} as const;

// Note is an editor's note: set in italic off a rule down its leading edge.
export const Note = ({ tone = "accent", role, className, children }: NoteProps) => (
  <p role={role} className={classNames("border-s-[3px] ps-4 broadsheet-small italic", NOTE_RULES[tone], tone === "danger" ? "text-danger" : "text-ink-2", className)}>
    {children}
  </p>
);

interface CopyButtonProps {
  text: string;
  label?: string;
  copiedMessage?: string;
  variant?: "banner" | "quiet";
  className?: string;
}

export function CopyButton({ text, label, copiedMessage, variant = "quiet", className }: CopyButtonProps) {
  const { t } = useTranslation();
  const { copied, copy } = useCopy(text, copiedMessage);
  const Icon = copied ? Check : Copy;
  const words = copied ? t("copy.done") : (label ?? t("actions.copy"));

  if (variant === "banner") {
    return (
      <button type="button" onClick={copy} className={classNames(BANNER, className)}>
        {words}
        <Icon className="size-5" aria-hidden="true"/>
      </button>
    );
  }

  return (
    <button type="button" onClick={copy} className={classNames(QUIET, className)}>
      <Icon className="size-3.5" aria-hidden="true"/>
      {words}
    </button>
  );
}

interface CodeBlockProps {
  code: string;
  className?: string;
}

// CodeBlock is a shell command, which reads left to right in every language. It hangs off a rule
// like a pull quote, and the copy control is always there, since a phone has no hover.
export function CodeBlock({ code, className }: CodeBlockProps) {
  const { t } = useTranslation();
  const { copied, copy } = useCopy(code);
  const Icon = copied ? Check : Copy;

  return (
    <div className={classNames("flex items-start border-s-[3px] border-ink", className)} dir="ltr">
      <pre className="min-w-0 flex-1 overflow-x-auto py-2 ps-4 pe-2 font-mono text-[0.9375rem] leading-[1.6] text-ink"><code>{code}</code></pre>
      <button type="button" onClick={copy} title={t("actions.copy")} className="inline-flex size-10 shrink-0 items-center justify-center text-ink-3 transition-colors hover:text-ink cursor-pointer">
        <Icon className="size-4" aria-hidden="true"/>
        <span className="sr-only">{t("actions.copy")}</span>
      </button>
    </div>
  );
}

export const Toaster = () => {
  const toasts = useToasts();
  const { t } = useTranslation();

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-5 z-40 flex flex-col items-center gap-2 px-5" role="status" aria-live="polite">
      {toasts.map((item) => (
        <div key={item.id} className="animate-toast-in pointer-events-auto flex max-w-md items-center gap-4 bg-ink py-1 ps-5 pe-1 broadsheet-small text-canvas">
          <span className={classNames(item.type === "error" && "italic")}>{item.message}</span>
          <button type="button" onClick={() => dismissToast(item.id)} className="inline-flex size-10 shrink-0 items-center justify-center opacity-70 transition-opacity hover:opacity-100 cursor-pointer">
            <X className="size-4" aria-hidden="true"/>
            <span className="sr-only">{t("actions.dismiss")}</span>
          </button>
        </div>
      ))}
    </div>
  );
};

interface ProgressRuleProps {
  className?: string;
}

// ProgressRule is progress as a rule being drawn: a stroke of ink running along a hairline.
export const ProgressRule = ({ className }: ProgressRuleProps) => (
  <div className={classNames("relative h-[3px] overflow-hidden", className)} aria-hidden="true">
    <div className="absolute inset-x-0 top-px h-px bg-line"/>
    <div className="animate-progress relative h-full w-2/5 bg-ink"/>
  </div>
);
