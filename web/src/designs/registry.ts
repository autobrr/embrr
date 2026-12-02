import type { Design } from "./types";

// A design is a folder here that nothing outside it imports, plus its line below, its stylesheet
// in designs.css and its locale namespace if it has one. Deleting those removes the design.
export const DESIGNS = {
  ember: () => import("./ember"),
} satisfies Record<string, () => Promise<{ design: Design }>>;

export type DesignName = keyof typeof DESIGNS;

export const DESIGN_NAMES = Object.keys(DESIGNS) as DesignName[];

// index.html carries the same name in data-design, so the default paints without waiting.
export const DEFAULT_DESIGN: DesignName = "ember";
