// The class strings of the paper design, kept as strings so a call site shows what it draws.

// SHEET is the sheet a screen is written on. On a phone it runs nearly edge to edge. A sheet folded
// in three, as a letter is sent, is a SHEET_FOLDED with a Crease between its parts.
export const SHEET = "paper-sheet px-5 py-8 sm:px-12 sm:py-12";
export const SHEET_FOLDED = "paper-sheet px-5 py-7 sm:px-12 sm:py-9";

// BESIDE lines text next to a sheet up with the text on it.
export const BESIDE = "px-5 sm:px-12";

// The heading takes the ink of the page, so a screen can write it in another ink with one class.
export const H1 = "text-[1.75rem] leading-[1.2] text-balance focus:outline-none";

export const LEAD = "mt-2 text-pretty text-ink-2 italic";

export const LABEL = "text-base text-ink-2 italic";

export const BUTTON_INK =
  "inline-flex min-h-11 items-center justify-center rounded-[2px] bg-ink px-5 py-1.5 text-center text-surface transition-colors hover:bg-ink/85 active:bg-ink/70 disabled:bg-ink/35 cursor-pointer disabled:cursor-not-allowed";

// LINK is a link in running text, and TEXT_BUTTON the same ink standing alone, tall enough to tap.
export const LINK = "text-accent underline decoration-accent/40 underline-offset-[0.22em] hover:decoration-accent cursor-pointer";

export const TEXT_BUTTON =
  "inline-flex min-h-10 items-center text-accent underline decoration-accent/40 underline-offset-[0.22em] transition-colors hover:decoration-accent active:text-ink disabled:opacity-60 cursor-pointer disabled:cursor-not-allowed";

// NOTE is the secret itself: typewritten, on ruled lines.
export const NOTE = "paper-ruled block font-mono text-[1rem] leading-7 text-ink";

// CODE is what has to be copied exactly: a link, a command, a file name.
export const CODE = "font-mono text-[0.9375rem] leading-[1.6]";
