import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Check,
  CircleAlert,
  Copy,
  LoaderCircle,
  Lock,
  Monitor,
  Server,
  Unplug,
  X
} from "lucide-react";

import { NEVER } from "@content/about";
import { useCopy } from "@hooks/useCopy";
import { dismissToast, useToasts } from "@utils/toast";
import { classNames } from "@utils/utils";

import { BUTTON_PRIMARY, BUTTON_SECONDARY, ICON_BUTTON, LABEL } from "./styles";

interface MarkProps {
  className?: string;
}

// Mark is the design in one glyph: what is here, the line, and what is there.
export const Mark = ({ className }: MarkProps) => (
  <svg viewBox="0 0 20 20" className={className} aria-hidden="true" focusable="false">
    <rect x="1.5" y="4" width="6" height="12" rx="1.5" className="fill-ink"/>
    <path d="M10 1.5v17" className="stroke-accent" strokeWidth="1.5" strokeLinecap="round"/>
    <rect x="13.25" y="4.75" width="5" height="10.5" rx="1" className="fill-none stroke-ink-3" strokeWidth="1.5"/>
  </svg>
);

interface SpinnerProps {
  className?: string;
}

export const Spinner = ({ className }: SpinnerProps) => (
  <LoaderCircle className={classNames("animate-spin", className ?? "size-4")} aria-hidden="true"/>
);

export type BoundaryState = "idle" | "sending" | "receiving" | "broken";

interface FrameProps {
  // boundary is what happens at the line between the panes: bytes going to the server, bytes
  // coming back, or no connection at all.
  boundary?: BoundaryState;
  // tone is how much there is to see on the server's side: something stored, nothing left, or
  // nothing known.
  tone?: "live" | "empty" | "dim";
  browser: ReactNode;
  server: ReactNode;
}

// Frame is every create and view screen: this browser at the start, the server at the end, and the
// boundary between them. Stacked on a phone, side by side from a tablet up.
export function Frame({ boundary = "idle", tone = "live", browser, server }: FrameProps) {
  const { t } = useTranslation("schematic");

  return (
    <div className="mx-auto grid max-w-5xl rounded-lg border border-line bg-surface md:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <section aria-label={t("pane.browser")} className="min-w-0">
        <PaneHeader icon={<Monitor className="size-3.5" aria-hidden="true"/>} title={t("pane.browser")}/>
        <div className="px-4 pb-6 sm:px-5">{browser}</div>
      </section>
      <section
        aria-label={t("pane.server")}
        className={classNames(
          "schematic-there relative min-w-0 rounded-b-[7px] border-t md:rounded-es-none md:rounded-se-[7px] md:border-t-0 md:border-s",
          boundary === "broken" ? "border-dashed border-danger" : "border-line",
          tone === "empty" && "schematic-there-empty",
          tone === "dim" && "schematic-there-off"
        )}
      >
        <Boundary state={boundary}/>
        <PaneHeader icon={<Server className="size-3.5" aria-hidden="true"/>} title={t("pane.server")} detail={window.location.host}/>
        <div className="px-4 pb-6 sm:px-5">{server}</div>
      </section>
    </div>
  );
}

interface PaneHeaderProps {
  icon: ReactNode;
  title: string;
  detail?: string;
}

const PaneHeader = ({ icon, title, detail }: PaneHeaderProps) => (
  <div className="flex items-center gap-2 px-4 pt-5 pb-4 text-ink-3 sm:px-5">
    {icon}
    <p className={LABEL}>{title}</p>
    {detail && <p className="ms-auto min-w-0 truncate font-mono text-xs" dir="ltr" title={detail}>{detail}</p>}
  </div>
);

interface BoundaryProps {
  state: BoundaryState;
}

// Boundary sits on the server pane's leading edge, which is the line itself. Its chip says what
// the line lets through, and while bytes cross a packet travels over it in their direction.
const Boundary = ({ state }: BoundaryProps) => {
  const { t } = useTranslation("schematic");
  const crossing = state === "sending" || state === "receiving";

  return (
    <>
      <div className="pointer-events-none absolute inset-x-0 top-0 flex justify-center md:inset-x-auto md:start-0 md:w-0">
        <p
          className={classNames(
            "flex h-[22px] shrink-0 -translate-y-1/2 items-center gap-1.5 rounded-full border bg-surface px-2.5 text-[0.6875rem] leading-none font-medium whitespace-nowrap",
            state === "broken" ? "border-danger/50 text-danger" : crossing ? "border-accent/50 text-accent" : "border-line-strong text-ink-2"
          )}
        >
          {state === "idle" && <Lock className="size-3" aria-hidden="true"/>}
          {state === "broken" && <Unplug className="size-3" aria-hidden="true"/>}
          {state === "sending" && (
            <>
              <ArrowDown className="size-3 md:hidden" aria-hidden="true"/>
              <ArrowRight className="hidden size-3 md:block rtl:-scale-x-100" aria-hidden="true"/>
            </>
          )}
          {state === "receiving" && (
            <>
              <ArrowUp className="size-3 md:hidden" aria-hidden="true"/>
              <ArrowLeft className="hidden size-3 md:block rtl:-scale-x-100" aria-hidden="true"/>
            </>
          )}
          {state === "broken" ? t("boundary.broken") : t("boundary.encrypted")}
        </p>
      </div>
      {crossing && (
        <span className="pointer-events-none absolute start-7 top-0 flex size-0 items-center justify-center md:start-0 md:top-[1.8125rem]" aria-hidden="true">
          <span className="relative h-7 w-px shrink-0 bg-accent/35 md:h-px md:w-7">
            <span className={classNames("schematic-packet absolute inset-0 m-auto size-1.5 rounded-full bg-accent", state === "receiving" && "schematic-packet-back")}/>
          </span>
        </span>
      )}
    </>
  );
};

interface RowProps {
  label: string;
  // note is a second line under the row, for what does not fit beside the label.
  note?: string;
  // mono sets the value as data: an id or a count of bytes.
  mono?: boolean;
  struck?: boolean;
  // muted is a row this browser cannot vouch for, because the server has not answered.
  muted?: boolean;
  children?: ReactNode;
}

// Row is one line of a manifest: a thing the server holds and its real value.
export const Row = ({ label, note, mono, struck, muted, children }: RowProps) => (
  <div className="border-b border-line-strong/50 py-2 last:border-b-0">
    <div className="flex items-baseline justify-between gap-4">
      <dt className={classNames("min-w-0", struck ? "text-ink-3 line-through decoration-ink-3/70" : muted ? "text-ink-3" : "text-ink-2")}>{label}</dt>
      <dd className={classNames("shrink-0 text-end whitespace-nowrap tabular-nums", mono ? "font-mono text-[0.8125rem]" : "font-medium", struck || muted ? "text-ink-3" : "text-ink")}>{children}</dd>
    </div>
    {note && <dd className="mt-0.5 text-xs text-ink-3">{note}</dd>}
  </div>
);

// Stored marks a thing the server holds whose value this browser cannot know.
export const Stored = () => <Check className="inline size-4 text-ok" aria-hidden="true"/>;

interface EmptySlotProps {
  children: ReactNode;
}

// EmptySlot stands where a manifest would be when the server holds nothing, or was never asked.
export const EmptySlot = ({ children }: EmptySlotProps) => (
  <p className="rounded-md border border-dashed border-line-strong px-3 py-6 text-center text-[0.8125rem] text-ink-3">{children}</p>
);

// NeverSent lists what stays on this side of the line, whatever happens.
export const NeverSent = () => {
  const { t } = useTranslation("about");

  return (
    <div>
      <h2 className={LABEL}>{t("server.never")}</h2>
      <ul className="mt-2.5 space-y-1.5 text-ink-2">
        {NEVER.map((item) => (
          <li key={item} className="flex items-start gap-2">
            <X className="mt-[3px] size-3.5 shrink-0 text-ink-3" aria-hidden="true"/>
            {t(`server.neverItems.${item}`)}
          </li>
        ))}
      </ul>
    </div>
  );
};

const LINK_RXP = /^(.*)\/s\/([0-9A-Za-z]+)(\?[^#]*)?#(.*)$/;

interface LinkAnatomyProps {
  link: string;
  labelledBy?: string;
}

// LinkAnatomy shows a share link with its parts told apart: the id carries the colour of the
// server's pane, because the server knows it, and the key the accent, because it never leaves.
// The parts are plain inline text, so selecting the block copies the link and nothing else.
export const LinkAnatomy = ({ link, labelledBy }: LinkAnatomyProps) => {
  const { t } = useTranslation("schematic");
  const about = useTranslation("about").t;
  const parts = LINK_RXP.exec(link);

  return (
    <div>
      <p
        dir="ltr"
        aria-labelledby={labelledBy}
        className="rounded-md border border-line-strong bg-schematic-well px-3 py-2.5 font-mono text-[0.8125rem] leading-[1.7rem] break-all text-ink select-all"
      >
        {parts
          ? (
            <>
              <span className="underline decoration-line-strong decoration-1 underline-offset-[5px]">{parts[1]}</span>
              <span className="text-ink-3">/s/</span>
              <span className="rounded-sm bg-surface-2 box-decoration-clone px-0.5 py-0.5 ring-1 ring-line-strong">{parts[2]}</span>
              {parts[3] && <span className="text-ink-2 underline decoration-line-strong decoration-dotted decoration-1 underline-offset-[5px]">{parts[3]}</span>}
              <span className="text-accent">#</span>
              <span className="rounded-sm bg-accent-soft box-decoration-clone px-0.5 py-0.5 text-accent">{parts[4]}</span>
            </>
          )
          : link}
      </p>
      <ul className="mt-2.5 flex flex-wrap gap-x-5 gap-y-1.5 text-xs text-ink-2">
        <LegendItem swatch="h-px w-3 bg-line-strong" name={about("link.parts.server.name")}/>
        <LegendItem swatch="size-2.5 rounded-xs bg-surface-2 ring-1 ring-line-strong" name={about("link.parts.id.name")} note={t("link.idKnown")}/>
        <LegendItem swatch="h-px w-3 border-t border-dotted border-ink-3" name={about("link.parts.lang.name")}/>
        <LegendItem swatch="size-2.5 rounded-xs bg-accent-soft ring-1 ring-accent/50" name={about("link.parts.key.name")} note={t("link.keyStays")}/>
      </ul>
    </div>
  );
};

interface LegendItemProps {
  swatch: string;
  name: string;
  note?: string;
}

const LegendItem = ({ swatch, name, note }: LegendItemProps) => (
  <li className="flex items-center gap-1.5">
    <span className={classNames("shrink-0", swatch)} aria-hidden="true"/>
    <span className="font-medium text-ink">{name}</span>
    {note && <span className="text-ink-3">{note}</span>}
  </li>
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
  const { copied, copy } = useCopy(text, copiedMessage);

  const Icon = copied ? Check : Copy;
  const name = label ?? t("actions.copy");

  if (variant === "icon") {
    return (
      <button type="button" onClick={copy} className={classNames(ICON_BUTTON, className)} title={name}>
        <Icon className={classNames("size-4", copied && "text-ok")} aria-hidden="true"/>
        <span className="sr-only">{name}</span>
      </button>
    );
  }

  return (
    <button type="button" onClick={copy} className={classNames(variant === "primary" ? BUTTON_PRIMARY : BUTTON_SECONDARY, className)}>
      <Icon className={classNames("size-4", copied && variant !== "primary" && "text-ok")} aria-hidden="true"/>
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
  <div className={classNames("flex items-start rounded-md border border-line bg-schematic-well", className)} dir="ltr">
    <pre className="min-w-0 flex-1 overflow-x-auto py-2.5 ps-3 pe-2 font-mono text-[0.8125rem] leading-normal text-ink"><code>{code}</code></pre>
    <CopyButton text={code} variant="icon" className="m-1 sm:m-0.5"/>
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
      "flex gap-2.5 rounded-md border px-3 py-2.5 text-[0.8125rem]",
      tone === "danger" && "border-danger/30 bg-danger-soft text-danger",
      tone === "warning" && "border-schematic-warn-line bg-schematic-warn-soft text-ink",
      tone === "info" && "border-line bg-surface-2 text-ink-2",
      className
    )}
    role={tone === "danger" ? "alert" : undefined}
  >
    {icon && <span className={classNames("mt-0.5 shrink-0", tone === "warning" && "text-schematic-warn")}>{icon}</span>}
    <div className="min-w-0">{children}</div>
  </div>
);

export const Toaster = () => {
  const toasts = useToasts();
  const { t } = useTranslation();

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-4 z-40 flex flex-col items-center gap-2 px-4" role="status" aria-live="polite">
      {toasts.map((item) => (
        <div
          key={item.id}
          className="animate-toast-in pointer-events-auto flex max-w-sm items-center gap-2.5 rounded-md border border-line-strong bg-surface py-1 ps-3 pe-1 text-[0.8125rem] text-ink shadow-lg shadow-black/20"
        >
          {item.type === "success"
            ? <Check className="size-4 shrink-0 text-ok" aria-hidden="true"/>
            : <CircleAlert className="size-4 shrink-0 text-danger" aria-hidden="true"/>}
          <span className="py-1">{item.message}</span>
          <button type="button" onClick={() => dismissToast(item.id)} className="inline-flex size-8 shrink-0 items-center justify-center rounded-sm text-ink-3 hover:bg-surface-2 hover:text-ink cursor-pointer">
            <X className="size-3.5" aria-hidden="true"/>
            <span className="sr-only">{t("actions.dismiss")}</span>
          </button>
        </div>
      ))}
    </div>
  );
};
