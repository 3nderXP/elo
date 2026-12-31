(function () {
  "use strict";

  // Progressive enhancement. The page is complete without this file: every
  // layout below also works static, for reduced motion or a blocked script.
  var gsap = window.gsap;
  var ScrollTrigger = window.ScrollTrigger;
  var root = document.documentElement;
  var relink = document.querySelector("[data-relink]");
  var goToStep = null;
  var pins = {};
  var lenis = null;

  function $(sel, scope) {
    return (scope || document).querySelector(sel);
  }

  function $$(sel, scope) {
    return Array.prototype.slice.call((scope || document).querySelectorAll(sel));
  }

  function setStep(step) {
    if (!relink || relink.getAttribute("data-step") === String(step)) return;
    relink.setAttribute("data-step", step);
    markStep(step);
  }

  function markStep(step) {
    $$("[data-step-item]", relink).forEach(function (item) {
      var on = item.getAttribute("data-step-item") === String(step);
      item.classList.toggle("is-on", on);
      $("[data-step-go]", item).setAttribute("aria-pressed", on ? "true" : "false");
    });
  }

  if (relink) {
    markStep(relink.getAttribute("data-step"));
    $$("[data-step-go]", relink).forEach(function (button) {
      button.addEventListener("click", function () {
        var step = Number(button.getAttribute("data-step-go"));
        if (goToStep) goToStep(step);
        else setStep(step);
      });
    });
  }

  // Swiped by hand, the tunnel still moves its minecart.
  var dig = $("[data-dig]");
  var track = $("[data-dig-track]");
  var cart = $("[data-dig-cart]");
  if (track && cart) {
    track.addEventListener("scroll", function () {
      var range = track.scrollWidth - track.clientWidth;
      if (range <= 0 || dig.classList.contains("is-pinned")) return;
      var room = dig.clientWidth - cart.offsetWidth - 80;
      cart.style.transform = "translateX(" + (track.scrollLeft / range) * room + "px)";
    }, { passive: true });
  }

  // Level: kept in the browser, one more for each page load that fills the bar.
  var LEVEL_KEY = "elo.level";
  var levelOut = $("[data-level]");
  var level = readLevel();
  var levelled = false;

  function readLevel() {
    try {
      var stored = Number(window.localStorage.getItem(LEVEL_KEY));
      return Number.isSafeInteger(stored) && stored > 0 ? stored : 0;
    } catch (err) {
      return 0;
    }
  }

  function showLevel() {
    if (!levelOut) return;
    levelOut.textContent = level;
    levelOut.hidden = level === 0;
  }

  function levelUp() {
    if (levelled) return false;
    levelled = true;
    // Read again: another tab may have levelled up since this one loaded.
    level = Math.max(level, readLevel()) + 1;
    try {
      window.localStorage.setItem(LEVEL_KEY, String(level));
    } catch (err) {
      // Storage blocked: the level still counts for this visit.
    }
    showLevel();
    return true;
  }

  showLevel();

  if (!gsap || !ScrollTrigger) return;

  var BAR = 59;
  var HOTBAR = 88;

  // ScrollTrigger keeps the value it finds first, and the smooth scroll of the browser would
  // then work against Lenis.
  root.style.scrollBehavior = "auto";
  gsap.registerPlugin(ScrollTrigger);
  ScrollTrigger.config({ ignoreMobileResize: true });

  // XP bar over the hotbar: how far down the player has dug. It is full on
  // reaching the installation, which is the goal: the wall and the footer come after it.
  gsap.fromTo("[data-xp]", { scaleX: 0 }, {
    scaleX: 1,
    ease: "none",
    scrollTrigger: { start: 0, endTrigger: "#install", end: "top 80px", scrub: true }
  });

  // Pieces jump out, tumble and fall, like the orbs of a broken XP bottle. They cover the width of
  // the host, or of `from` inside it.
  function spill(host, options) {
    var random = gsap.utils.random;
    var layer = document.createElement("span");
    layer.className = "orbs " + (options.name || "");
    layer.setAttribute("aria-hidden", "true");
    if (options.from) {
      layer.style.left = options.from.offsetLeft + "px";
      layer.style.width = options.from.offsetWidth + "px";
    }
    host.appendChild(layer);

    var show = gsap.timeline({ onComplete: function () { layer.remove(); } });
    for (var i = 0; i < options.count; i += 1) {
      var orb = document.createElement("i");
      var delay = random(0, options.spread);
      var rise = random(0.35, 0.6);
      var fall = random(0.5, 0.8);
      orb.style.left = random(2, 98) + "%";
      layer.appendChild(orb);
      show.set(orb, { scale: random([0.5, 0.75, 1, 1.25]), autoAlpha: 1 }, delay)
        .to(orb, { x: random(-options.across, options.across), duration: rise + fall, ease: "none" }, delay)
        .to(orb, { y: random(-options.up, -options.up / 3), duration: rise, ease: "power2.out" }, delay)
        .to(orb, { y: 40, duration: fall, ease: "power2.in" }, delay + rise)
        .to(orb, { autoAlpha: 0, duration: 0.2 }, delay + rise + fall - 0.2);
    }
  }
  window.ELO_SPILL = spill;

  function burst() {
    var bar = $(".xp");
    var hotbar = $(".hotbar");
    if (!bar || !hotbar) return;
    gsap.fromTo(bar, { filter: "brightness(2.2)" }, { filter: "brightness(1)", duration: 0.7, clearProps: "filter" });
    spill(hotbar, { count: 34, spread: 0.45, across: 110, up: 210 });
    if (window.ELO_SOUND) window.ELO_SOUND.play("xp", true);
  }

  ScrollTrigger.create({
    trigger: "#install", start: "top 80px",
    onEnter: function () {
      // The burst and its chime are the reward for a level, so no level, no show.
      if (!levelUp() || !root.classList.contains("has-motion")) return;
      if (levelOut) {
        gsap.fromTo(levelOut, { xPercent: -50, x: 0, scale: 2.2 }, { scale: 1, duration: 0.6, ease: "back.out(3)", clearProps: "transform" });
      }
      burst();
    }
  });

  // How much of the scroll the video took without moving the hero.
  function neverHeld() { return 0; }
  var heldBy = neverHeld;

  var media = gsap.matchMedia();

  media.add("(prefers-reduced-motion: no-preference)", function () {
    root.classList.add("has-motion");

    if (window.Lenis) {
      // A low lerp is a heavy page: it takes a while to start, and glides for about two seconds.
      lenis = new window.Lenis({ lerp: 0.045, autoRaf: false });
      lenis.on("scroll", ScrollTrigger.update);
      gsap.ticker.lagSmoothing(0);
    }
    function raf(time) {
      if (lenis) lenis.raf(time * 1000);
    }
    gsap.ticker.add(raf);

    // While it glides, Lenis ignores the scrollbar and the keyboard, and the page would go
    // back and forth between the two. Whoever scrolls by hand wins.
    function giveWay() {
      if (!lenis || lenis.isScrolling !== "smooth") return;
      if (Math.abs(window.scrollY - lenis.animatedScroll) > 2) lenis.reset();
    }
    window.addEventListener("scroll", giveWay, { passive: true });

    function onAnchor(event) {
      var link = event.target.closest && event.target.closest('a[href^="#"]:not(.skip-link)');
      if (!link || !lenis || event.defaultPrevented) return;
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      var target = document.getElementById(link.getAttribute("href").slice(1));
      if (!target) return;
      event.preventDefault();
      history.pushState(null, "", link.getAttribute("href"));
      // Lenis already honours the scroll-padding-top of the page.
      // A pinned section is best seen from the moment it locks.
      var pin = pins[target.id];
      lenis.scrollTo(target.id === "top" ? 0 : pin ? pin.start + 2 : target, { duration: 1.3 });
      // Keep keyboard order in step with the view, as a native jump would.
      target.setAttribute("tabindex", "-1");
      target.focus({ preventScroll: true });
    }
    document.addEventListener("click", onAnchor);

    // Hero: far layers trail behind the ground, the sign lifts away. They wait while the video holds it.
    var depth = gsap.timeline({ paused: true, defaults: { ease: "none", duration: 1 } });
    $$("[data-depth]").forEach(function (layer) {
      depth.to(layer, { y: 420 * Number(layer.getAttribute("data-depth")) }, 0);
    });
    depth.to(".sign", { y: 90 }, 0);
    function sink(trigger) {
      depth.progress(gsap.utils.clamp(0, 1, (trigger.scroll() - heldBy(trigger.scroll())) / $(".hero").offsetHeight));
    }
    ScrollTrigger.create({ trigger: "#top", start: "top top", end: "bottom top", onUpdate: sink, onRefresh: sink });

    // Compare: one row after the other.
    gsap.from("#compare tbody tr", {
      autoAlpha: 0, x: -24, duration: 0.45, ease: "power2.out", stagger: 0.12, clearProps: "all",
      scrollTrigger: { trigger: "#compare .versus", start: "top 72%", once: true }
    });

    // Requirements: the scroll crafts Elo, one ingredient at a time, and
    // scrolling back takes the recipe apart. Done once the section is in place.
    gsap.timeline({
      scrollTrigger: { trigger: "[data-craft]", start: "top 90%", endTrigger: "#requirements", end: "top 80px", scrub: 0.3 }
    })
      .from(".craft__in > *", { autoAlpha: 0, y: -70, rotation: -25, duration: 1, ease: "power1.in", stagger: 0.7 })
      .from(".craft__arrow path", { opacity: 0.2, duration: 0.8, ease: "none" })
      .from(".craft__out img", { scale: 0, duration: 1.4, ease: "back.out(2)" });

    gsap.from(".faq .qa", {
      autoAlpha: 0, x: 60, duration: 0.45, ease: "power3.out", stagger: 0.07, clearProps: "all",
      scrollTrigger: { trigger: ".faq", start: "top 76%", once: true }
    });

    gsap.from("[data-final] > *", {
      autoAlpha: 0, y: 50, duration: 0.6, ease: "power3.out", stagger: 0.08, clearProps: "all",
      scrollTrigger: { trigger: "[data-final]", start: "top 68%", once: true }
    });

    return function () {
      root.classList.remove("has-motion");
      document.removeEventListener("click", onAnchor);
      window.removeEventListener("scroll", giveWay);
      gsap.ticker.remove(raf);
      if (lenis) lenis.destroy();
      lenis = null;
    };
  });

  // A held section stays on screen while the page scrolls past it. It is sticky, and not
  // moved by a script, because the scrollbar moves the page before a script can follow.
  function hold(section, measure) {
    function apply() {
      var size = measure();
      section.parentNode.style.setProperty("--hold-top", size.top + "px");
      section.parentNode.style.setProperty("--hold-scroll", size.scroll + "px");
    }
    apply();
    ScrollTrigger.addEventListener("refreshInit", apply);
    return function release() {
      ScrollTrigger.removeEventListener("refreshInit", apply);
      section.parentNode.removeAttribute("style");
      section.classList.remove("is-pinned");
    };
  }

  // Video: the scroll takes the window out of its place in the hero, makes it the screen of a cinema, and
  // takes it back. It changes the width and not the scale, because the player chooses its quality by its size.
  var CINEMA = { open: 480, stay: 420, back: 320 };

  media.add("(prefers-reduced-motion: no-preference) and (min-width: 1001px) and (min-height: 600px)", function () {
    var hero = $(".hero");
    var reel = $("[data-reel]", hero);
    var show = $("[data-reel-window]", reel);
    var screen = $("[data-reel-screen]", reel);
    var floor = 0;
    var place = { top: 0, start: 0, x: 0, y: 0, small: 0, large: 0 };
    var length = CINEMA.open + CINEMA.stay + CINEMA.back;

    // Without the scroll, which moves what is sticky.
    function middleOf(element) {
      var middle = { x: element.offsetWidth / 2, y: element.offsetHeight / 2 };
      for (var at = element; at !== hero; at = at.offsetParent) {
        middle.x += at.offsetLeft;
        middle.y += at.offsetTop;
      }
      return middle;
    }

    function measure() {
      var frame = { width: show.offsetWidth - screen.offsetWidth, height: show.offsetHeight - screen.offsetHeight };
      var room = { width: root.clientWidth - 64, height: window.innerHeight - BAR - HOTBAR - 24 };
      place.small = reel.offsetWidth;
      place.large = Math.round(Math.max(place.small, Math.min(room.width, (room.height - frame.height) * 16 / 9 + frame.width)));
      reel.style.height = Math.round((place.small - frame.width) * 9 / 16 + frame.height) + "px";

      var middle = middleOf(reel);
      var target = BAR + (window.innerHeight - BAR - HOTBAR) / 2;
      place.top = Math.round(Math.min(BAR, target - middle.y));
      place.x = root.clientWidth / 2 - middle.x;
      place.y = target - middle.y - place.top;
      // The ground goes down to the end of the screen, or the page would show below the hero.
      floor = Math.max(0, window.innerHeight - place.top - (hero.offsetHeight - floor));
      hero.style.setProperty("--floor", floor + "px");
      return { top: place.top, scroll: length };
    }

    // The large window has its close button, also before the video plays.
    function markOpen(trigger) {
      var at = trigger.progress * length;
      reel.classList.toggle("is-open", at > CINEMA.open / 2 && at < length - CINEMA.back / 2);
    }

    hero.classList.add("is-pinned");
    gsap.set(show, { xPercent: -50, yPercent: -50 });
    var release = hold(hero, measure);
    var film = gsap.timeline({
      scrollTrigger: {
        trigger: hero.parentNode,
        start: function () { return hero.parentNode.offsetTop - place.top; },
        end: function () { return "+=" + length; },
        scrub: true, invalidateOnRefresh: true, onUpdate: markOpen, onRefresh: markOpen
      }
    });
    function resize(size) {
      return {
        width: function () { return place[size]; },
        x: function () { return size === "large" ? place.x : 0; },
        y: function () { return size === "large" ? place.y : 0; }
      };
    }
    film.fromTo(show, resize("small"), Object.assign(resize("large"), { duration: CINEMA.open, ease: "power2.inOut" }), 0)
      .fromTo("[data-dark]", { opacity: 0 }, { opacity: 0.88, duration: CINEMA.open, ease: "power1.in" }, 0)
      .fromTo(show, { "--lit": 0 }, { "--lit": 1, duration: CINEMA.open * 0.7, ease: "none" }, CINEMA.open * 0.3)
      .fromTo("[data-reel-play]", { scale: 0.8 }, { scale: 1.25, duration: CINEMA.open * 0.5, ease: "back.out(3)" }, CINEMA.open * 0.6)
      .to(show, Object.assign(resize("small"), { duration: CINEMA.back, ease: "power2.inOut" }), CINEMA.open + CINEMA.stay)
      .to("[data-dark]", { opacity: 0, duration: CINEMA.back, ease: "power1.out" }, "<")
      .to(show, { "--lit": 0, duration: CINEMA.back, ease: "none" }, "<")
      .to("[data-reel-play]", { scale: 0.8, duration: CINEMA.back, ease: "none" }, "<");

    heldBy = function (scroll) {
      return gsap.utils.clamp(0, film.scrollTrigger.end - film.scrollTrigger.start, scroll - film.scrollTrigger.start);
    };
    pins.video = { get start() { return film.scrollTrigger.start + CINEMA.open + CINEMA.stay / 3; } };

    // Who presses play in the small window also gets the large one. main.js prevented the link, unless
    // it opens in another tab.
    function onPlay(event) {
      if (!lenis || !event.defaultPrevented || !event.target.closest("[data-video]")) return;
      lenis.scrollTo(pins.video.start, { duration: 1.1 });
    }
    document.addEventListener("click", onPlay);

    // The window is small at both ends of its scroll. Closing goes to the one that does not make it grow first.
    function onClose() {
      if (!reel.classList.contains("is-open")) return;
      var trigger = film.scrollTrigger;
      var to = trigger.progress * length < CINEMA.open ? trigger.start : trigger.end;
      if (lenis) lenis.scrollTo(to, { duration: 0.9 });
      else window.scrollTo(0, to);
    }
    var close = $("[data-reel-stop]", reel);
    close.addEventListener("click", onClose);

    return function () {
      document.removeEventListener("click", onPlay);
      close.removeEventListener("click", onClose);
      reel.classList.remove("is-open");
      delete pins.video;
      heldBy = neverHeld;
      release();
      hero.style.removeProperty("--floor");
      reel.style.height = "";
    };
  });

  // Tunnel: vertical scroll drives the track sideways. Smaller screens swipe it.
  media.add("(prefers-reduced-motion: no-preference) and (min-width: 861px) and (min-height: 600px)", function () {
    if (!dig || !track || !cart) return;

    track.scrollLeft = 0;
    cart.style.transform = "";
    dig.classList.add("is-pinned");
    if (dig.scrollHeight > dig.clientHeight + 1) {
      dig.classList.remove("is-pinned");
      return;
    }
    function distance() {
      return Math.max(0, track.scrollWidth - dig.clientWidth);
    }
    var release = hold(dig, function () { return { top: BAR, scroll: distance() }; });
    var trigger = {
      trigger: dig.parentNode, start: "top " + BAR, end: function () { return "+=" + distance(); },
      scrub: true, invalidateOnRefresh: true
    };
    var tunnel = gsap.timeline({ defaults: { ease: "none" }, scrollTrigger: trigger })
      .to(track, { x: function () { return -distance(); } }, 0)
      .to(cart, { x: function () { return dig.clientWidth - cart.offsetWidth - 80; } }, 0);
    pins.why = tunnel.scrollTrigger;

    return function () {
      delete pins.why;
      release();
    };
  });

  // Relink: the stage holds still while the scroll walks through the four steps. The
  // animations follow the scroll and not the clock, so nothing makes the reader wait, and
  // every step shows at any speed, forward and back.
  var STEP_SCROLL = [500, 1500, 900, 1100];
  // The end of each step, with everything in place, is for reading.
  var READING = 0.25;

  media.add("(prefers-reduced-motion: no-preference) and (min-height: 600px)", function () {
    if (!relink) return;
    var stage = $(".relink__stage", relink);
    var scenes = [];
    var sceneTime = 0;

    function spare() {
      return window.innerHeight - BAR - HOTBAR - relink.offsetHeight;
    }
    relink.classList.add("is-pinned");
    // Hold only what fits between the two bars; otherwise the steps stay buttons.
    if (spare() < 0) {
      relink.classList.remove("is-pinned");
      return;
    }

    function top() {
      return Math.round(BAR + Math.max(0, spare()) / 2);
    }
    function scrollBefore(step) {
      return STEP_SCROLL.slice(0, step - 1).reduce(function (sum, length) { return sum + length; }, 0);
    }
    var walk = scrollBefore(STEP_SCROLL.length + 1);

    function endOf(animation) {
      return animation.effect.getComputedTiming().endTime;
    }
    function arrange(step) {
      setStep(step);
      return stage.getAnimations({ subtree: true }).filter(function (animation) {
        return Number.isFinite(endOf(animation));
      });
    }
    // A step always starts from the one before it, also when the scroll comes back.
    function prepare(step) {
      scenes.concat(arrange(Math.max(1, step - 1))).forEach(function (animation) { animation.finish(); });
      scenes = arrange(step);
      scenes.forEach(function (animation) { animation.pause(); });
      sceneTime = Math.max.apply(null, scenes.map(endOf).concat(0));
    }
    function follow(pin) {
      var walked = pin.progress * walk;
      var step = 1;
      while (step < STEP_SCROLL.length && walked >= scrollBefore(step + 1)) step += 1;
      if (Number(relink.getAttribute("data-step")) !== step) prepare(step);
      var part = (walked - scrollBefore(step)) / STEP_SCROLL[step - 1];
      var time = Math.min(1, part / (1 - READING)) * sceneTime;
      scenes.forEach(function (animation) { animation.currentTime = time; });
      relink.style.setProperty("--walked", part);
    }

    prepare(1);
    var release = hold(relink, function () { return { top: top(), scroll: walk }; });
    var pin = ScrollTrigger.create({
      trigger: relink.parentNode, start: function () { return "top " + top(); }, end: "+=" + walk,
      onUpdate: follow,
      onRefresh: follow
    });
    pins.instances = pin;

    goToStep = function (step) {
      var from = pin.start + scrollBefore(step);
      var to = from + STEP_SCROLL[step - 1] * (1 - READING / 2);
      if (!lenis) {
        window.scrollTo(0, to);
        return;
      }
      lenis.scrollTo(from + 1, { immediate: true });
      ScrollTrigger.update();
      lenis.scrollTo(to, { duration: Math.max(0.4, sceneTime / 1000), easing: function (time) { return time; } });
    };
    return function () {
      goToStep = null;
      delete pins.instances;
      scenes.forEach(function (animation) { animation.finish(); });
      release();
      relink.style.removeProperty("--walked");
      setStep(2);
    };
  });

  // Text length changes with the language, and with it every trigger position.
  document.addEventListener("elo:lang", function () {
    ScrollTrigger.refresh();
  });
  if (document.fonts && document.fonts.ready) {
    document.fonts.ready.then(function () {
      ScrollTrigger.refresh();
    });
  }
  $$("details.qa, [data-guide-all]").forEach(function (item) {
    item.addEventListener("toggle", function () {
      ScrollTrigger.refresh();
    });
  });
})();
