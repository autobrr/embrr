import type { Design } from "./types";

// Six designs ship in one build while one is being picked. Each is a folder here that nothing
// outside it imports, plus its line below, its stylesheet in designs.css and its locale namespace.
// Deleting those removes the design.
export const DESIGNS = {
  ember: () => import("./ember"),
  broadsheet: () => import("./broadsheet"),
  tty: () => import("./tty"),
  paper: () => import("./paper"),
  burn: () => import("./burn"),
  schematic: () => import("./schematic"),
} satisfies Record<string, () => Promise<{ design: Design }>>;

export type DesignName = keyof typeof DESIGNS;

export const DESIGN_NAMES = Object.keys(DESIGNS) as DesignName[];

// index.html carries the same name in data-design, so the default paints without waiting.
export const DEFAULT_DESIGN: DesignName = "ember";
