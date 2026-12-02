// Runs before the first paint so a saved theme or design never flashes another one. Keep it in
// step with src/utils/theme.ts and src/designs/store.ts, which own the keys and the values.
(function () {
  var saved = null;
  try {
    saved = localStorage.getItem("embrr-theme");
  } catch (e) {
    // Storage can be blocked; the system preference still applies.
  }

  var prefersLight = window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches;
  var dark = saved === "dark" || (saved !== "light" && !prefersLight);

  document.documentElement.classList.toggle("dark", dark);

  var design = null;
  try {
    design = new URLSearchParams(window.location.search).get("design") || localStorage.getItem("embrr-design");
  } catch (e) {
    // The default design in index.html applies.
  }

  // The store checks the name against the designs that exist and corrects a wrong one.
  if (design && /^[a-z-]+$/.test(design)) {
    document.documentElement.setAttribute("data-design", design);
  }
})();
