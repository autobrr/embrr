import { useSyncExternalStore } from "react";

export type ThemeChoice = "system" | "light" | "dark";

const THEME_ORDER: ThemeChoice[] = ["system", "light", "dark"];

// public/theme.js reads the same key before the first paint.
const STORAGE_KEY = "embrr-theme";

const media = window.matchMedia("(prefers-color-scheme: light)");

const readChoice = (): ThemeChoice => {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);

    return saved === "light" || saved === "dark" ? saved : "system";
  } catch {
    return "system";
  }
};

let choice = readChoice();
const listeners = new Set<() => void>();

// Dark is the default whenever the system does not ask for light.
const isDark = () => choice === "dark" || (choice === "system" && !media.matches);

// refreshThemeColor gives the browser's own chrome the colour of the page. A design names it in
// --canvas, for each theme it has.
export const refreshThemeColor = () => {
  const canvas = getComputedStyle(document.documentElement).getPropertyValue("--canvas").trim();

  if (canvas !== "") {
    document.querySelector("meta[name=theme-color]")?.setAttribute("content", canvas);
  }
};

const apply = () => {
  document.documentElement.classList.toggle("dark", isDark());
  refreshThemeColor();
};

media.addEventListener("change", () => {
  if (choice === "system") {
    apply();
  }
});

apply();

// nextTheme is the choice a theme button moves to: system, light, dark, and round again.
export const nextTheme = (from: ThemeChoice): ThemeChoice => THEME_ORDER[(THEME_ORDER.indexOf(from) + 1) % THEME_ORDER.length];

export const setTheme = (next: ThemeChoice) => {
  choice = next;

  try {
    if (next === "system") {
      localStorage.removeItem(STORAGE_KEY);
    } else {
      localStorage.setItem(STORAGE_KEY, next);
    }
  } catch {
    // Without storage the choice lasts until the page closes.
  }

  apply();
  listeners.forEach((listener) => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);

  return () => listeners.delete(listener);
};

export const useTheme = () => useSyncExternalStore(subscribe, () => choice);
