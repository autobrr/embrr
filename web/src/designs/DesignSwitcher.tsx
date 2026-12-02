import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Check, SwatchBook } from "lucide-react";

import { classNames } from "@utils/utils";

import { DESIGN_NAMES } from "./registry";
import { pickDesign, useDesignName } from "./store";

const TYPING = "input, textarea, select, [contenteditable]";

// DesignSwitcher is the one piece of UI that belongs to no design, so it brings its own colours
// and font and looks the same on all of them. It goes when one design is left.
export function DesignSwitcher() {
  const { t } = useTranslation();
  const current = useDesignName();
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);

  // A digit picks a design from anywhere on the page, to flip between two without the mouse.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);

        return;
      }

      if (e.metaKey || e.ctrlKey || e.altKey || (e.target instanceof Element && e.target.closest(TYPING))) {
        return;
      }

      const name = DESIGN_NAMES[Number(e.key) - 1];
      if (name) {
        pickDesign(name);
      }
    };

    const onPointer = (e: PointerEvent) => {
      if (e.target instanceof Node && !root.current?.contains(e.target)) {
        setOpen(false);
      }
    };

    window.addEventListener("keydown", onKey);
    window.addEventListener("pointerdown", onPointer);

    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("pointerdown", onPointer);
    };
  }, []);

  return (
    <div
      ref={root}
      dir="ltr"
      className="fixed end-3 bottom-3 z-50 text-[12px] leading-none font-medium tracking-normal text-neutral-100 normal-case not-italic [font-family:ui-sans-serif,system-ui,sans-serif]"
    >
      {open && (
        <ul
          role="listbox"
          aria-label={t("design.label")}
          className="absolute end-0 bottom-full mb-1.5 w-40 rounded-lg border border-neutral-700 bg-neutral-900 p-1 shadow-lg shadow-black/30"
        >
          {DESIGN_NAMES.map((name, i) => (
            <li key={name} role="option" aria-selected={name === current}>
              <button
                type="button"
                onClick={() => {
                  pickDesign(name);
                  setOpen(false);
                }}
                className={classNames(
                  "flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-start hover:bg-neutral-800 focus-visible:outline-2 focus-visible:outline-white cursor-pointer",
                  name === current ? "text-white" : "text-neutral-400"
                )}
              >
                <span className="w-3 text-neutral-500 tabular-nums">{i + 1}</span>
                <span className="flex-1">{name}</span>
                {name === current && <Check className="size-3.5" aria-hidden="true"/>}
              </button>
            </li>
          ))}
        </ul>
      )}
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={open}
        aria-haspopup="listbox"
        className="flex h-7 items-center gap-1.5 rounded-full border border-neutral-700 bg-neutral-900 ps-2 pe-2.5 opacity-70 shadow-md shadow-black/20 transition-opacity hover:opacity-100 focus-visible:opacity-100 focus-visible:outline-2 focus-visible:outline-white aria-expanded:opacity-100 cursor-pointer"
      >
        <SwatchBook className="size-3.5 text-neutral-400" aria-hidden="true"/>
        <span className="sr-only">{t("design.label")}</span>
        {current}
      </button>
    </div>
  );
}
