// The class strings the screens share. A <Button> component would hide what a button looks like at
// the call site.

// Letter spacing pulls joined Arabic letters apart, so it is dropped in a right to left language.
export const LABEL = "text-[0.6875rem] leading-4 font-semibold tracking-[0.06em] text-ink-3 uppercase rtl:tracking-normal";

export const FIELD_LABEL = "text-[0.8125rem] font-medium text-ink";

// A busy button keeps its full colour: it is disabled, but its label is the progress report.
export const BUTTON_PRIMARY =
  "inline-flex h-10 items-center justify-center gap-2 rounded-md bg-accent-strong px-4 text-sm font-medium whitespace-nowrap text-accent-ink transition-colors hover:bg-schematic-accent-hover active:bg-schematic-accent-hover disabled:hover:bg-accent-strong disabled:not-aria-busy:opacity-50 sm:h-9 cursor-pointer disabled:cursor-not-allowed aria-busy:cursor-progress";

export const BUTTON_SECONDARY =
  "inline-flex h-10 items-center justify-center gap-2 rounded-md border border-line-strong bg-surface px-3.5 text-sm font-medium whitespace-nowrap text-ink transition-colors hover:bg-surface-2 active:bg-surface-2 disabled:opacity-50 sm:h-9 cursor-pointer disabled:cursor-not-allowed";

export const BUTTON_GHOST =
  "inline-flex h-10 items-center justify-center gap-2 rounded-md px-3 text-sm font-medium whitespace-nowrap text-ink-2 transition-colors hover:bg-surface-2 hover:text-ink sm:h-9 cursor-pointer";

export const ICON_BUTTON =
  "inline-flex size-10 shrink-0 items-center justify-center rounded-md text-ink-2 transition-colors hover:bg-surface-2 hover:text-ink sm:size-8 cursor-pointer disabled:cursor-not-allowed";

export const LINK = "font-medium text-accent underline decoration-accent/40 underline-offset-[3px] hover:decoration-accent cursor-pointer";
