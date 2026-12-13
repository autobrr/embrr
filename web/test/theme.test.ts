/// <reference types="node" />

import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import { afterEach, describe, expect, it, vi } from "vitest";

const startup = readFileSync(new URL("../public/theme.js", import.meta.url), "utf8");

afterEach(() => {
  vi.unstubAllGlobals();
  vi.resetModules();
});

describe("theme before and after React loads", () => {
  it.each([
    { saved: null, prefersLight: true, dark: true },
    { saved: "invalid", prefersLight: true, dark: true },
    { saved: "dark", prefersLight: true, dark: true },
    { saved: "light", prefersLight: false, dark: false },
    { saved: "system", prefersLight: true, dark: false },
    { saved: "system", prefersLight: false, dark: true },
  ])("keeps the first paint for $saved with prefersLight=$prefersLight", async ({ saved, prefersLight, dark }) => {
    const toggle = vi.fn();
    const media = { matches: prefersLight, addEventListener: vi.fn() };
    const window = { matchMedia: () => media };
    const document = { documentElement: { classList: { toggle } }, querySelector: () => null };
    const localStorage = { getItem: (key: string) => key === "embrr-theme" ? saved : null, setItem: vi.fn() };

    runInNewContext(startup, { window, document, localStorage });
    expect(toggle).toHaveBeenLastCalledWith("dark", dark);

    toggle.mockClear();
    vi.stubGlobal("window", window);
    vi.stubGlobal("document", document);
    vi.stubGlobal("localStorage", localStorage);
    const { setTheme } = await import("../src/utils/theme");
    expect(toggle).toHaveBeenLastCalledWith("dark", dark);

    setTheme("system");
    expect(localStorage.setItem).toHaveBeenCalledWith("embrr-theme", "system");
    expect(toggle).toHaveBeenLastCalledWith("dark", !prefersLight);
  });
});
