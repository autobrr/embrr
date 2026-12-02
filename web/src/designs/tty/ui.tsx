import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { useCopy } from "@hooks/useCopy";
import { dismissToast, useToasts } from "@utils/toast";
import { classNames } from "@utils/utils";

type Glyph = "$" | "#" | ">" | "!" | "×";

const GLYPH_TONE: Record<Glyph, string> = {
  "$": "text-accent",
  "#": "text-ink-3",
  ">": "text-ink-3",
  "!": "text-accent",
  "×": "text-danger",
};

interface LineProps {
  glyph: Glyph;
  // glyphClassName replaces the colour the glyph has by default.
  glyphClassName?: string;
  className?: string;
  children: ReactNode;
}

// Line is a line of the terminal: a glyph that says what kind it is, then the text, which wraps
// beside the glyph and not under it.
export const Line = ({ glyph, glyphClassName, className, children }: LineProps) => (
  <div className={classNames("flex gap-x-[1ch]", className)}>
    <span aria-hidden="true" className={classNames("shrink-0 select-none", glyphClassName ?? GLYPH_TONE[glyph])}>{glyph}</span>
    <div className="min-w-0 flex-1">{children}</div>
  </div>
);

interface WordsProps {
  text: string;
}

// The end of a long word that stays in one piece, so a closing quote is never alone on a line.
const TAIL = 8;

// Words lets a command wrap between its words only, so a flag is never cut at its hyphens. A word
// longer than the line, which a link is, wraps inside itself, but not within its last characters.
const Words = ({ text }: WordsProps) => text.split(/(\s+)/).map((part, index) => {
  if (part.trim() === "") {
    return part;
  }

  return (
    <span key={index} className="inline-block max-w-full">
      {part.length > TAIL * 3 ? <>{part.slice(0, -TAIL)}<span className="whitespace-nowrap">{part.slice(-TAIL)}</span></> : part}
    </span>
  );
});

interface EchoProps {
  command: string;
  // quiet takes the amber off the prompt, for a screen with nothing left to light.
  quiet?: boolean;
}

// Echo is the command a screen stands for. A command reads left to right in every language, and
// the line keeps to the start edge of the page.
export const Echo = ({ command, quiet }: EchoProps) => (
  <div dir="ltr" className="flex gap-x-[1ch] rtl:justify-end">
    <span aria-hidden="true" className={classNames("shrink-0 select-none", quiet ? "text-ink-3" : "text-accent")}>$</span>
    <code className="min-w-0 wrap-anywhere text-ink"><Words text={command}/></code>
  </div>
);

export const Cursor = () => <span aria-hidden="true" className="tty-cursor"/>;

interface CopyKeyProps {
  text: string;
  label?: string;
  copiedMessage?: string;
  primary?: boolean;
  className?: string;
}

export function CopyKey({ text, label, copiedMessage, primary, className }: CopyKeyProps) {
  const { t } = useTranslation();
  const { copied, copy } = useCopy(text, copiedMessage);

  return (
    <button type="button" onClick={copy} className={classNames("tty-btn", primary && "tty-btn-primary", className)}>
      <span>{copied ? t("copy.done") : (label ?? t("actions.copy"))}</span>
    </button>
  );
}

interface CommandProps {
  code: string;
  // copyText is what the copy takes when the line shows less than the whole command.
  copyText?: string;
  // A file's content is not typed at a prompt.
  prompt?: boolean;
  className?: string;
}

// Command is a line to take along: the prompt stays out of the selection and the copy.
export const Command = ({ code, copyText, prompt = true, className }: CommandProps) => (
  <div dir="ltr" className={classNames("flex items-start gap-x-[1ch] bg-surface ps-[1ch]", className)}>
    {prompt && <span aria-hidden="true" className="shrink-0 py-[11px] text-accent select-none">$</span>}
    <pre className="min-w-0 flex-1 py-[11px] wrap-anywhere whitespace-pre-wrap text-ink"><code><Words text={code}/></code></pre>
    <CopyKey text={copyText ?? code} className="shrink-0 pe-[1ch]"/>
  </div>
);

interface SectionProps {
  title: string;
  children: ReactNode;
}

// Section is a section of a manual page: its name at the margin, its text indented under it.
export const Section = ({ title, children }: SectionProps) => (
  <section className="mt-11">
    <h2 className="font-semibold text-ink uppercase [&:lang(ar)]:normal-case">{title}</h2>
    <div className="space-y-2.75 ps-[2ch] text-ink-2 sm:ps-[4ch]">{children}</div>
  </section>
);

export const Toaster = () => {
  const toasts = useToasts();
  const { t } = useTranslation();

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-40" role="status" aria-live="polite">
      {toasts.map((item) => (
        <div
          key={item.id}
          className={classNames(
            "tty-status pointer-events-auto flex items-start justify-center gap-x-[2ch] px-[2ch] text-canvas",
            item.type === "success" ? "bg-ink" : "bg-danger"
          )}
        >
          <p className="py-[11px]">{item.message}</p>
          <button type="button" onClick={() => dismissToast(item.id)} className="tty-btn shrink-0 text-canvas" aria-label={t("actions.dismiss")}>
            <span aria-hidden="true">x</span>
          </button>
        </div>
      ))}
    </div>
  );
};
