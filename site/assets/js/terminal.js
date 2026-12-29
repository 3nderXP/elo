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
  const THEMES = ["Overworld", "Nether", "End", "Cherry Grove", "Lush Caves", "Deep Dark", "Ocean Monument", "Aether", "Twilight Forest", "Betweenlands", "Undergarden"];
  const LANGUAGES = [["en", "English"], ["pt-BR", "Português (Brasil)"]];

  // Places in app-icons.png, which has the drawings of the program.
  const ICONS = { home: 0, settings: 1, help: 2, instances: 3, addons: 4, blocks: 7 };
  const KIND_ICONS = [4, 5, 6];
  const BLOCKS = 8;

  // The kind is the place in the list of the program: mods, resource packs, and shaders.
  const ADDONS = {
    "Cloth Config API": { needs: ["Fabric API"] },
    "Entity Culling": {},
    "Fabric API": { isLibrary: true },
    FerriteCore: {},
    "Iris Shaders": { needs: ["Sodium"] },
    Lithium: {},
    "Mod Menu": { needs: ["Fabric API"] },
    Sodium: { isLibrary: true, hasPictures: true },
    "Faithful 32x": { kind: 1 },
    "Complementary Reimagined": { kind: 2 }
  };
  const POPULAR = ["Fabric API", "Sodium", "Iris Shaders", "Entity Culling", "Cloth Config API", "FerriteCore", "Mod Menu", "Lithium"];

  // A fictional user. Each content is [path, megabytes, files].
  const OPTIONS = ["options.txt", 0.005, 1];
  const MINECRAFT = {
    version: "1.21.1", loader: "fabric", worlds: 2, addons: ["Fabric API", "Lithium", "Sodium"],
    content: [["mods", 4.1, 3], ["config", 0.2, 9], ["saves", 88.4, 212], OPTIONS]
  };
  const INSTANCES = [
    { name: "clean-world", version: "1.21.1", loader: "vanilla", worlds: 1, addons: [], content: [["saves", 12.6, 41], OPTIONS] },
    {
      name: "cool-mine", version: "1.21.1", loader: "fabric", worlds: 1, wasPlayed: true,
      addons: ["Complementary Reimagined", "Entity Culling", "Fabric API", "Faithful 32x", "FerriteCore", "Iris Shaders", "Mod Menu", "Sodium"],
      content: [["mods", 11.8, 6], ["resourcepacks", 9.4, 1], ["shaderpacks", 0.4, 1], ["config", 0.3, 17], ["saves", 140.2, 318], OPTIONS]
    }
  ];

  // Plays cool-mine, looks at its addons, exports it for friends, visits the settings, and ends in
  // the shell. A step with "until" repeats its key until that place has the focus.
  const TOUR = [
    { wait: 700 },
    { type: LAUNCH, wait: 500 },
    { press: "Enter", wait: 1900 },
    { press: "Enter", wait: 3200 },
    { press: "Escape", wait: 600 },
    { press: "ArrowRight", wait: 500 },
    { press: "Enter", wait: 1100 },
    { until: "addon:Iris Shaders", press: "ArrowDown", wait: 220 },
    { wait: 1700 },
    { press: "ArrowRight", wait: 350 },
    { press: "ArrowUp", wait: 350 },
    { until: "more", press: "ArrowRight", wait: 350 },
    { press: "Enter", wait: 1500 },
    { press: "ArrowRight", wait: 300 },
    { press: "ArrowRight", wait: 300 },
    { until: "more:export", press: "ArrowDown", wait: 200 },
    { wait: 700 },
    { press: "Enter", wait: 900 },
    { press: "ArrowDown", wait: 600 },
    { press: "Enter", wait: 1500 },
    { until: "accept", press: "ArrowDown", wait: 200 },
    { press: "Enter", wait: 2600 },
    { press: "Enter", wait: 2400 },
    { press: "4", wait: 1500 },
    { press: "Enter", wait: 900 },
    { press: "ArrowDown", wait: 400 },
    { press: "ArrowDown", wait: 900 },
    { press: "Escape", wait: 500 },
    { until: "settings:names", press: "ArrowDown", wait: 220 },
    { press: "Enter", wait: 900 },
    { press: "Enter", wait: 700 },
    { press: "Escape", wait: 1200 },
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

  // As the program does: the name always chooses the same block.
  function blockOf(name) {
    let hash = 0x811c9dc5;
    for (const byte of new TextEncoder().encode(name)) hash = Math.imul(hash ^ byte, 0x01000193) >>> 0;
    return ICONS.blocks + hash % BLOCKS;
  }

  // How far something is in a direction, or null when it is not there. What is straight ahead wins
  // over what is near but on a side.
  function distanceTo(key, from, to, farAside) {
    const away = (start, end, otherStart, otherEnd) => Math.max(0, otherStart - end, start - otherEnd);
    const isVertical = key === "ArrowUp" || key === "ArrowDown";
    const ahead = { ArrowUp: from.top - to.bottom, ArrowDown: to.top - from.bottom, ArrowLeft: from.left - to.right, ArrowRight: to.left - from.right }[key];
    const aside = isVertical ? away(from.left, from.right, to.left, to.right) : away(from.top, from.bottom, to.top, to.bottom);
    const tolerance = -4;
    if (ahead < tolerance || !isVertical && aside > farAside) return null;
    const apart = isVertical ? from.left + from.right - to.left - to.right : from.top + from.bottom - to.top - to.bottom;
    return ahead + 3 * aside + Math.abs(apart) / 1000;
  }

  function initTerminal(root) {
    const find = (name) => root.querySelector(`[data-tui-${name}]`);
    const [screen, live, replay] = ["screen", "live", "replay"].map(find);

    let typed, output, pages, overlays, toast, library, active, options, isMinimized, isSmall;
    let targets = [];
    let isDriven = false;
    let tourTimer = 0;
    let noteTimer = 0;

    const text = () => TEXT[document.documentElement.lang] || TEXT.en;
    const version = () => document.querySelector("[data-repo-version]").textContent;
    const place = () => overlays.at(-1) || pages.at(-1);
    const isOpen = () => pages.length > 0;
    const isHome = () => pages.length === 1;
    const named = (name) => library.find((instance) => instance.name === name);
    const lastPlayed = () => named(active) || library.find((instance) => instance.wasPlayed) || library[0];
    const sorted = () => [...library].sort((first, second) => (options.isReversed ? -1 : 1) * first.name.localeCompare(second.name));

    function reset() {
      typed = "";
      output = null;
      pages = [];
      overlays = [];
      toast = "";
      library = INSTANCES.map((instance) => ({ ...instance }));
      active = "cool-mine";
      options = { animations: true, icons: true, names: true, closes: false, channel: 0, isReversed: false, common: { screenshots: true } };
      isMinimized = false;
      isSmall = false;
    }

    // ── what the user can reach ─────────────────────────────────────

    // Everything that reacts has a name, such as "play" or "addon:Sodium". The part before the colon is
    // its list, which remembers the row that was chosen.
    const listOf = (id) => (id.includes(":") ? id.split(":")[0] : "");
    const chosenIn = (list) => place().chosen[list];

    function reach(id, node, target = {}) {
      const isFocused = place().focus === id;
      node.classList.toggle("is-focused", isFocused);
      node.dataset.id = id;
      targets.push({ id, node, label: node.textContent, ...target });
      node.addEventListener("click", () => {
        const wasFocused = place().focus === id;
        focusOn(id);
        if (target.run && (!target.needsTwoClicks || wasFocused)) target.run();
      });
      return node;
    }

    function focusOn(id) {
      place().focus = id;
      if (listOf(id)) place().chosen[listOf(id)] = id;
      const { onFocus } = targets.find((target) => target.id === id) || {};
      if (onFocus) onFocus();
    }

    const focused = () => (isOpen() ? targets.find((target) => target.id === place().focus) : undefined);
    const newPlace = (draw, first, data = {}) => ({ draw, focus: first, chosen: {}, ...data });

    // ── navigation ──────────────────────────────────────────────────

    const openHome = () => { pages = [newPlace(drawHome, "play")]; };
    const goHome = () => { pages.length = 1; };

    function openPage(draw, first, data) {
      pages.length = 1;
      pages.push(newPlace(draw, first, data));
    }

    const openInstances = () => openPage(drawInstances, `instance:${lastPlayed().name}`);
    const openAddons = () => openPage(drawAddons, "search");
    const openSettings = () => openPage(drawSettings, "settings:theme", { tab: 0 });
    const openHelp = () => openPage(drawHelp, "guide");
    const openInstance = (name) => { pages.push(newPlace(drawInstance, "play", { name })); };
    const SECTIONS = [
      ["home", "⌂", goHome], ["instances", "▦", openInstances], ["addons", "◈", openAddons], ["settings", "⚙", openSettings], ["help", "?", openHelp]
    ];

    const ask = (draw, first) => { overlays.push(newPlace(draw, first)); };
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

    const paragraph = (content) => make("p", "", content);
    const heading = (title, end = "") => make("div", "app__heading", make("h4", "", title), make("span", "", end));
    const well = (...children) => make("section", "app__well", ...children.filter(Boolean));
    const card = (...children) => make("div", "app__card", ...children);
    const row = (className, ...children) => make("div", `app__row ${className}`, ...children);
    const facts = (names, values) => card(make("dl", "app__facts", ...names.flatMap((name, i) => [make("dt", "", name), make("dd", "", String(values[i]))])));
    const table = (className, rows) => make("table", className, make("tbody", "", ...rows.map((cells) => make("tr", "", ...cells.map((cell) => make("td", "", cell))))));

    function icon(position, size = "") {
      if (!options.icons) return null;
      const node = make("span", `app__icon ${size}`);
      node.style.setProperty("--at", position);
      return node;
    }

    // The name of a button hides where there is no space, and its symbol stays.
    function button(id, symbol, label, run, { look = "", tip = "" } = {}) {
      const node = make("button", `app__btn ${look}`, symbol, label ? make("span", "app__name", ` ${label}`) : null);
      node.type = "button";
      node.tabIndex = -1;
      return reach(id, node, { run, tip, label: label || symbol });
    }

    function sizeOf(megabytes) {
      if (megabytes >= 1) return text().size(`${megabytes.toFixed(1)} MB`);
      return text().size(`${(megabytes * 1000).toFixed(1)} kB`);
    }

    const totalOf = (content) => sizeOf(content.reduce((sum, [, size]) => sum + size, 0));
    const contentTable = (content) => table("app__content", content.map(([path, size, files]) => [path, sizeOf(size), text().files(files)]));
    const kindOf = (name) => (ADDONS[name] || {}).kind || 0;
    const countsOf = (instance) => [...[0, 1, 2].map((kind) => instance.addons.filter((name) => kindOf(name) === kind).length), instance.worlds];

    function describe(instance) {
      return make("div", "app__words",
        make("b", "app__subject", instance.name),
        make("span", "", `${instance.version} · ${instance.loader}`),
        make("span", instance.name === active ? "is-active" : "", instance.name === active ? text().active : text().inactive),
        make("span", "", text().played[Number(Boolean(instance.wasPlayed))]));
    }

    const summary = (instance) => row("app__summary", icon(blockOf(instance.name), "app__icon--large"), describe(instance));

    const playButton = (instance) => button("play", "▷", text().play, () => playInstance(instance), { look: "app__btn--main", tip: text().tips.play });

    function activationButton(instance) {
      const isActive = instance.name === active;
      const [symbol, label, tip] = isActive ? ["○", text().shortDeactivate, text().tips.deactivate] : ["●", text().shortActivate, text().tips.activate];
      return button("activate", symbol, label, () => toggleActive(instance.name), { tip });
    }

    const moreButton = (instance) => button("more", "⋯", text().more, () => askForMore(instance));

    function tabsOf(labels, chosen, open) {
      return make("nav", "app__tabs", ...labels.map((label, i) => {
        const [symbol, ...name] = label.split(" ");
        const node = make("span", "app__tab", symbol, make("span", "app__name", ` ${name.join(" ")}`));
        node.classList.toggle("is-open", i === chosen);
        return reach(`tab:${i}`, node, { ...open(i), label });
      }));
    }

    // ── fields ──────────────────────────────────────────────────────

    // Every option is in a menu below its field, as in the program.
    function openMenu(field, names, chosen, choose) {
      const drawMenu = () => ({
        below: field,
        rows: names.map((name, i) => reach(`option:${i}`, make("div", "app__option", make("i", "", i === chosen ? "✓" : ""), name), {
          label: name,
          run: () => {
            close();
            choose(i);
          }
        }))
      });
      ask(drawMenu, `option:${chosen}`);
    }

    function setting(id, [label, purpose], value, target) {
      const node = make("div", "app__setting", make("div", "app__words", make("b", "", label), make("span", "", purpose)), value);
      return reach(`settings:${id}`, node, { label: `${label}: ${value.textContent}`, purpose, title: label, ...target });
    }

    function menuSetting(id, words, names, chosen, choose, tip = "") {
      return setting(id, words, make("span", "app__select", names[chosen]), { tip, run: () => openMenu(`settings:${id}`, names, chosen, choose) });
    }

    function switchSetting(id, words, isOn, change, tip = "") {
      const value = make("span", `app__switch ${isOn ? "is-on" : ""}`, isOn ? text().on : text().off, make("i", ""));
      const turn = (key) => { if (isOn !== (key === "ArrowRight")) change(); };
      return setting(id, words, value, { tip, run: change, turn });
    }

    // ── pages ───────────────────────────────────────────────────────

    function drawHome() {
      const instance = lastPlayed();
      return {
        title: text().continuePlaying, plays: true,
        body: [
          well(summary(instance)),
          row("app__acts", playButton(instance), button("open", "→", text().open, () => {
            openInstances();
            openInstance(instance.name);
          }), button("switch", "▦", text().change, openInstances),
          button("secret", "✦", "", onlyInProgram, { look: "app__btn--small", tip: text().tips.secret }))
        ]
      };
    }

    function drawInstances() {
      const instances = sorted();
      const chosen = named((chosenIn("instance") || place().focus).split(":")[1]) || instances[0];
      const reorder = (position) => { options.isReversed = position === 1; };
      const sort = () => openMenu("sort", text().orders, Number(options.isReversed), reorder);
      const tiles = instances.map((instance) => {
        const node = make("div", "app__tile", icon(blockOf(instance.name), "app__icon--large"), make("b", "", instance.name), make("span", "", `${instance.version} · ${instance.loader}`));
        node.classList.toggle("is-chosen", instance === chosen);
        return reach(`instance:${instance.name}`, node, { run: () => openInstance(instance.name), label: instance.name, needsTwoClicks: true });
      });
      return {
        title: text().instances, section: 1, plays: true, sorts: true, opens: true,
        keys: { p: () => playInstance(chosen), a: () => toggleActive(chosen.name), n: askToCreate, o: () => openInstance(chosen.name), s: sort },
        body: [
          row("app__tools",
            button("create", "+", text().create, askToCreate),
            button("pack", "⌕", text().findModpack, openAddons),
            button("capture", "⧉", text().copyMinecraft, askToCapture),
            button("import", "↓", text().importFile, onlyInProgram),
            button("sort", "↕", text().order, sort)),
          make("div", "app__columns",
            well(heading(text().yourInstances(library.length), text().orders[Number(options.isReversed)]), make("div", "app__tiles", ...tiles)),
            well(card(summary(chosen)), facts(text().facts, countsOf(chosen)), make("div", "app__space"),
              row("app__acts", playButton(chosen)),
              row("app__acts app__acts--even", button("open", "→", text().open, () => openInstance(chosen.name)), activationButton(chosen), moreButton(chosen))))
        ]
      };
    }

    function drawInstance() {
      const instance = named(place().name);
      const addons = [...instance.addons].sort((first, second) => (options.isReversed ? -1 : 1) * first.localeCompare(second));
      const chosen = (chosenIn("addon") || `addon:${addons[0]}`).split(":")[1];
      const sort = () => openMenu("sort", text().orders, Number(options.isReversed), (position) => { options.isReversed = position === 1; });
      const rows = addons.map((name) => {
        const words = make("div", "app__words", make("b", "", name), make("span", "", text().kind[kindOf(name)]));
        const node = make("div", "app__item", icon(KIND_ICONS[kindOf(name)]), words);
        node.classList.toggle("is-chosen", name === chosen);
        return reach(`addon:${name}`, node, { label: name });
      });
      return {
        title: `${text().instances} › ${instance.name}`, section: 1, plays: true, sorts: true,
        keys: { p: () => playInstance(instance), a: () => toggleActive(instance.name), s: sort },
        body: [
          well(make("div", "app__header", summary(instance), row("app__acts", playButton(instance), activationButton(instance), moreButton(instance)))),
          make("div", "app__columns",
            well(heading(`${text().addons} (${addons.length})`, text().orders[Number(options.isReversed)]), make("div", "app__list", ...rows),
              row("app__acts", button("add", "+", text().addAddons, openAddons, { look: "app__btn--wide" }), button("sort", "↕", text().order, sort))),
            addons.length ? drawAddon(instance, chosen) : well())
        ]
      };
    }

    function drawAddon(instance, name) {
      const { needs = [], isLibrary } = ADDONS[name];
      const users = instance.addons.filter((other) => (ADDONS[other].needs || []).includes(name));
      const branch = (title, names) => (names.length ? `${title}\n${names.map((other, i) => `   ${i === names.length - 1 ? "└─" : "├─"} ${other}`).join("\n")}` : "");
      const branches = [branch(text().needs, needs), branch(text().usedBy(users.length), users)].filter(Boolean);
      const tree = branches.map((lines, i) => `${i === branches.length - 1 ? "└─" : "├─"} ${lines}`).join("\n");
      return well(
        card(row("app__summary", icon(KIND_ICONS[kindOf(name)], "app__icon--large"), make("div", "app__words",
          make("b", "app__subject", name), make("span", "", text().kind[kindOf(name)]), make("span", "is-active", `✓ ${text().installed}`))),
        paragraph(isLibrary && users.length ? text().cameWithAnother : text().chosenByYou)),
        card(make("h4", "", text().connections), make("pre", "app__tree", tree || text().needsNothing)),
        make("div", "app__space"),
        row("app__acts app__acts--even", button("pin", "◆", text().pin, onlyInProgram), button("remove", "✕", text().remove, onlyInProgram, { look: "app__btn--danger" })));
    }

    function drawAddons() {
      const target = lastPlayed();
      const chosen = (chosenIn("result") || `result:${POPULAR[0]}`).split(":")[1];
      const isInstalled = (name) => target.addons.includes(name);
      const rows = POPULAR.map((name) => {
        const words = make("div", "app__words", make("b", "", name), make("span", "", text().kind[0]));
        const state = isInstalled(name) ? make("span", "is-active", "✓", make("span", "app__name", ` ${text().alreadyInstalled}`)) : null;
        const node = make("div", "app__item", icon(KIND_ICONS[0]), words, state);
        node.classList.toggle("is-chosen", name === chosen);
        return reach(`result:${name}`, node, { label: name, run: onlyInProgram, needsTwoClicks: true });
      });
      const see = () => {
        openInstances();
        openInstance(target.name);
        focusOn(`addon:${chosen}`);
      };
      return {
        title: text().addons, section: 2, sorts: true, opens: true, keys: { s: onlyInProgram },
        tabs: tabsOf(text().kinds, 0, () => ({ run: onlyInProgram })),
        body: [
          row("app__tools",
            reach("search", make("div", "app__search", "⌕ ", text().searchHere), { run: onlyInProgram, label: text().searchHere }),
            button("sort", "↕", text().relevance, onlyInProgram),
            reach("target", make("div", "app__target", text().target, make("b", "app__select", target.name)), { run: onlyInProgram, label: `${text().target}: ${target.name}` })),
          make("div", "app__columns",
            well(make("div", "app__list", ...rows)),
            well(card(row("app__summary", icon(KIND_ICONS[0], "app__icon--large"), make("div", "app__words",
              make("b", "app__subject", chosen), make("span", "", text().kind[0]), make("span", "is-active", isInstalled(chosen) ? `✓ ${text().alreadyInstalled}` : "")))),
            make("div", "app__space"),
            ADDONS[chosen].hasPictures ? row("app__acts", button("gallery", "▨", text().gallery, onlyInProgram, { look: "app__btn--wide" })) : null,
            row("app__acts", isInstalled(chosen)
              ? button("see", "→", text().seeInstance, see, { look: "app__btn--wide" })
              : button("install", "↓", text().install, onlyInProgram, { look: "app__btn--main" }))))
        ]
      };
    }

    function drawSettings() {
      const page = place();
      const tabs = tabsOf(text().tabs, page.tab, (i) => {
        const open = () => { page.tab = i; };
        return { run: open, onFocus: open };
      });
      const draws = [drawAppearance, drawChannel, drawFiles, drawStatus, drawSystem, drawAbout];
      const [content, ...others] = draws[page.tab]();
      const isWide = !others.length || draws[page.tab] === drawStatus;
      const columns = make("div", `app__columns ${isWide ? "app__columns--one" : "app__columns--fill"}`, well(...content), ...others);
      return { title: text().settings, section: 3, opens: true, tabs, body: [columns] };
    }

    // Beside the options is what the one with the focus does.
    function explanation(landscape = null, title = "", words = "") {
      const chosen = targets.find((target) => target.id === (listOf(place().focus) === "settings" ? place().focus : chosenIn("settings"))) || targets.find((target) => target.id.startsWith("settings:"));
      const [name, purpose] = title || !chosen ? [title, words] : [chosen.title, chosen.tip || chosen.purpose];
      return well(landscape, card(make("b", "app__subject", name), paragraph(purpose)));
    }

    function drawAppearance() {
      const { lang } = document.documentElement;
      const toggle = (name) => () => { options[name] = !options[name]; };
      const theme = window.ELO_THEME.current() === "end" ? "End" : "Overworld";
      const chooseTheme = (position) => {
        if (!["Overworld", "End"].includes(THEMES[position])) onlyInProgram();
        else if (THEMES[position] !== theme) window.ELO_THEME.toggle();
      };
      const chooseLanguage = (position) => document.querySelector(`[data-lang="${LANGUAGES[position][0]}"]`).click();
      const names = LANGUAGES.map(([, name]) => name);
      const rows = [
        menuSetting("theme", text().theme, THEMES, THEMES.indexOf(theme), chooseTheme),
        menuSetting("language", text().language, names, Math.max(0, LANGUAGES.findIndex(([tag]) => tag === lang)), chooseLanguage),
        switchSetting("animations", text().animations, options.animations, toggle("animations")),
        switchSetting("icons", text().icons, options.icons, toggle("icons")),
        switchSetting("names", text().hotbarNames, options.names, toggle("names"), text().tips.names),
        switchSetting("bar", text().titleBar, false, onlyInProgram)
      ];
      const small = make("div", "app__landscape", make("div", "app__miniature", make("span", "", "◆ Elo"), make("b", "", `▷ ${text().play}`)));
      return [rows, explanation(small)];
    }

    function drawChannel() {
      const choose = (position) => { options.channel = position; };
      return [[menuSetting("channel", text().channel, text().channels, options.channel, choose, text().tips.channels)], explanation()];
    }

    function drawFiles() {
      const rows = ["options.txt", "screenshots", "servers.dat", "xaero"].map((path) => {
        const [, purpose] = options.common[path] ? text().common : text().separate;
        const names = [text().separate[0], text().common[0]];
        return menuSetting(path, [path, purpose], names, Number(Boolean(options.common[path])), (position) => { options.common[path] = position === 1; }, text().tips.files);
      });
      return [rows, explanation(null, text().tabs[2].slice(2), text().tips.files)];
    }

    function statusRows() {
      const [absent, kept] = text().originals;
      const [real, unmanaged, shared] = text().unlinked;
      const unlinked = { resourcepacks: unmanaged, shaderpacks: unmanaged, "options.txt": shared };
      return FOLDERS.map((folder) => {
        if (!active) return [folder, "-", "-", unlinked[folder] || real];
        return [folder, active, NEW_FOLDERS.includes(folder) ? absent : kept, "ok"];
      });
    }

    function drawStatus() {
      const [folder, launcher, giveBack] = text().minecraftButtons;
      const rows = [text().columns, ...statusRows()].map(([path, link, files, state]) => [path, link, state, files]);
      return [[
        card(paragraph(`Minecraft: ${HOME}/.minecraft`), paragraph(`${text().activeInstance}: ${active || "-"}`), paragraph(text().launcher(LAUNCHER))),
        card(table("app__table", rows)),
        make("div", "app__space"),
        row("app__acts app__acts--even",
          button("folder", "▤", folder, onlyInProgram), button("launcher", "▷", launcher, onlyInProgram),
          active ? button("give-back", "↺", giveBack, () => toggleActive(active)) : null)
      ], explanation(null, "Minecraft", text().tips.status)];
    }

    function drawSystem() {
      const choose = (position) => { options.closes = position === 1; };
      return [[
        menuSetting("after", text().afterPlay, [text().staysOpen, text().closes], Number(options.closes), choose),
        setting("shortcut", text().shortcut, make("span", "app__select", TERMINAL), { run: onlyInProgram }),
        make("div", "app__space"),
        row("app__acts app__acts--even",
          button("update", "↻", text().lookForUpdate, onlyInProgram), button("guide", "→", text().guide, onlyInProgram),
          button("uninstall", "✕", text().uninstall, onlyInProgram, { look: "app__btn--danger" }))
      ], explanation()];
    }

    function drawAbout() {
      const symbols = ["◇", "!", "✦", "→"];
      return [[
        make("div", "app__landscape app__landscape--sign", make("div", "app__sign")),
        card(make("b", "app__subject", `Elo ${version()}`), ` · GPL-3.0 · ~/.elo`, paragraph(text().about)),
        card(paragraph(text().promises.map((promise) => `✓ ${promise}`).join("  "))),
        make("div", "app__space"),
        row("app__acts app__acts--even", ...text().aboutButtons.map((label, i) => button(`about-${i}`, symbols[i], label, onlyInProgram)))
      ]];
    }

    function drawHelp() {
      const uses = (title, rows) => card(make("h4", "", title), table("app__keys", rows));
      return {
        title: text().help, section: 4,
        body: [make("div", "app__columns app__columns--even",
          well(heading(text().howItWorks), ...text().steps.map((step, i) => card(row("app__step", make("b", "app__subject", String(i + 1)), paragraph(step)))),
            make("div", "app__space"), row("app__acts", button("guide", "→", text().guide, onlyInProgram, { look: "app__btn--wide" }))),
          well(uses(text().keyboard, text().keyUses), uses(text().mouse, text().mouseUses)))]
      };
    }

    // ── dialogs ─────────────────────────────────────────────────────

    const actions = (...buttons) => row("app__acts", ...buttons);
    const cancelButton = () => button("cancel", text().cancel, "", close);

    function notice(title, message) {
      ask(() => ({ title, body: [well(paragraph(message)), actions(button("accept", "✓", text().ok, close, { look: "app__btn--main" }))] }), "accept");
    }

    function question(title, body, accept, run) {
      ask(() => ({ title, body: [well(...body()), actions(button("accept", "✓", accept(), run, { look: "app__btn--main" }), cancelButton())] }), "accept");
    }

    // A field with options opens a menu, and one without them is typed.
    function drawField({ label, tip, state, options: names }, i) {
      const id = `field:${i}`;
      const value = names ? names[state.value] : state.value;
      const node = make("div", `app__field ${names ? "" : "is-typed"}`, make("span", "", label), make("b", names ? "app__select" : "", value));
      if (!names) return reach(id, node, { label: `${label}: ${value}`, purpose: tip, typing: state });
      return reach(id, node, { label: `${label}: ${value}`, purpose: tip, run: () => openMenu(id, names, state.value, (position) => { state.value = position; }) });
    }

    function form(title, accept, fields, submit) {
      ask(() => {
        const drawn = fields().map(drawField);
        const chosen = targets.find((target) => target.id === (chosenIn("field") || "field:0"));
        return {
          title: title(),
          body: [...drawn, well(make("p", "app__tip", chosen.purpose)), actions(button("accept", "✓", accept(), submit, { look: "app__btn--main" }), cancelButton())]
        };
      }, "field:0");
    }

    const canBeNamed = (name) => /^[A-Za-z0-9_-]+$/.test(name) && !named(name);

    function add(instance) {
      library.push(instance);
      if (pages.at(-1).draw === drawInstances) {
        pages.at(-1).focus = `instance:${instance.name}`;
        pages.at(-1).chosen.instance = pages.at(-1).focus;
      }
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
    function playInstance(instance) {
      const { name, version: minecraft, loader } = instance;
      const wanted = () => {
        const game = `Minecraft ${minecraft}`;
        return LOADER_NAMES[loader] ? text().withLoader(game, LOADER_NAMES[loader]) : game;
      };
      const body = () => {
        const inLauncher = paragraph(`${text().opens(LAUNCHER)} ${text().whatToChoose(wanted())}`);
        return name === active ? [inLauncher] : [paragraph(text().confirmActivation(name)), inLauncher];
      };
      question(name, body, () => text().play, () => {
        overlays = [];
        active = name;
        instance.wasPlayed = true;
        if (options.closes) pages = [];
      });
    }

    function askToCreate() {
      const target = newTarget({ version: "", loader: "vanilla" });
      const settings = { value: 0 };
      const fields = () => [...target.fields(), { label: text().settingsField, tip: text().tips.gameSettings, state: settings, options: text().settingsToStart }];
      form(() => text().create, () => text().save, fields, () => {
        const instance = target.read();
        if (canBeNamed(instance.name) && instance.version) add({ ...instance, worlds: 0, addons: [], content: [OPTIONS] });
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
      form(() => text().duplicate, () => text().continue, fields, () => askToCopy({ ...original, name: name.value, wasPlayed: false }, () => []));
    }

    function askToCopy(copy, notes) {
      if (!canBeNamed(copy.name)) return;
      question(copy.name, () => [
        paragraph(text().confirmCopy(copy.name, totalOf(copy.content))),
        paragraph(text().copied),
        contentTable(copy.content),
        ...notes(),
        paragraph(text().originalsStay)
      ], () => text().copy, () => add(copy));
    }

    // Everything that is done now and then, by what the user wants.
    function askForMore(instance) {
      const { tips } = text();
      const isActive = instance.name === active;
      const hasAddons = instance.addons.length > 0;
      const forAddons = (entry) => (hasAddons ? [entry] : []);
      const groups = [
        [
          ...forAddons(["update", "↻", text().updateAddons, tips.updateAddons, onlyInProgram]),
          ["file", "↓", text().addFile, tips.addFile, onlyInProgram],
          ["version", "▣", text().changeVersion, tips.changeVersion, onlyInProgram]
        ],
        [
          ...forAddons(["check", "⌕", text().checkProblems, tips.checkProblems, onlyInProgram]),
          ...forAddons(["clean", "≡", text().cleanUp, tips.cleanUp, onlyInProgram])
        ],
        [
          isActive
            ? ["activate", "○", text().deactivate, tips.deactivate, () => toggleActive(instance.name)]
            : ["activate", "●", text().activate, tips.activate, () => toggleActive(instance.name)],
          ["icon", "◩", text().changeIcon, tips.icon, onlyInProgram],
          ["duplicate", "⧉", text().duplicate, tips.duplicate, () => askToDuplicate(instance)],
          ["export", "↑", text().export, tips.export, () => askWhereToExport(instance)],
          ["delete", "✕", text().removeInstance, "", onlyInProgram]
        ]
      ];
      ask(() => {
        const drawn = groups.map((entries, i) => (entries.length ? well(make("h4", "", text().groups[i]), ...entries.map(([id, symbol, label, tip, run]) => {
          const node = make("div", `app__entry ${id === "delete" ? "app__entry--danger" : ""}`, make("span", "app__symbol", symbol), label);
          return reach(`more:${id}`, node, { label, purpose: tip, run });
        })) : null));
        const { purpose = "" } = focused() || {};
        return { title: `${instance.name} · ${text().moreOptions}`, isWide: true, body: [make("div", "app__groups", ...drawn), well(make("p", "app__tip", purpose))] };
      }, hasAddons ? "more:update" : "more:file");
    }

    function askWhereToExport(instance) {
      const runs = [() => askToExport(instance, true), () => askToExport(instance, false), onlyInProgram];
      ask(() => ({
        title: text().export,
        body: [well(...text().exports.map((label, i) => reach(`export:${i}`, make("div", "app__entry", label), { label, run: runs[i] })))]
      }), "export:0");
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
      const fields = () => [{ label: text().whereToSave, tip: text().tips.path, state: path }, ...(isComplete ? [] : audience())];
      form(() => text().export, () => text().continue, fields, () => {
        const isLeft = ([name]) => name === "saves" && !worlds.value || name === "options.txt" && !settings.value || name === "servers.dat" && !personal.value;
        const left = instance.content.filter(isLeft).map(([name]) => name);
        const content = instance.content.filter((entry) => !isLeft(entry));
        const file = path.value.replace(/^~/, HOME);
        question(text().export, () => [
          paragraph(text().confirmExport(file, totalOf(content))),
          paragraph(text().contents),
          contentTable(content),
          ...(isComplete || !settings.value ? [] : [paragraph(text().withSettings)]),
          ...(left.length ? [paragraph(text().leftOut(left.join(", ")))] : []),
          paragraph(isComplete ? text().completeWarning : text().settingsWarning)
        ], () => text().export, () => finish(text().saved(file)));
      });
    }

    // ── drawing ─────────────────────────────────────────────────────

    // These are only for the mouse: the keys of the program do the same.
    function control(name, symbol, run) {
      const node = make("button", `app__ctl app__ctl--${name}`, symbol);
      node.type = "button";
      node.tabIndex = -1;
      node.addEventListener("click", run);
      return node;
    }

    const titleBar = (title, ...controls) => make("header", "app__bar", make("span", "", title), make("span", "app__ctls", ...controls));

    function hintsOf(page) {
      const { hints } = text();
      const target = focused() || {};
      const isListed = page.opens && listOf(target.id || "");
      const use = isListed ? hints.open : hints.choose;
      const shown = [
        hints.move, target.turn ? hints.change : use, page.plays && hints.play, page.sorts && hints.sort,
        target.tip && hints.explain, !isHome() || overlays.length ? hints.back : ""
      ];
      return make("footer", "app__hints", shown.filter(Boolean).join(" · "));
    }

    function drawWindow(page, isBelow) {
      const mark = isBelow ? "◇" : "◆";
      const body = make("div", "app__body", ...page.body);
      const goBack = isHome() ? reset : goHome;
      const { tip } = focused() || {};
      const controls = isHome() ? [] : [
        tip ? control("explain", "i", explain) : null, control("min", "-", () => { isMinimized = true; }), control("max", "+", () => { isSmall = !isSmall; })
      ];
      const node = make("div", "app__window", titleBar(`${mark} ${page.title}`, ...controls, control("close", "x", goBack)), page.tabs || null, body, isBelow ? make("footer", "app__hints") : hintsOf(page));
      node.classList.toggle("app__window--home", isHome());
      node.classList.toggle("is-small", isSmall && !isHome());
      return node;
    }

    function drawHotbar(section) {
      const slots = SECTIONS.map(([name, , open], i) => {
        const node = make("div", "app__slot", make("i", "", String(i + 1)), icon(ICONS[name]), make("span", "", text()[name]));
        node.classList.toggle("is-open", i === section);
        return reach(`slot:${i}`, node, { run: open, label: text()[name] });
      });
      const node = make("nav", "app__hotbar", ...slots);
      const hasFocus = listOf(place().focus) === "slot";
      node.classList.toggle("is-sunk", !isHome() && !hasFocus && !isMinimized);
      node.classList.toggle("is-short", !options.names);
      return node;
    }

    function drawDialog(dialog) {
      return make("div", `app__dialog ${dialog.isWide ? "app__dialog--wide" : ""}`,
        titleBar(`◆ ${dialog.title}`, control("close", "x", close)), make("div", "app__body", ...dialog.body), hintsOf(dialog));
    }

    const drawToast = () => make("div", "app__toast", make("b", "app__subject", text().done), paragraph(toast));

    // What is below a dialog keeps its own focus.
    function drawBelow(count, draw) {
      const kept = overlays;
      overlays = kept.slice(0, count);
      targets = [];
      const drawn = draw();
      overlays = kept;
      return drawn;
    }

    function drawApp() {
      const kept = overlays.length;
      const world = make("div", "app__world");
      const page = drawBelow(0, () => {
        const drawn = pages.at(-1).draw();
        const window = isMinimized ? null : drawWindow(drawn, kept > 0);
        world.append(...[isHome() ? make("div", "app__sign") : null, window, drawHotbar(drawn.section || 0)].filter(Boolean));
        return drawn;
      });
      world.classList.toggle("app__world--home", isHome());
      if (kept) world.append(...drawOverlays());
      if (toast) world.append(drawToast());
      return { node: make("div", "app", world), page };
    }

    // A menu shows the dialog of its field too.
    function drawOverlays() {
      const top = overlays.length - 1;
      const isMenu = (position) => position >= 0 && drawBelow(position + 1, () => Boolean(overlays[position].draw().rows));
      const hasMenu = isMenu(top);
      const dialogs = overlays.map((_, position) => position).filter((position) => !isMenu(position));
      const shown = dialogs.length ? [make("div", "app__shade"), drawBelow(dialogs.at(-1) + 1, () => drawDialog(place().draw()))] : [];
      if (!hasMenu) return shown;
      targets = [];
      const menu = place().draw();
      const node = make("div", "app__menu", ...menu.rows);
      node.dataset.below = menu.below;
      return [...shown, node];
    }

    function drawShell() {
      const caret = make("span", "tui__caret");
      const prompt = () => make("span", "prompt", "$ ");
      if (!output) return make("div", "shell", make("p", "shell__line", prompt(), typed, caret));
      return make("div", "shell", make("p", "shell__line", prompt(), typed), make("pre", "shell__out", output()), make("p", "shell__line", prompt(), caret));
    }

    function announcement() {
      if (toast) return toast;
      if (focused()) return focused().label;
      return output ? output() : typed;
    }

    function show() {
      targets = [];
      screen.replaceChildren(isOpen() ? drawApp().node : drawShell());
    }

    // The parts are new after each drawing, so where they were rolled to is kept here.
    function draw() {
      const rolled = () => [...screen.querySelectorAll(".app__body, .app__well, .app__list, .app__tiles, .app__menu")];
      const titleOf = () => (screen.querySelector(".app__tab.is-open") || screen.querySelector(".app__bar span") || screen).textContent;
      const [title, tops] = [titleOf(), rolled().map((node) => node.scrollTop)];
      show();
      // What had the focus may be gone, such as the button that gave the files back.
      if (isOpen() && !focused()) {
        place().focus = (targets.find(({ id }) => !["tab", "slot"].includes(listOf(id))) || targets[0]).id;
        show();
      }
      if (titleOf() === title) rolled().forEach((node, i) => { node.scrollTop = tops[i] || 0; });
      placeMenu();
      if (focused()) reveal(focused().node);
      live.textContent = root.classList.contains("is-playing") ? "" : announcement();
    }

    // A menu goes below its field, or above it where there is no space.
    function placeMenu() {
      const menu = screen.querySelector(".app__menu");
      if (!menu) return;
      const fields = [...screen.querySelectorAll("[data-id]")];
      const field = fields.filter((node) => node.dataset.id === menu.dataset.below).at(-1);
      if (!field) return;
      const anchor = field.querySelector(".app__select") || field;
      const [world, from, size] = [screen.querySelector(".app__world"), anchor, menu].map((node) => node.getBoundingClientRect());
      const below = from.bottom - world.top;
      const hasSpace = below + size.height <= world.height;
      menu.style.left = `${Math.max(0, Math.min(from.left - world.left, world.width - size.width - 4))}px`;
      menu.style.top = `${hasSpace ? below : Math.max(0, Math.min(from.top - world.top - size.height, world.height - size.height))}px`;
      menu.style.minWidth = `${from.width}px`;
    }

    // scrollIntoView would also move the page of the visitor.
    function reveal(node) {
      for (let box = node.parentElement; box !== screen; box = box.parentElement) {
        const [inner, outer] = [node.getBoundingClientRect(), box.getBoundingClientRect()];
        if (inner.bottom > outer.bottom) box.scrollTop += inner.bottom - outer.bottom + 8;
        if (inner.top < outer.top) box.scrollTop -= outer.top - inner.top + 8;
      }
    }

    // ── keys ────────────────────────────────────────────────────────

    function statusLines() {
      const lines = [text().columns, ...statusRows()].map(([path, link, files, state]) => `${path.padEnd(16)} ${link.padEnd(20)} ${files.padEnd(14)} ${state}`);
      return [`Minecraft: ${HOME}/.minecraft`, `${text().activeInstance}: ${active}`, ...lines].join("\n");
    }

    function run() {
      const command = typed.trim();
      if (command === LAUNCH) openHome();
      if (command === STATUS) output = statusLines;
      if (!output) typed = "";
    }

    // The arrows go to what is on that side. From outside, a list is one thing, and leads to its chosen row.
    function move(key) {
      const from = focused();
      const [list, start] = [listOf(from.id), from.node.getBoundingClientRect()];
      const nearest = (isWanted, farAside = 24) => {
        const found = targets.filter((target) => target !== from && isWanted(listOf(target.id), target.node))
          .map((target) => [distanceTo(key, start, target.node.getBoundingClientRect(), farAside), target]).filter(([distance]) => distance !== null);
        return found.sort(([first], [second]) => first - second).map(([, target]) => target)[0];
      };
      const isSideways = key === "ArrowLeft" || key === "ArrowRight";
      const isElsewhere = (other) => other !== "slot" && (!list || other !== list);
      const columns = from.node.closest(".app__columns");
      const isBeside = (other, node) => other !== list && node.closest(".app__columns") === columns;
      // Only a list, where up and down stay inside, leads to what is at its side and at another height.
      const next = (list && nearest((other) => other === list)) || nearest(isElsewhere)
        || (isSideways ? list && columns && nearest(isBeside, Infinity) : nearest((other) => other === "slot"));
      if (!next) return;
      const other = listOf(next.id);
      const remembered = other && other !== list && targets.find((target) => target.id === entranceOf(other));
      focusOn((remembered || next).id);
    }

    function entranceOf(list) {
      if (list === "slot") return `slot:${Math.max(0, SECTIONS.findIndex((_, i) => screen.querySelectorAll(".app__slot")[i].classList.contains("is-open")))}`;
      if (list === "tab" && place().tab !== undefined) return `tab:${place().tab}`;
      return chosenIn(list);
    }

    // Tab goes through everything in the order of reading, and through a list only once, except for fields.
    function walk(step) {
      const list = listOf(place().focus);
      const isStop = ({ id }) => {
        const other = listOf(id);
        if (!other || other === "field" || id === place().focus) return true;
        if (other === list) return false;
        const entrance = targets.some((target) => target.id === entranceOf(other)) ? entranceOf(other) : targets.find((target) => listOf(target.id) === other).id;
        return id === entrance;
      };
      const stops = targets.filter(isStop);
      const at = stops.findIndex((target) => target.id === place().focus);
      focusOn(stops[(at + step + stops.length) % stops.length].id);
    }

    function arrow(key) {
      const { turn } = focused() || {};
      if (turn && (key === "ArrowLeft" || key === "ArrowRight")) {
        turn(key);
        return;
      }
      move(key);
    }

    function explain() {
      const { label, title, tip } = focused() || {};
      if (tip) notice(title || label, tip);
    }

    function goBack() {
      if (overlays.length) {
        close();
        return;
      }
      if (pages.length > 1) pages.pop();
    }

    // Enter goes from a field to the next one, and then to the answer.
    function choose() {
      const target = focused();
      if (!target) return;
      if (target.typing) walk(1);
      else if (target.run) target.run();
    }

    function openSection(position) {
      if (!overlays.length) SECTIONS[position][2]();
    }

    const inApp = {
      Enter: choose,
      Escape: goBack,
      ArrowUp: () => arrow("ArrowUp"),
      ArrowDown: () => arrow("ArrowDown"),
      ArrowLeft: () => arrow("ArrowLeft"),
      ArrowRight: () => arrow("ArrowRight"),
      Tab: () => walk(1),
      BackTab: () => walk(-1),
      i: explain,
      h: () => { options.names = !options.names; },
      t: () => window.ELO_THEME.toggle(),
      x: () => (overlays.length ? close() : goHome()),
      q: () => { if (!overlays.length) reset(); },
      ...Object.fromEntries(SECTIONS.map((_, i) => [String(i + 1), () => openSection(i)]))
    };

    const inShell = {
      Enter: run,
      Escape: reset,
      Backspace: () => { typed = typed.slice(0, -1); }
    };

    function typeInField(key) {
      const { typing: field } = focused() || {};
      if (!field || key.length > 1 && key !== "Backspace") return null;
      return () => { field.value = key === "Backspace" ? field.value.slice(0, -1) : field.value + key; };
    }

    function actionFor(key) {
      if (!isOpen()) return inShell[key] || (key.length === 1 ? () => { typed += key; } : null);
      const ofPage = overlays.length ? {} : drawApp().page.keys || { p: isHome() ? () => playInstance(lastPlayed()) : null };
      draw();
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
        const isDone = !until || place().focus === until;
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
