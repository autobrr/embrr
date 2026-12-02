import { useSyncExternalStore } from "react";

export type ThemeChoice = "system" | "light" | "dark";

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

const apply = () => {
  const dark = isDark();
  document.documentElement.classList.toggle("dark", dark);
  document.querySelector("meta[name=theme-color]")?.setAttribute("content", dark ? "#151210" : "#faf6f2");
};

media.addEventListener("change", () => {
  if (choice === "system") {
    apply();
  }
});

apply();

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
