(function () {
  "use strict";

  // The letters on the screen turn like the ones of an airport board until the other language is
  // there. sound.js knocks at each turn, and once more at the end, when every letter is right.

  // In seconds. Each turn takes longer than the one before.
  const TURNS = [];
  let end = 0;
  for (let i = 0; i < 9; i += 1) {
    TURNS.push(end);
    end += 0.03 + i * 0.006;
  }

  const ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  const LETTER = /\p{L}/u;
  const REDUCED = window.matchMedia("(prefers-reduced-motion: reduce)");
  let running = [];

  const isVisible = (element) => {
    const area = element.getBoundingClientRect();
    return area.width > 0 && area.bottom > 0 && area.top < window.innerHeight;
  };

  // What a screen reader announces by itself never turns.
  const isAnnounced = (element) => element.closest("[aria-live], [role=status]") !== null;

  function textsOnScreen() {
    const found = new Set();
    document.querySelectorAll("[data-i18n], [data-tui-screen]").forEach((element) => {
      if (!isVisible(element)) return;
      const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
      while (walker.nextNode()) {
        const node = walker.currentNode;
        if (LETTER.test(node.nodeValue) && !isAnnounced(node.parentElement)) found.add(node);
      }
    });
    return [...found];
  }

  // Each letter stops at a turn of its own, the first ones sooner. Spaces and signs never change,
  // and every letter has the same width, so no line breaks in another place.
  function shuffle(node) {
    const letters = Array.from(node.nodeValue);
    const stops = letters.map((_, i) => ((i / letters.length) * 0.6 + Math.random() * 0.4) * TURNS.length);
    return { node, text: node.nodeValue, letters, stops };
  }

  function anyLetter(like) {
    const letter = ALPHABET[Math.floor(Math.random() * ALPHABET.length)];
    return like === like.toUpperCase() ? letter : letter.toLowerCase();
  }

  function show({ node, letters, stops }, turn) {
    node.nodeValue = letters.map((letter, i) => (turn >= stops[i] || !LETTER.test(letter) ? letter : anyLetter(letter))).join("");
  }

  function finish() {
    running.forEach(({ node, text }) => { node.nodeValue = text; });
    running = [];
  }

  function start() {
    finish();
    if (REDUCED.matches) return;
    const mine = textsOnScreen().map(shuffle);
    const started = performance.now();
    let shown = -1;
    running = mine;

    const frame = () => {
      if (running !== mine) return;
      const elapsed = (performance.now() - started) / 1000;
      if (elapsed >= end) {
        finish();
        return;
      }
      const turn = TURNS.filter((when) => when <= elapsed).length - 1;
      if (turn !== shown) mine.forEach((text) => show(text, turn));
      shown = turn;
      requestAnimationFrame(frame);
    };
    frame();
  }

  window.ELO_BOARD = { turns: TURNS, end };
  // After the page and the terminal have the words of the new language.
  document.addEventListener("elo:lang", start);
})();
