(() => {
  "use strict";

  const LAUNCH = "elo";
  const REDUCED = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  // Transcribed from the program, in each language. See "Accuracy rules" in site/README.md.
  const TEXT = {
    en: {
      home: { items: ["▦ Instances", "◈ Addons", "⚙ Settings", "? Help", "✕ Quit"], hint: "↑↓ choose · enter open · q quit" },
      instances: { title: "Your instances (2)", items: ["● cool-mine", "vanilla"], hint: "enter open · a activate · n new" },
      instance: {
        title: "Instances › cool-mine",
        items: ["○ Deactivate", "+ Add addons", "↓ Add .mrpack file", "↻ Change version", "◩ Change icon", "≡ Remove unused addons", "✕ Remove instance"],
        hint: "tab next area · enter confirm · esc back · i explain"
      },
      settings: { title: "Settings", items: ["◐ Appearance", "▤ Minecraft", "? About"], hint: "tab next area · enter confirm · esc back" },
      status: [
        "Minecraft: /home/steve/.minecraft",
        "Active instance: cool-mine",
        "FOLDER           LINK                 ORIGINAL     STATE",
        "mods             cool-mine            absent       ok",
        "resourcepacks    cool-mine            absent       ok",
        "shaderpacks      cool-mine            absent       ok",
        "config           cool-mine            backed_up    ok",
        "saves            cool-mine            backed_up    ok",
        "options.txt      cool-mine            backed_up    ok"
      ]
    },
    "pt-BR": {
      home: { items: ["▦ Instâncias", "◈ Addons", "⚙ Configurações", "? Ajuda", "✕ Sair"], hint: "↑↓ escolhe · enter abre · q sai" },
      instances: { title: "Suas instâncias (2)", items: ["● cool-mine", "vanilla"], hint: "enter abre · a ativa · n nova" },
      instance: {
        title: "Instâncias › cool-mine",
        items: ["○ Desativar", "+ Adicionar addons", "↓ Usar arquivo .mrpack", "↻ Mudar versão", "◩ Mudar ícone", "≡ Remover addons sem uso", "✕ Remover instância"],
        hint: "tab muda de área · enter confirma · esc volta · i explica"
      },
      settings: { title: "Configurações", items: ["◐ Aparência", "▤ Minecraft", "? Sobre"], hint: "tab muda de área · enter confirma · esc volta" },
      status: [
        "Minecraft: /home/steve/.minecraft",
        "Instância ativa: cool-mine",
        "PASTA            LINK                 ORIGINAL     ESTADO",
        "mods             cool-mine            não existia  ok",
        "resourcepacks    cool-mine            não existia  ok",
        "shaderpacks      cool-mine            não existia  ok",
        "config           cool-mine            guardado     ok",
        "saves            cool-mine            guardado     ok",
        "options.txt      cool-mine            guardado     ok"
      ]
    }
  };

  // What enter opens, by the position of the item. The other items only exist in the program.
  const OPENS = {
    home: { 0: "instances", 2: "settings" },
    instances: { 0: "instance" }
  };
  const QUIT = 4;

  const COMMANDS = { "elo status": "status" };

  const TOUR = [
    { wait: 700 },
    { type: LAUNCH, wait: 500 },
    { press: "Enter", wait: 900 },
    { press: "Enter", wait: 900 },
    { press: "Enter", wait: 700 },
    { press: "ArrowDown", wait: 260 },
    { press: "ArrowDown", wait: 260 },
    { press: "ArrowDown", wait: 900 },
    { press: "Escape", wait: 500 },
    { press: "Escape", wait: 500 },
    { press: "ArrowDown", wait: 240 },
    { press: "ArrowDown", wait: 300 },
    { press: "Enter", wait: 1000 },
    { press: "Escape", wait: 500 },
    { press: "q", wait: 700 },
    { type: "elo status", wait: 500 },
    { press: "Enter", wait: 3200 },
    { press: "Escape", wait: 2500 }
  ];
  const TYPING_SPEED = 110;

  function initTerminal(root) {
    const find = (name) => root.querySelector(`[data-tui-${name}]`);
    const [screen, menu, title, command, live, hint, output, replay] =
      ["screen", "menu", "title", "cmd", "live", "hint", "out", "replay"].map(find);

    let typed = "";
    let result = null;
    let windows = [];
    let timer = 0;

    const text = () => TEXT[document.documentElement.lang] || TEXT.en;
    const current = () => windows[windows.length - 1];

    function draw() {
      const open = current();
      command.textContent = typed;
      menu.hidden = !open;
      title.hidden = !open || !text()[open.id].title;
      output.hidden = !result;
      output.textContent = result ? text()[result].join("\n") : "";
      hint.textContent = text()[open ? open.id : "home"].hint;
      hint.style.visibility = open ? "" : "hidden";
      if (open) drawWindow(open);
    }

    function drawWindow({ id, index }) {
      const { items, title: name } = text()[id];
      title.textContent = name || "";
      menu.replaceChildren(...items.map((label, i) => {
        const item = document.createElement("li");
        item.id = `tui-o${i}`;
        item.className = "menu__item";
        item.classList.toggle("is-selected", i === index);
        item.setAttribute("role", "option");
        item.setAttribute("aria-selected", String(i === index));
        item.textContent = label;
        return item;
      }));
      menu.setAttribute("aria-activedescendant", `tui-o${index}`);
      live.textContent = items[index];
    }

    function run() {
      if (typed.trim() === LAUNCH) windows = [{ id: "home", index: 0 }];
      result = COMMANDS[typed.trim()] || null;
      if (result) live.textContent = text()[result].join("\n");
    }

    function leave() {
      windows = [];
      result = null;
      typed = "";
    }

    function choose() {
      const { id, index } = current();
      const next = OPENS[id] && OPENS[id][index];
      if (next) windows.push({ id: next, index: 0 });
      if (id === "home" && index === QUIT) leave();
    }

    function select(index) {
      const open = current();
      const { length } = text()[open.id].items;
      open.index = (index + length) % length;
    }

    const inMenu = {
      Enter: choose,
      Escape: () => windows.length > 1 && windows.pop(),
      ArrowUp: () => select(current().index - 1),
      ArrowDown: () => select(current().index + 1),
      Home: () => select(0),
      End: () => select(-1),
      q: leave
    };

    const inPrompt = {
      Enter: run,
      Escape: leave,
      Backspace: () => { typed = typed.slice(0, -1); }
    };

    // Returns whether the terminal has a use for the key.
    function press(key) {
      const action = (current() ? inMenu : inPrompt)[key];
      const isText = !current() && key.length === 1;
      if (!action && !isText) return false;
      if (result) leave();
      if (action) action();
      if (isText) typed += key;
      draw();
      return true;
    }

    function stop() {
      clearTimeout(timer);
      root.classList.remove("is-playing");
    }

    function type(letters, done) {
      if (!letters) {
        done();
        return;
      }
      press(letters[0]);
      timer = setTimeout(type, TYPING_SPEED, letters.slice(1), done);
    }

    function follow(step) {
      if (step === TOUR.length) {
        play();
        return;
      }
      const { type: letters = "", press: key, wait } = TOUR[step];
      type(letters, () => {
        if (key) press(key);
        timer = setTimeout(follow, wait, step + 1);
      });
    }

    function play() {
      stop();
      leave();
      draw();
      root.classList.add("is-playing");
      follow(0);
    }

    screen.addEventListener("keydown", (event) => {
      if (event.metaKey || event.ctrlKey || event.altKey) return;
      stop();
      if (press(event.key)) event.preventDefault();
    });
    screen.addEventListener("focus", () => root.classList.add("is-focused"));
    screen.addEventListener("blur", () => root.classList.remove("is-focused"));
    menu.addEventListener("click", (event) => {
      const item = event.target.closest(".menu__item");
      if (!item) return;
      stop();
      select([...menu.children].indexOf(item));
      press("Enter");
    });
    replay.addEventListener("click", () => {
      play();
      screen.focus();
    });
    document.addEventListener("elo:lang", draw);

    if (REDUCED) {
      typed = LAUNCH;
      run();
      draw();
      return;
    }
    draw();
    const observer = new IntersectionObserver((entries) => {
      if (!entries[0].isIntersecting) return;
      observer.disconnect();
      play();
    }, { threshold: 0.6 });
    observer.observe(root);
  }

  // Deferred scripts run in order, so the language is already chosen on DOMContentLoaded.
  document.addEventListener("DOMContentLoaded", () => {
    document.querySelectorAll("[data-tui]").forEach(initTerminal);
  });
})();
