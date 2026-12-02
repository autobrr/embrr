import type { Design } from "./types";

const ember = () => import("./ember");

// ember ships with a few slight variations of itself while one is being picked. A variation is
// ember with some of its tokens and rules overridden in ember/variants.css. Its name carries the
// words that stylesheet looks for, so "ember-coal-crisp" is both at once, and a new mix is one
// line here. Deleting a line here and the blocks no name uses there removes a variation.
export const DESIGNS = {
  ember,
  "ember-coal": ember,
  "ember-amber": ember,
  "ember-crisp": ember,
  "ember-plain": ember,
  "ember-split": ember,
} satisfies Record<string, () => Promise<{ design: Design }>>;

export type DesignName = keyof typeof DESIGNS;

export const DESIGN_NAMES = Object.keys(DESIGNS) as DesignName[];

// index.html carries the same name in data-design, so the default paints without waiting.
export const DEFAULT_DESIGN: DesignName = "ember";
