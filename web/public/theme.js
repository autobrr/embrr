// Runs before the first paint so a saved theme never flashes the other one. Keep it in step with
// src/utils/theme.ts, which owns the key and the values.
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
})();
