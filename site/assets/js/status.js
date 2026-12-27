(function () {
  "use strict";

  // The `elo status` of the safety section, for the visitor to break. What it shows at each moment was
  // copied from the program, after doing the same to the links of a temporary folder. acts.js
  // moves it, and this file works without that one.
  const root = document.querySelector("[data-check]");
  const words = window.ELO_TERMINAL_TEXT;
  if (!root || !words) return;

  const HOME = "/home/steve";
  const INSTANCE = "cool-mine";
  const FOLDERS = ["mods", "resourcepacks", "shaderpacks", "config", "saves", "options.txt"];
  const NEW_FOLDERS = ["mods", "resourcepacks", "shaderpacks"];
  const MODS = `${HOME}/.minecraft/mods`;

  const text = () => words[document.documentElement.lang] || words.en;
  const typed = (command) => ({ kind: "typed", line: `$ ${command}` });
  const activate = () => typed(`elo instances activate ${INSTANCE}`);
  const isActive = () => ({ kind: "said", line: `${text().info} ${text().activeInstance}: ${INSTANCE}` });
  const refusal = () => ({ kind: "wrong", line: `${text().error} ${text().foreignLink(MODS, `${HOME}/other-mods`)}` });

  // Each moment says what is wrong, what was typed before, and where each button leads.
  const MOMENTS = {
    fine: { before: () => [], next: { gone: "gone", swapped: "swapped" } },
    gone: { folder: "saves", state: "missing", before: () => [], next: { fix: "repaired" }, sound: "hurt" },
    repaired: { before: () => [activate(), isActive()], next: { gone: "gone", swapped: "swapped" }, sound: "level" },
    swapped: { folder: "mods", state: "foreign", before: () => [], next: { fix: "refused" }, sound: "hurt" },
    refused: { folder: "mods", state: "foreign", before: () => [activate(), refusal()], next: { clear: "cleared" }, sound: "fail" },
    cleared: { before: () => [typed("rm ~/.minecraft/mods"), activate(), isActive()], next: { gone: "gone", swapped: "swapped" }, sound: "level" }
  };

  const out = root.querySelector("[data-check-out]");
  const count = root.querySelector("[data-check-count]");
  const hearts = [...root.querySelectorAll(".check__hearts .ico")];
  const buttons = [...root.querySelectorAll("[data-check-do]")];
  const notes = [...root.querySelectorAll("[data-check-note]")];
  let moment = "fine";

  function make(tag, name, content) {
    const element = document.createElement(tag);
    element.className = name;
    element.append(...[content].flat());
    return element;
  }

  const drawLine = ({ kind, line }) => make("span", `out__line out__line--${kind}`, line);

  function drawRow(cells, name) {
    const row = make("span", `out__cells ${name}`, cells.map((cell) => make("span", "", cell)));
    // The columns are only for the eyes: a screen reader reads the line.
    row.lastChild.className = "out__state";
    return row;
  }

  function drawFolder(folder) {
    const { folder: broken, state } = MOMENTS[moment];
    const [absent, kept] = text().originals;
    const isBroken = folder === broken;
    const row = drawRow([folder, INSTANCE, NEW_FOLDERS.includes(folder) ? absent : kept, isBroken ? text().states[state] : "ok"], isBroken ? "is-broken" : "");
    row.dataset.folder = folder;
    return row;
  }

  function draw() {
    const { folder: broken, before } = MOMENTS[moment];
    const lines = [
      ...before().map(drawLine),
      drawLine(typed("elo status")),
      drawLine({ kind: "said", line: `Minecraft: ${HOME}/.minecraft` }),
      drawLine({ kind: "said", line: `${text().activeInstance}: ${INSTANCE}` }),
      drawRow(text().columns, "out__cells--head"),
      ...FOLDERS.map(drawFolder)
    ];
    if (broken) lines.push(drawLine({ kind: "wrong", line: `${text().error} ${text().inconsistent}` }));
    out.replaceChildren(...lines);
  }

  function drawPanel() {
    const { folder: broken, next } = MOMENTS[moment];
    count.textContent = `${FOLDERS.length - (broken ? 1 : 0)}/${FOLDERS.length}`;
    root.classList.toggle("is-hurt", Boolean(broken));
    hearts.forEach((heart, i) => {
      heart.classList.toggle("ico--heartless", FOLDERS[i] === broken);
    });
    notes.forEach((note) => note.classList.toggle("is-on", note.dataset.checkNote === moment));
    // A button that cannot be used keeps the focus, so the keyboard is never lost.
    buttons.forEach((button) => button.setAttribute("aria-disabled", String(!next[button.dataset.checkDo])));
    showWayOut(Boolean(next.clear));
  }

  // The way out of a refusal takes the place of the button that was refused.
  function showWayOut(isRefused) {
    const [fix, clear] = ["fix", "clear"].map((name) => buttons.find((button) => button.dataset.checkDo === name));
    const [shown, other] = isRefused ? [clear, fix] : [fix, clear];
    const hadFocus = document.activeElement === other;
    shown.hidden = false;
    other.hidden = true;
    if (hadFocus) shown.focus({ preventScroll: true });
  }

  function go(name) {
    const { folder: before } = MOMENTS[moment];
    moment = name;
    draw();
    drawPanel();
    const { folder, sound } = MOMENTS[moment];
    if (window.ELO_SOUND) window.ELO_SOUND.play(sound);
    document.dispatchEvent(new CustomEvent("elo:check", { detail: { moment, folder: folder || before } }));
  }

  buttons.forEach((button) => {
    button.addEventListener("click", () => {
      const next = MOMENTS[moment].next[button.dataset.checkDo];
      if (next) go(next);
    });
  });
  document.addEventListener("elo:lang", draw);

  root.querySelector("[data-check-panel]").hidden = false;
  out.classList.add("is-live");
  draw();
  drawPanel();
})();
