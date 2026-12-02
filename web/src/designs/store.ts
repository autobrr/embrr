import { useSyncExternalStore } from "react";

import { refreshThemeColor } from "@utils/theme";

import { DEFAULT_DESIGN, DESIGNS, type DesignName } from "./registry";
import type { Design } from "./types";

// public/theme.js reads the same key and parameter before the first paint.
const STORAGE_KEY = "embrr-design";
const PARAM = "design";

interface Current {
  name: DesignName;
  design: Design;
}

const isDesign = (name: string | null): name is DesignName => name !== null && Object.hasOwn(DESIGNS, name);

const save = (name: DesignName) => {
  try {
    localStorage.setItem(STORAGE_KEY, name);
  } catch {
    // Without storage the choice lasts until the page closes.
  }
};

const saved = (): string | null => {
  try {
    return localStorage.getItem(STORAGE_KEY);
  } catch {
    return null;
  }
};

// initialName takes ?design= over the saved choice. The parameter is dropped from the address once
// read, so a later pick is not undone by a reload. The fragment stays: it holds the key.
const initialName = (): DesignName => {
  const url = new URL(window.location.href);
  const asked = url.searchParams.get(PARAM);

  if (asked !== null) {
    url.searchParams.delete(PARAM);
    window.history.replaceState(window.history.state, "", url.pathname + url.search + url.hash);

    if (isDesign(asked)) {
      save(asked);

      return asked;
    }
  }

  const name = saved();

  return isDesign(name) ? name : DEFAULT_DESIGN;
};

let current: Current | null = null;
const listeners = new Set<() => void>();

const show = async (name: DesignName) => {
  const { design } = await DESIGNS[name]();

  current = { name, design };
  document.documentElement.dataset.design = name;
  refreshThemeColor();
  listeners.forEach((listener) => listener());
};

// designReady resolves once the first design is loaded. The default stands in for one that fails
// to load.
export const designReady = (async () => {
  const name = initialName();

  try {
    await show(name);
  } catch {
    await show(DEFAULT_DESIGN);
  }
})();

export const pickDesign = async (name: DesignName) => {
  await show(name);
  save(name);
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);

  return () => listeners.delete(listener);
};

const snapshot = (): Current => {
  if (!current) {
    throw new Error("no design is loaded yet, await designReady before rendering");
  }

  return current;
};

export const useDesign = (): Design => useSyncExternalStore(subscribe, snapshot).design;

export const useDesignName = (): DesignName => useSyncExternalStore(subscribe, snapshot).name;
