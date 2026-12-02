// The house strings of this design. Rules and ink, no radius.

export const CONTAINER = "mx-auto w-full max-w-[72rem] px-5 sm:px-8";

// COLUMNS is the page grid: a story in eight columns and a sidebar in four.
export const COLUMNS = "lg:grid lg:grid-cols-12 lg:gap-x-10";
export const MAIN = "min-w-0 lg:col-span-8";
export const ASIDE = "mt-10 min-w-0 lg:col-span-4 lg:mt-0";

// A block is a solid bar of ink that turns vermilion under the pointer.
const BLOCK_INK =
  "inline-flex items-center gap-3 bg-ink font-serif leading-tight font-medium text-canvas transition-colors hover:bg-accent hover:text-accent-ink active:bg-accent-strong disabled:bg-line disabled:text-ink-3 cursor-pointer disabled:cursor-not-allowed";

const BLOCK_OUTLINE =
  "inline-flex items-center gap-3 border border-ink font-serif leading-tight font-medium text-ink transition-colors hover:bg-ink hover:text-canvas disabled:border-line disabled:text-ink-3 cursor-pointer disabled:cursor-not-allowed";

export const BLOCK = `${BLOCK_INK} min-h-12 justify-center px-6 py-3 text-[1.0625rem]`;
export const OUTLINE = `${BLOCK_OUTLINE} min-h-12 justify-center px-6 py-[calc(0.75rem-1px)] text-[1.0625rem]`;

// BANNER is the one action of a screen: the full measure of its column, label at the start and its
// mark at the end, like a headline with a page number.
export const BANNER = `${BLOCK_INK} min-h-16 w-full justify-between px-6 py-4 text-[1.375rem]`;
export const BANNER_OUTLINE = `${BLOCK_OUTLINE} min-h-16 justify-center px-6 py-[calc(1rem-1px)] text-[1.375rem]`;

export const LINK =
  "text-ink underline decoration-ink-3 decoration-1 underline-offset-4 transition-colors hover:decoration-ink hover:decoration-2 cursor-pointer";

// QUIET is a control in the margins: the kicker face, grey until touched.
export const QUIET =
  "broadsheet-kicker inline-flex min-h-10 items-center gap-2 text-ink-3 transition-colors hover:text-ink cursor-pointer";
