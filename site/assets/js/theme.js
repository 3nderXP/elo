(() => {
  "use strict";

  // Runs before the first paint. Without JavaScript, the media of the stylesheet follows
  // the system by itself.
  const KEY = "elo.theme";
  const OVERWORLD = "overworld";
  const END = "end";
  const SKY = { [OVERWORLD]: "#79A7E0", [END]: "#0B0711" };

  const sheet = document.querySelector("[data-theme-end]");
  // Read once, so that a passing change of the system never makes the page flash.
  const preferred = window.matchMedia("(prefers-color-scheme: dark)").matches ? END : OVERWORLD;
  let chosen = read();

  function read() {
    try {
      const saved = window.localStorage.getItem(KEY);
      return saved === OVERWORLD || saved === END ? saved : null;
    } catch {
      return null;
    }
  }

  function save() {
    try {
      window.localStorage.setItem(KEY, chosen);
    } catch {
      // Storage blocked: the choice still counts for this visit.
    }
  }

  const current = () => chosen || preferred;

  function apply() {
    const theme = current();
    document.documentElement.dataset.theme = theme;
    sheet.media = theme === END ? "all" : "not all";
    document.querySelectorAll('meta[name="theme-color"]').forEach((meta) => { meta.content = SKY[theme]; });
    document.querySelectorAll("[data-theme-toggle]").forEach((button) => {
      button.setAttribute("aria-pressed", String(theme === END));
    });
    document.dispatchEvent(new CustomEvent("elo:theme", { detail: { theme } }));
  }

  function toggle() {
    chosen = current() === END ? OVERWORLD : END;
    save();
    apply();
  }

  window.ELO_THEME = { current, toggle };
  apply();

  window.addEventListener("storage", (event) => {
    if (event.key !== KEY) return;
    chosen = read();
    apply();
  });
  document.addEventListener("DOMContentLoaded", () => {
    document.querySelectorAll("[data-theme-toggle]").forEach((button) => button.addEventListener("click", toggle));
    apply();
  });
})();
