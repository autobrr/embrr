// The house button strings. A <Button> component would hide what a button looks like at the call site.
// A class that starts with "ember-" and has no rule in ember.css is a hook for variants.css.

export const BUTTON_PRIMARY =
  "ember-button inline-flex items-center justify-center gap-2 rounded-xl bg-accent-strong px-5 py-3 text-sm font-semibold text-accent-ink shadow-sm shadow-black/10 transition hover:brightness-110 active:brightness-95 disabled:opacity-60 disabled:hover:brightness-100 cursor-pointer disabled:cursor-not-allowed";

export const BUTTON_SECONDARY =
  "inline-flex items-center justify-center gap-2 rounded-xl border border-line-strong bg-surface px-4 py-2.5 text-sm font-medium text-ink transition hover:bg-surface-2 disabled:opacity-60 cursor-pointer disabled:cursor-not-allowed";

export const BUTTON_GHOST =
  "inline-flex items-center justify-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-ink-2 transition hover:bg-surface-2 hover:text-ink cursor-pointer disabled:cursor-not-allowed";

export const ICON_BUTTON =
  "inline-flex size-9 items-center justify-center rounded-lg text-ink-2 transition hover:bg-surface-2 hover:text-ink cursor-pointer";

export const CARD = "ember-card rounded-2xl border border-line bg-surface shadow-sm shadow-black/[0.03]";

export const LINK = "font-medium text-accent underline decoration-accent/30 underline-offset-4 hover:decoration-accent cursor-pointer";
