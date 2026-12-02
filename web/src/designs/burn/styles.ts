// The block is this design's button: a square slab with a condensed label. Height, padding and
// label size are set where it is used, so a call site shows how loud the block is.

const BLOCK = "inline-flex items-center justify-center gap-3 text-center transition-[background-color,color,box-shadow] duration-150 cursor-pointer disabled:cursor-not-allowed";

// The action. Orange on a cold screen, black on a live one, pale on an ash one.
export const BLOCK_SOLID = `${BLOCK} bg-accent text-accent-ink not-disabled:hover:inset-ring-4 not-disabled:hover:inset-ring-accent-ink not-disabled:active:translate-y-px`;

export const BLOCK_OUTLINE = `${BLOCK} border-2 border-ink text-ink not-disabled:hover:bg-ink not-disabled:hover:text-canvas not-disabled:active:translate-y-px`;

export const TEXT_LINK = "underline decoration-2 underline-offset-[5px] hover:decoration-4 cursor-pointer";

export const CONTAINER = "mx-auto w-full max-w-[76rem] px-5 sm:px-8 lg:px-12";
