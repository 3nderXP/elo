(() => {
  "use strict";

  // Counts visits and a few actions with PostHog, without cookies. docs/specs/website.md lists every
  // event, under "Telemetry". The key only sends events, so it may be public.
  const KEY = "phc_vzgqGmB85F75QAvSYzNqaVL5wPzbVrpXuGzixytZRneQ";
  const API = "https://us.i.posthog.com";
  const LIBRARY = "https://us-assets.i.posthog.com/static/array.js";
  const PRODUCTION = "elomc.netlify.app";
  const UNCOUNTED = "elo.uncounted";
  // Passing by a section does not count as reading it.
  const READING = 1000;

  const waiting = [];
  let client = null;

  function track(name, properties = {}) {
    if (!client) {
      waiting.push([name, properties]);
      return;
    }
    const language = document.documentElement.lang;
    // A click may leave the page, so nothing waits for the next batch.
    client.capture(name, { language, ...properties }, { send_instantly: true, transport: "sendBeacon" });
  }

  // Who maintains the site opens it once with ?eu=1 in each browser, and ?eu=0 counts again.
  function isMaintainer() {
    try {
      const answer = new URLSearchParams(window.location.search).get("eu");
      if (answer === "1") window.localStorage.setItem(UNCOUNTED, "1");
      if (answer === "0") window.localStorage.removeItem(UNCOUNTED);
      return window.localStorage.getItem(UNCOUNTED) === "1";
    } catch {
      return false;
    }
  }

  function load() {
    const script = document.createElement("script");
    script.src = LIBRARY;
    script.crossOrigin = "anonymous";
    script.async = true;
    script.addEventListener("load", () => {
      window.posthog.init(KEY, {
        api_host: API,
        defaults: "2026-08-30",
        cookieless_mode: "always",
        person_profiles: "never",
        enable_heatmaps: true,
        disable_session_recording: true,
        disable_surveys: true
      });
      client = window.posthog;
      waiting.splice(0).forEach(([name, properties]) => track(name, properties));
    });
    document.head.append(script);
  }

  function placeOf(element) {
    const place = element.closest("section[id], header, footer, dialog");
    return place ? place.id || place.localName : "page";
  }

  const isInstall = (command) => /install\.(sh|ps1)/.test(command);

  const chosenSystem = () => document.querySelector("[data-guide] input:checked").value;

  function trackCopy(command, element, way) {
    if (isInstall(command)) track("install_copy", { place: placeOf(element), system: chosenSystem(), way });
    else track("command_copy", { command, way });
  }

  function onClick({ target }) {
    if (!target.closest) return;
    const copy = target.closest("button[data-copy]");
    if (copy) {
      const command = copy.dataset.copy || copy.parentNode.querySelector("[data-copy]").dataset.copy;
      trackCopy(command, copy, "button");
      return;
    }
    const install = target.closest("[data-install]");
    if (install) {
      track("install_open", { place: placeOf(install), asked: install.dataset.install || "own" });
      return;
    }
    const video = target.closest("[data-video], [data-cinema-link]");
    if (video) {
      track("video_open", { place: placeOf(video) });
      return;
    }
    const language = target.closest("[data-lang]");
    if (language) {
      track("language_change", { to: language.dataset.lang });
      return;
    }
    const link = target.closest('a[href^="https://github.com/"]');
    if (link) track("github_click", { page: new URL(link.href).pathname, place: placeOf(link) });
  }

  // Many people select the command by hand instead of using the button.
  function onCopy() {
    const selection = document.getSelection();
    const command = selection.toString().trim();
    if (isInstall(command)) trackCopy(command, selection.anchorNode.parentElement, "selection");
  }

  function trackQuestions() {
    document.querySelectorAll("details.qa").forEach((item) => {
      item.addEventListener("toggle", () => {
        const question = item.querySelector("summary");
        if (item.open) track("question_open", { question: question.dataset.i18n, text: question.textContent });
      });
    });
  }

  // The tour of the terminal plays by itself, and only counts when somebody takes over.
  function trackTerminal() {
    const screen = document.querySelector("[data-tui-screen]");
    const using = new AbortController();
    const onUse = (event) => {
      if (!event.isTrusted || event.key === "Tab") return;
      using.abort();
      track("terminal_use");
    };
    ["click", "keydown"].forEach((type) => screen.addEventListener(type, onUse, { signal: using.signal }));
  }

  function trackSections() {
    const timers = new Map();
    const observer = new IntersectionObserver((entries) => {
      entries.forEach(({ target, isIntersecting }) => {
        clearTimeout(timers.get(target));
        if (!isIntersecting) return;
        timers.set(target, setTimeout(() => {
          observer.unobserve(target);
          track("section_view", { section: target.id });
        }, READING));
      });
    }, { rootMargin: "-50% 0px" });
    document.querySelectorAll("main > section[id]").forEach((section) => observer.observe(section));
  }

  if (isMaintainer() || navigator.globalPrivacyControl || window.location.hostname !== PRODUCTION) return;

  document.addEventListener("click", onClick, true);
  document.addEventListener("copy", onCopy);
  trackQuestions();
  trackTerminal();
  trackSections();
  // After everything on the screen, so it never competes with the page.
  window.addEventListener("load", () => (window.requestIdleCallback || setTimeout)(load), { once: true });
})();
