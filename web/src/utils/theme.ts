import { useSyncExternalStore } from "react";

export type ThemeChoice = "system" | "light" | "dark";

// public/theme.js reads the same key before the first paint.
const STORAGE_KEY = "embrr-theme";

const media = window.matchMedia("(prefers-color-scheme: light)");

const readChoice = (): ThemeChoice => {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);

    return saved === "light" || saved === "dark" || saved === "system" ? saved : "dark";
  } catch {
    return "dark";
  }
};

let choice = readChoice();
const listeners = new Set<() => void>();

const isDark = () => choice === "dark" || (choice === "system" && !media.matches);

const apply = () => {
  const dark = isDark();
  document.documentElement.classList.toggle("dark", dark);
  document.querySelector("meta[name=theme-color]")?.setAttribute("content", dark ? "#0c0b10" : "#faf7f6");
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
    localStorage.setItem(STORAGE_KEY, next);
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
