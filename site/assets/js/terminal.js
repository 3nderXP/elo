(() => {
  "use strict";

  const TEXT = window.ELO_TERMINAL_TEXT;
  const REDUCED = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const LAUNCH = "elo";
  const STATUS = "elo status";
  const HOME = "/home/steve";
  const LOADERS = ["vanilla", "fabric", "forge", "neoforge", "quilt"];
  const LOADER_NAMES = { fabric: "Fabric", forge: "Forge", neoforge: "NeoForge", quilt: "Quilt" };
  const LAUNCHER = "Minecraft Launcher";
  const TERMINAL = "Kitty";
  const FOLDERS = ["mods", "resourcepacks", "shaderpacks", "config", "saves", "options.txt"];
  const NEW_FOLDERS = ["mods", "resourcepacks", "shaderpacks"];
  const POPULAR = ["Fabric API", "Sodium", "Iris Shaders", "Entity Culling", "Cloth Config API", "FerriteCore", "Mod Menu", "Lithium"];

  // A fictional user. Each content is [path, megabytes, files].
  const OPTIONS = ["options.txt", 0.005, 1];
  const MINECRAFT = {
    version: "1.21.1", loader: "fabric", counts: [25, 0, 0, 2],
    content: [["mods", 53.1, 25], ["config", 0.2, 49], ["saves", 88.4, 212], OPTIONS]
  };
  const INSTANCES = [
    { name: "clean-world", version: "1.21.1", loader: "vanilla", counts: [0, 0, 0, 1], content: [["saves", 12.6, 41], OPTIONS] },
    {
      name: "cool-mine", version: "1.21.1", loader: "fabric", counts: [24, 2, 1, 1],
      content: [["mods", 61.8, 24], ["resourcepacks", 9.4, 2], ["shaderpacks", 0.4, 1], ["config", 0.3, 57], ["saves", 140.2, 318], OPTIONS]
    }
  ];

  // Opens the program, plays cool-mine, exports it for friends, visits the settings, and ends in
  // the shell. A step with "until" repeats its key until that action has the focus.
  const TOUR = [
    { wait: 700 },
    { type: LAUNCH, wait: 500 },
    { press: "Enter", wait: 1400 },
    { press: "Enter", wait: 900 },
    { press: "ArrowDown", wait: 900 },
    { press: "Enter", wait: 1100 },
    { press: "Enter", wait: 3200 },
    { press: "Escape", wait: 600 },
    { until: "export", press: "ArrowDown", wait: 130 },
    { wait: 500 },
    { press: "Enter", wait: 900 },
    { press: "ArrowDown", wait: 700 },
    { press: "Enter", wait: 1300 },
    { until: "continue", press: "Tab", wait: 260 },
    { press: "Enter", wait: 2600 },
    { press: "Enter", wait: 2400 },
    { press: "Escape", wait: 500 },
    { press: "Escape", wait: 500 },
    ...Array(2).fill({ press: "ArrowDown", wait: 300 }),
    { press: "Enter", wait: 1100 },
    { press: "Tab", wait: 200 },
    { press: "ArrowRight", wait: 1500 },
    { press: "ArrowRight", wait: 1500 },
    { press: "Escape", wait: 500 },
    { press: "q", wait: 700 },
    { type: STATUS, wait: 500 },
    { press: "Enter", wait: 3400 },
    { press: "Escape", wait: 2000 }
  ];
  const TYPING_SPEED = 110;
  const NOTE_TIME = 3500;

  function make(tag, className, ...children) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    node.append(...children.filter((child) => child !== null));
    return node;
  }

  function initTerminal(root) {
    const find = (name) => root.querySelector(`[data-tui-${name}]`);
    const [screen, live, replay] = ["screen", "live", "replay"].map(find);
    const logo = document.querySelector("[data-ascii-logo]").textContent;

    let typed, output, pages, overlays, toast, library, active, options, isMinimized, isSmall;
    let areas = [];
    let isDriven = false;
    let tourTimer = 0;
    let noteTimer = 0;

    const text = () => TEXT[document.documentElement.lang] || TEXT.en;
    const version = () => document.querySelector("[data-repo-version]").textContent;
    const place = () => overlays.at(-1) || pages.at(-1);
    const isOpen = () => pages.length > 0;
    const named = (name) => library.find((instance) => instance.name === name);

    function reset() {
      typed = "";
      output = null;
      pages = [];
      overlays = [];
      toast = "";
      library = [...INSTANCES];
      active = "cool-mine";
      options = { animations: true, icons: true, closes: false, channel: 0, common: { screenshots: true } };
      isMinimized = false;
      isSmall = false;
    }

    // ── what the user can reach ─────────────────────────────────────

    // Tab goes from area to area, and the arrows move inside one. A row moves to the sides.
    function area(isRow = false) {
      const group = { isRow, targets: [] };
      const position = areas.push(group) - 1;
      return (node, target = {}) => {
        const index = group.targets.push({ node, ...target }) - 1;
        const isFocused = () => place().focus.area === position && place().focus.index === index;
        node.classList.toggle("is-focused", isFocused());
        node.addEventListener("click", () => {
          const wasFocused = isFocused();
          place().focus = { area: position, index };
          if (!target.run || target.needsTwoClicks && !wasFocused) return;
          target.run();
        });
        return node;
      };
    }

    function focused() {
      if (!isOpen()) return undefined;
      const { focus } = place();
      return areas[focus.area] && areas[focus.area].targets[focus.index];
    }

    function button(label, className = "") {
      const node = make("button", `app__btn ${className}`, label);
      node.type = "button";
      node.tabIndex = -1;
      return node;
    }

    function clickable(node, run) {
      node.addEventListener("click", run);
      return node;
    }

    // ── navigation ──────────────────────────────────────────────────

    const firstOf = (position) => ({ area: position, index: 0 });

    function goFromHome(draw, data = {}) {
      pages.length = 1;
      pages.push({ draw, focus: firstOf(1), ...data });
    }

    const openHome = () => { pages.push({ draw: drawHome, focus: firstOf(0) }); };
    const openInstances = () => goFromHome(drawInstances, { chosen: 0 });
    const openAddons = () => goFromHome(drawAddons);
    const openSettings = () => goFromHome(drawSettings, { tab: 0 });
    const openInstance = (name) => { pages.push({ draw: drawInstance, focus: firstOf(0), name }); };
    const goHome = () => { pages.length = 1; };
    const ask = (draw) => { overlays.push({ draw, focus: firstOf(0) }); };
    const close = () => { overlays.pop(); };

    function finish(message) {
      overlays = [];
      toast = message;
    }

    // Some parts need the real program: the note below the terminal says so.
    function onlyInProgram() {
      root.classList.add("is-outside");
      clearTimeout(noteTimer);
      noteTimer = setTimeout(() => root.classList.remove("is-outside"), NOTE_TIME);
    }

    // ── parts ───────────────────────────────────────────────────────

    function panel(title, isFocused, ...children) {
      const node = make("section", "app__panel", make("h4", "", (isFocused ? "▸ " : "") + title), ...children);
      node.classList.toggle("is-focused", isFocused);
      return node;
    }

    const paragraph = (content) => make("p", "", content);
    const facts = (names, values) => make("dl", "app__facts", ...names.flatMap((name, i) => [make("dt", "", name), make("dd", "", String(values[i]))]));
    const table = (className, rows) => make("table", className, make("tbody", "", ...rows.map((cells) => make("tr", "", ...cells.map((cell) => make("td", "", cell))))));

    function factsOf(instance) {
      const state = instance.name === active ? text().active : text().inactive;
      return facts(text().facts, [state, instance.version, instance.loader, ...instance.counts]);
    }

    function item(symbol, label, end = "") {
      return make("div", "app__item", make("span", "app__symbol", symbol), make("span", "app__label", label), make("span", "app__end", end));
    }

    function sizeOf(megabytes) {
      if (megabytes >= 1) return text().size(`${megabytes.toFixed(1)} MB`);
      return text().size(`${(megabytes * 1000).toFixed(1)} kB`);
    }

    const totalOf = (content) => sizeOf(content.reduce((sum, [, size]) => sum + size, 0));
    const listOf = (content) => table("app__content", content.map(([path, size, files]) => [path, sizeOf(size), text().files(files)]));

    function tabsOf(labels, chosen, open) {
      const add = area(true);
      const tabs = make("div", "app__tabs", ...labels.map((label, i) => {
        const [symbol, ...name] = label.split(" ");
        const node = make("span", "app__tab", symbol, make("span", "app__tabname", ` ${name.join(" ")}`));
        node.classList.toggle("is-open", i === chosen);
        return add(node, { ...open(i), label });
      }));
      tabs.classList.toggle("is-long", labels.length > 4);
      return tabs;
    }

    // ── pages ───────────────────────────────────────────────────────

    function drawHome() {
      const add = area();
      const entries = [
        ["▦", text().instances, openInstances],
        ["◈", text().addons, openAddons],
        ["⚙", text().settings, openSettings],
        ["?", text().help, () => notice(text().help, text().helpText)],
        ["✕", text().quit, reset]
      ];
      return {
        title: `elo ${version()}`, isHome: true, hint: text().hints.home,
        body: [
          make("pre", "ascii ascii--sm", logo),
          make("p", "app__subtitle", text().subtitle),
          make("p", "app__active", active ? text().isActive(active) : text().noneActive),
          make("div", "app__menu", ...entries.map(([symbol, label, run]) => add(button(`${symbol} ${label}`, "app__btn--tall"), { run, label }))),
          make("p", "app__purpose", text().purposes[place().focus.index])
        ]
      };
    }

    function drawInstances() {
      const page = place();
      const [addTool, addItem, addAct] = [area(true), area(), area()];
      if (page.focus.area === 1) page.chosen = page.focus.index;
      const chosen = library[page.chosen];
      const tools = [
        ["+", text().create, askToCreate],
        ["⧉", text().copyMinecraft, askToCapture],
        ["⌕", text().findModpack, openAddons],
        ["↓", text().importFile, onlyInProgram]
      ].map(([symbol, label, run]) => {
        const node = button(symbol);
        node.append(make("span", "app__toolname", ` ${label}`));
        return addTool(node, { run, label });
      });
      const items = library.map((instance) => {
        const node = item(instance.name === active ? "●" : "", instance.name, instance.version);
        node.classList.toggle("is-chosen", instance === chosen);
        return addItem(node, { run: () => openInstance(instance.name), label: instance.name, needsTwoClicks: true });
      });
      const acts = [
        [`▷ ${text().play}`, () => playInstance(chosen)],
        [chosen.name === active ? `○ ${text().deactivate}` : `● ${text().activate}`, () => toggleActive(chosen.name)],
        [`→ ${text().open}`, () => openInstance(chosen.name)],
        [`✕ ${text().removeInstance}`, onlyInProgram]
      ].map(([label, run]) => addAct(button(label), { run, label }));
      return {
        title: text().instances, hint: text().hints.instances, section: 0,
        keys: { p: () => playInstance(chosen), a: () => toggleActive(chosen.name), n: askToCreate },
        body: [
          make("div", "app__tools", ...tools),
          make("div", "app__columns",
            panel(text().yourInstances(library.length), page.focus.area === 1, ...items),
            panel(chosen.name, page.focus.area === 2, factsOf(chosen), ...acts))
        ]
      };
    }

    function drawInstance() {
      const instance = named(place().name);
      const { tips } = text();
      const add = area();
      const isActive = instance.name === active;
      const hasAddons = instance.counts.slice(0, 3).some(Boolean);
      const forAddons = [
        ["↻", text().updateAddons, onlyInProgram, tips.updateAddons],
        ["⌕", text().checkProblems, onlyInProgram, tips.checkProblems],
        ["≡", text().cleanUp, onlyInProgram, tips.cleanUp]
      ];
      const actions = [
        ["▷", text().play, () => playInstance(instance), tips.play],
        [isActive ? "○" : "●", isActive ? text().deactivate : text().activate, () => toggleActive(instance.name), isActive ? tips.deactivate : tips.activate],
        ["+", text().addAddons, openAddons],
        ["↓", text().addFile, onlyInProgram, tips.addFile],
        ...(hasAddons ? forAddons : []),
        ["↻", text().changeVersion, onlyInProgram, tips.changeVersion],
        ["◩", text().changeIcon, onlyInProgram],
        ["⧉", text().duplicate, () => askToDuplicate(instance), tips.duplicate],
        ["↑", text().export, () => askWhereToExport(instance), tips.export],
        ["✕", text().removeInstance, onlyInProgram]
      ].map(([symbol, label, run, tip]) => add(item(symbol, label, tip ? "i" : ""), { run, label, tip }));
      return {
        title: `${text().instances} › ${instance.name}`, task: instance.name, hint: text().hints.explain, section: 0, explains: true,
        body: [make("div", "app__columns", panel(text().actions, true, ...actions), panel(text().instance, false, factsOf(instance)))]
      };
    }

    function drawAddons() {
      const tabs = tabsOf(text().kinds, 0, () => ({ run: onlyInProgram }));
      const add = area();
      const results = POPULAR.map((name) => add(item("", name), { run: onlyInProgram, label: name }));
      return {
        title: text().addons, hint: text().hints.page, section: 1,
        body: [tabs, panel(text().search, false, make("p", "app__input")), panel(text().results, place().focus.area === 1, ...results)]
      };
    }

    function drawSettings() {
      const page = place();
      const tabs = tabsOf(text().tabs, page.tab, (i) => {
        const open = () => { page.tab = i; };
        return { run: open, onFocus: open };
      });
      const draws = [drawAppearance, drawChannel, drawFiles, drawStatus, drawSystem, drawAbout];
      return { title: text().settings, hint: text().hints.page, section: 2, body: [tabs, ...draws[page.tab]()] };
    }

    function choice(add, [label, purpose], value, change) {
      const node = make("div", "app__choice", make("span", "app__label", label), make("span", "app__value", `◂ ${value} ▸`), make("small", "", purpose));
      return add(node, { run: change, change, label: `${label}: ${value}` });
    }

    function drawAppearance() {
      const add = area();
      const nameOf = (isOn) => (isOn ? text().on : text().off);
      const toggle = (name) => () => { options[name] = !options[name]; };
      const isPortuguese = document.documentElement.lang === "pt-BR";
      const changeLanguage = () => document.querySelector(`[data-lang="${isPortuguese ? "en" : "pt-BR"}"]`).click();
      return [
        choice(add, text().theme, window.ELO_THEME.current() === "end" ? "End" : "Overworld", window.ELO_THEME.toggle),
        choice(add, text().language, isPortuguese ? "Português (Brasil)" : "English", changeLanguage),
        choice(add, text().animations, nameOf(options.animations), toggle("animations")),
        choice(add, text().icons, nameOf(options.icons), toggle("icons"))
      ];
    }

    function drawChannel() {
      const names = text().channels;
      const change = () => { options.channel = (options.channel + 1) % names.length; };
      return [choice(area(), text().channel, names[options.channel], change)];
    }

    function drawFiles() {
      const add = area();
      return ["options.txt", "screenshots", "servers.dat", "xaero"].map((path) => {
        const [value, purpose] = options.common[path] ? text().common : text().separate;
        return choice(add, [path, purpose], value, () => { options.common[path] = !options.common[path]; });
      });
    }

    function statusRows() {
      const [absent, kept] = text().originals;
      const [real, unmanaged, shared] = text().unlinked;
      const unlinked = { resourcepacks: unmanaged, shaderpacks: unmanaged, "options.txt": shared };
      const rows = FOLDERS.map((folder) => {
        if (!active) return [folder, "-", "-", unlinked[folder] || real];
        return [folder, active, NEW_FOLDERS.includes(folder) ? absent : kept, "ok"];
      });
      return [text().columns, ...rows];
    }

    const drawStatus = () => [
      paragraph(`Minecraft: ${HOME}/.minecraft`),
      paragraph(`${text().activeInstance}: ${active || "-"}`),
      table("app__table", statusRows())
    ];

    function drawSystem() {
      const [add, addAct] = [area(), area(true)];
      const changeAfterPlay = () => { options.closes = !options.closes; };
      const acts = [["↻", text().lookForUpdate], ["→", text().guide], ["✕", text().uninstall]];
      return [
        choice(add, text().afterPlay, options.closes ? text().closes : text().staysOpen, changeAfterPlay),
        choice(add, text().shortcut, TERMINAL, onlyInProgram),
        choice(add, text().titleBar, text().off, onlyInProgram),
        make("div", "app__tools", ...acts.map(([symbol, label]) => addAct(button(`${symbol} ${label}`), { run: onlyInProgram, label })))
      ];
    }

    const drawAbout = () => [
      paragraph(text().about),
      facts(text().aboutFacts, [version(), `${HOME}/.elo`, "github.com/3nderXP/elo"])
    ];

    // ── dialogs ─────────────────────────────────────────────────────

    function dialog(title, body, buttons) {
      const add = area(true);
      return { title, body, buttons: buttons.map(([label, run]) => add(button(label, "app__btn--tall"), { run, label })) };
    }

    function notice(title, message) {
      ask(() => dialog(title, [paragraph(message)], [[text().ok, close]]));
    }

    function question(title, body, accept, run) {
      ask(() => dialog(title, body(), [[`✓ ${accept()}`, run], [text().cancel, close]]));
    }

    // A field with options is a choice, and one without them is typed.
    function drawField(add, { label, tip, state, options: names, isPath = false }) {
      const value = names ? `◂ ${names[state.value]} ▸` : state.value;
      const node = make("div", "app__field", make("span", "", label), make("p", "app__input", value));
      node.classList.toggle("is-typed", !names);
      const field = { label: `${label}: ${value}`, tip, isField: true, isPath };
      if (!names) return add(node, { ...field, typing: state });
      const change = (step = 1) => { state.value = (state.value + step + names.length) % names.length; };
      return add(node, { ...field, change, run: () => change(), needsTwoClicks: true });
    }

    function form(title, accept, fields, submit) {
      ask(() => {
        const { focus } = place();
        const add = area();
        const current = fields();
        const tip = focus.area === 0 ? current[focus.index].tip : "";
        const body = [...current.map((field) => drawField(add, field)), make("p", "app__tip", tip)];
        return dialog(title(), body, [[`✓ ${accept()}`, submit], [text().cancel, close]]);
      });
    }

    const canBeNamed = (name) => /^[A-Za-z0-9_-]+$/.test(name) && !named(name);

    function add(instance) {
      library.push(instance);
      library.sort((first, second) => first.name.localeCompare(second.name));
      finish(text().created(instance.name));
    }

    function toggleActive(name) {
      const activate = () => {
        active = name;
        finish(text().activated(name));
      };
      const deactivate = () => {
        active = "";
        finish(text().wasReset);
      };
      if (name === active) {
        question(text().deactivate, () => [paragraph(text().confirmReset)], () => text().deactivate, deactivate);
        return;
      }
      if (active) {
        activate();
        return;
      }
      question(name, () => [paragraph(text().confirmActivation(name))], () => text().activate, activate);
    }

    // What somebody types to describe a new instance.
    function newTarget({ version: wanted, loader }) {
      const [name, chosenVersion, chosenLoader] = [{ value: "" }, { value: wanted }, { value: LOADERS.indexOf(loader) }];
      const fields = () => [
        { label: text().name, tip: text().tips.name, state: name },
        { label: text().version, tip: text().tips.version, state: chosenVersion },
        { label: text().loader, tip: text().tips.loader, state: chosenLoader, options: LOADERS }
      ];
      return { fields, read: () => ({ name: name.value, version: chosenVersion.value, loader: LOADERS[chosenLoader.value] }) };
    }

    // The launcher of the program opens in front of it, so nothing is said after the answer.
    function playInstance({ name, version, loader }) {
      const wanted = () => {
        const game = `Minecraft ${version}`;
        return LOADER_NAMES[loader] ? text().withLoader(game, LOADER_NAMES[loader]) : game;
      };
      const body = () => {
        const inLauncher = paragraph(`${text().opens(LAUNCHER)} ${text().whatToChoose(wanted())}`);
        return name === active ? [inLauncher] : [paragraph(text().confirmActivation(name)), inLauncher];
      };
      question(name, body, () => text().play, () => {
        overlays = [];
        active = name;
        if (options.closes) pages = [];
      });
    }

    function askToCreate() {
      const target = newTarget({ version: "", loader: "vanilla" });
      form(() => text().create, () => text().create, target.fields, () => {
        const instance = target.read();
        if (canBeNamed(instance.name) && instance.version) add({ ...instance, counts: [0, 0, 0, 0], content: [OPTIONS] });
      });
    }

    function askToCapture() {
      if (active) {
        notice(text().problem, text().inUse(active));
        return;
      }
      const target = newTarget(MINECRAFT);
      form(() => text().copyMinecraft, () => text().continue, target.fields, () => {
        askToCopy({ ...MINECRAFT, ...target.read() }, () => [paragraph(text().shared("screenshots"))]);
      });
    }

    function askToDuplicate(original) {
      const name = { value: `${original.name}-2` };
      const fields = () => [{ label: text().name, tip: text().tips.name, state: name }];
      form(() => text().duplicate, () => text().continue, fields, () => askToCopy({ ...original, name: name.value }, () => []));
    }

    function askToCopy(copy, notes) {
      if (!canBeNamed(copy.name)) return;
      question(copy.name, () => [
        paragraph(text().confirmCopy(copy.name, totalOf(copy.content))),
        paragraph(text().copied),
        listOf(copy.content),
        ...notes(),
        paragraph(text().originalsStay)
      ], () => text().copy, () => add(copy));
    }

    function askWhereToExport(instance) {
      const runs = [() => askToExport(instance, true), () => askToExport(instance, false), onlyInProgram];
      ask(() => {
        const add = area();
        const choices = text().exports.map((label, i) => add(item("", label), {
          label,
          run: () => {
            close();
            runs[i]();
          }
        }));
        return { title: text().export, body: choices, buttons: [] };
      });
    }

    function askToExport(instance, isComplete) {
      const [path, settings, personal, worlds] = [`~/${instance.name}.elo`, 1, Number(isComplete), Number(isComplete)].map((value) => ({ value }));
      const audience = () => {
        const names = [text().leaveOut, text().include];
        return [
          { label: text().settingsField, tip: text().tips.sharedSettings, state: settings, options: names },
          { label: text().personal, tip: text().tips.personal, state: personal, options: names },
          { label: text().worlds, tip: text().tips.worlds, state: worlds, options: names }
        ];
      };
      const fields = () => [{ label: text().whereToSave, tip: text().tips.path, state: path, isPath: true }, ...(isComplete ? [] : audience())];
      form(() => text().export, () => text().continue, fields, () => {
        const isLeft = ([name]) => name === "saves" && !worlds.value || name === "options.txt" && !settings.value || name === "servers.dat" && !personal.value;
        const left = instance.content.filter(isLeft).map(([name]) => name);
        const content = instance.content.filter((entry) => !isLeft(entry));
        const file = path.value.replace(/^~/, HOME);
        question(text().export, () => [
          paragraph(text().confirmExport(file, totalOf(content))),
          paragraph(text().contents),
          listOf(content),
          ...(isComplete || !settings.value ? [] : [paragraph(text().withSettings)]),
          ...(left.length ? [paragraph(text().leftOut(left.join(", ")))] : []),
          paragraph(isComplete ? text().completeWarning : text().settingsWarning)
        ], () => text().export, () => finish(text().saved(file)));
      });
    }

    // ── drawing ─────────────────────────────────────────────────────

    const control = (name, symbol, run) => clickable(button(symbol, `app__ctl app__ctl--${name}`), run);
    const titleBar = (title, controls) => make("header", "app__bar", make("span", "", title), make("span", "app__ctls", ...controls));

    function drawWindow(page) {
      const bar = titleBar(`${overlays.length ? "◇" : "◆"} ${page.title}`, page.isHome ? [] : [
        page.explains ? control("explain", "i", explain) : null,
        control("min", "-", () => { isMinimized = true; }),
        control("max", "+", () => { isSmall = !isSmall; }),
        control("close", "x", goHome)
      ]);
      if (page.isHome) return make("div", "app__window app__window--home", bar, make("div", "app__body", ...page.body));
      const sections = [["▦", openInstances], ["◈", openAddons], ["⚙", openSettings]].map(([symbol, open], i) => {
        const node = clickable(button(symbol, "app__section"), open);
        node.classList.toggle("is-open", i === page.section);
        return node;
      });
      const node = make("div", "app__window", bar, make("div", "app__page", make("nav", "app__sidebar", ...sections), make("div", "app__body", ...page.body)));
      node.classList.toggle("is-small", isSmall);
      return node;
    }

    function drawDialog({ title, body, buttons }) {
      const footer = buttons.length ? make("div", "app__buttons", ...buttons) : null;
      return make("div", "app__dialog", titleBar(`◆ ${title}`, [control("close", "x", close)]), make("div", "app__message", ...body), footer);
    }

    const drawToast = () => make("div", "app__toast", titleBar(text().done, [control("close", "x", () => {})]), paragraph(toast));

    // The page below a dialog keeps its own focus.
    function drawPage() {
      const kept = overlays;
      overlays = [];
      areas = [];
      const page = pages.at(-1).draw();
      overlays = kept;
      return page;
    }

    function drawApp() {
      const page = drawPage();
      const shown = isMinimized ? [] : [drawWindow(page)];
      if (overlays.length) {
        areas = [];
        shown.push(make("div", "app__shade"), drawDialog(overlays.at(-1).draw()));
      }
      if (toast) shown.push(drawToast());
      const task = page.isHome ? null : clickable(button(`◆ ${page.task || page.title}`, "app__task"), () => { isMinimized = !isMinimized; });
      const hint = make("span", "", overlays.length ? text().hints.dialog : page.hint);
      return make("div", "app", make("div", "app__world", ...shown), make("footer", "app__footer", task, hint));
    }

    function drawShell() {
      const caret = make("span", "tui__caret");
      const prompt = () => make("span", "prompt", "$ ");
      if (!output) return make("div", "shell", make("p", "shell__line", prompt(), typed, caret));
      return make("div", "shell", make("p", "shell__line", prompt(), typed), make("pre", "shell__out", output()), make("p", "shell__line", prompt(), caret));
    }

    function describe() {
      if (toast) return toast;
      if (focused()) return focused().label;
      return output ? output() : typed;
    }

    function draw() {
      screen.replaceChildren(isOpen() ? drawApp() : drawShell());
      if (focused()) reveal(focused().node);
      live.textContent = root.classList.contains("is-playing") ? "" : describe();
    }

    // scrollIntoView would also move the page of the visitor.
    function reveal(node) {
      const box = node.closest(".app__message, .app__body");
      if (!box) return;
      const [inner, outer] = [node.getBoundingClientRect(), box.getBoundingClientRect()];
      if (inner.bottom > outer.bottom) box.scrollTop += inner.bottom - outer.bottom + 8;
      if (inner.top < outer.top) box.scrollTop -= outer.top - inner.top + 8;
    }

    // ── keys ────────────────────────────────────────────────────────

    function statusLines() {
      const lines = statusRows().map(([folder, link, original, state]) => `${folder.padEnd(16)} ${link.padEnd(20)} ${original.padEnd(14)} ${state}`);
      return [`Minecraft: ${HOME}/.minecraft`, `${text().activeInstance}: ${active}`, ...lines].join("\n");
    }

    function run() {
      const command = typed.trim();
      if (command === LAUNCH) openHome();
      if (command === STATUS) output = statusLines;
      if (!output) typed = "";
    }

    function move(step) {
      const { focus } = place();
      const { length } = areas[focus.area].targets;
      focus.index = (focus.index + step + length) % length;
      const { onFocus } = focused();
      if (onFocus) onFocus();
    }

    // Tab stops in each field of a dialog, and only once in each area of a page.
    function changeArea(step) {
      const page = place();
      const { area: position, index } = page.focus;
      const isInside = overlays.length > 0 && index + step >= 0 && index + step < areas[position].targets.length;
      if (isInside) {
        page.focus = { area: position, index: index + step };
        return;
      }
      const next = (position + step + areas.length) % areas.length;
      const last = areas[next].targets.length - 1;
      page.focus = { area: next, index: overlays.length && step < 0 ? last : startOf(page, next) };
    }

    // An area remembers what is open in it.
    function startOf(page, position) {
      if (page.draw === drawSettings && position === 0) return page.tab;
      if (page.draw === drawInstances && position === 1) return page.chosen;
      return 0;
    }

    function sideways(step) {
      const target = focused();
      if (target.change) target.change(step);
      if (areas[place().focus.area].isRow) move(step);
    }

    function vertical(step) {
      if (areas[place().focus.area].isRow || focused().isField) {
        changeArea(step);
        return;
      }
      move(step);
    }

    function explain() {
      const { label, tip } = focused();
      if (tip) notice(label, tip);
    }

    function goBack() {
      if (overlays.length) {
        close();
        return;
      }
      if (pages.length > 1) pages.pop();
    }

    // In a form, enter goes to the next field, or to the buttons when a path is all that is needed.
    function choose() {
      const target = focused();
      if (target.isField && areas[0].targets.some((field) => field.isPath)) {
        place().focus = firstOf(1);
        return;
      }
      if (target.isField) {
        changeArea(1);
        return;
      }
      if (target.run) target.run();
    }

    const inApp = {
      Enter: choose,
      Escape: goBack,
      ArrowUp: () => vertical(-1),
      ArrowDown: () => vertical(1),
      ArrowLeft: () => sideways(-1),
      ArrowRight: () => sideways(1),
      Tab: () => changeArea(1),
      BackTab: () => changeArea(-1),
      i: explain,
      t: () => window.ELO_THEME.toggle(),
      x: () => (overlays.length ? close() : goHome()),
      q: () => { if (pages.length === 1 && !overlays.length) reset(); }
    };

    const inShell = {
      Enter: run,
      Escape: reset,
      Backspace: () => { typed = typed.slice(0, -1); }
    };

    function typeInField(key) {
      const field = focused() && focused().typing;
      if (!field || key.length > 1 && key !== "Backspace") return null;
      return () => { field.value = key === "Backspace" ? field.value.slice(0, -1) : field.value + key; };
    }

    function actionFor(key) {
      if (!isOpen()) return inShell[key] || (key.length === 1 ? () => { typed += key; } : null);
      const ofPage = overlays.length ? {} : drawPage().keys || {};
      return typeInField(key) || ofPage[key] || inApp[key];
    }

    // Returns whether the terminal has a use for the key.
    function press(key) {
      const action = actionFor(key);
      if (!action) return false;
      if (output) reset();
      toast = "";
      isMinimized = false;
      action();
      draw();
      return true;
    }

    // ── tour ────────────────────────────────────────────────────────

    function stop() {
      clearTimeout(tourTimer);
      root.classList.remove("is-playing");
    }

    // Inside the program a letter is a shortcut, and "t" changes the theme of the page.
    function type(letters, done) {
      if (!letters || isOpen()) {
        done();
        return;
      }
      press(letters[0]);
      tourTimer = setTimeout(type, TYPING_SPEED, letters.slice(1), done);
    }

    function follow(step) {
      if (step === TOUR.length) {
        play();
        return;
      }
      const { type: letters = "", press: key, until, wait } = TOUR[step];
      type(letters, () => {
        if (key) press(key);
        const isDone = !until || focused().label.endsWith(text()[until]);
        tourTimer = setTimeout(follow, wait, isDone ? step + 1 : step);
      });
    }

    function play() {
      stop();
      reset();
      root.classList.add("is-playing");
      draw();
      follow(0);
    }

    // Tab leaves the terminal until the visitor uses another key in it, so nobody who only
    // goes through the page gets stuck.
    screen.addEventListener("keydown", (event) => {
      if (event.metaKey || event.ctrlKey || event.altKey || event.key === "Shift") return;
      const isTab = event.key === "Tab";
      if (isTab && (!isDriven || !isOpen())) return;
      stop();
      isDriven = true;
      if (press(isTab && event.shiftKey ? "BackTab" : event.key)) event.preventDefault();
    });
    screen.addEventListener("blur", () => { isDriven = false; });
    screen.addEventListener("mousedown", (event) => {
      event.preventDefault();
      screen.focus({ preventScroll: true });
    });
    // Before the part that was clicked answers, and after it.
    screen.addEventListener("click", () => {
      stop();
      toast = "";
    }, true);
    screen.addEventListener("click", draw);
    replay.addEventListener("click", () => {
      play();
      screen.focus({ preventScroll: true });
    });
    document.addEventListener("elo:lang", draw);
    document.addEventListener("elo:theme", draw);

    reset();
    if (REDUCED) {
      openHome();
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
