(function () {
  "use strict";

  // Progressive enhancement. The page is complete without this file: every
  // layout below also works static, for reduced motion or a blocked script.
  var gsap = window.gsap;
  var ScrollTrigger = window.ScrollTrigger;
  var root = document.documentElement;
  var relink = document.querySelector("[data-relink]");
  var goToStep = null;
  // Set while the relink stage is pinned: how far a scroll may go for now.
  var scrollLimit = null;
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

  gsap.registerPlugin(ScrollTrigger);
  ScrollTrigger.config({ ignoreMobileResize: true });

  // XP bar over the hotbar: how far down the player has dug. It is full on
  // reaching the last section, not at the end of the footer.
  gsap.fromTo("[data-xp]", { scaleX: 0 }, {
    scaleX: 1,
    ease: "none",
    scrollTrigger: { start: 0, endTrigger: "#install", end: "top 80px", scrub: true, refreshPriority: -10 }
  });

  // Orbs jump out of the full bar, tumble and fall, like a broken XP bottle.
  function burst() {
    var bar = $(".xp");
    var hotbar = $(".hotbar");
    if (!bar || !hotbar) return;
    var random = gsap.utils.random;
    var layer = document.createElement("span");
    layer.className = "orbs";
    layer.setAttribute("aria-hidden", "true");
    hotbar.appendChild(layer);

    var show = gsap.timeline({ onComplete: function () { layer.remove(); } });
    show.fromTo(bar, { filter: "brightness(2.2)" }, { filter: "brightness(1)", duration: 0.7, clearProps: "filter" }, 0);
    for (var i = 0; i < 34; i += 1) {
      var orb = document.createElement("i");
      var delay = random(0, 0.45);
      var rise = random(0.35, 0.6);
      var fall = random(0.5, 0.8);
      orb.style.left = random(2, 98) + "%";
      layer.appendChild(orb);
      show.set(orb, { scale: random([0.5, 0.75, 1, 1.25]), autoAlpha: 1 }, delay)
        .to(orb, { x: random(-110, 110), duration: rise + fall, ease: "none" }, delay)
        .to(orb, { y: random(-210, -70), duration: rise, ease: "power2.out" }, delay)
        .to(orb, { y: 40, duration: fall, ease: "power2.in" }, delay + rise)
        .to(orb, { autoAlpha: 0, duration: 0.2 }, delay + rise + fall - 0.2);
    }
    if (window.ELO_SOUND) window.ELO_SOUND.play("xp", true);
  }

  ScrollTrigger.create({
    trigger: "#install", start: "top 80px", refreshPriority: -10,
    onEnter: function () {
      // The burst and its chime are the reward for a level, so no level, no show.
      if (!levelUp() || !root.classList.contains("has-motion")) return;
      if (levelOut) {
        gsap.fromTo(levelOut, { xPercent: -50, x: 0, scale: 2.2 }, { scale: 1, duration: 0.6, ease: "back.out(3)", clearProps: "transform" });
      }
      burst();
    }
  });

  var media = gsap.matchMedia();

  media.add("(prefers-reduced-motion: no-preference)", function () {
    root.classList.add("has-motion");

    if (window.Lenis) {
      // A low lerp is a heavy page: it takes a while to start, and glides for about two seconds.
      lenis = new window.Lenis({ lerp: 0.045, autoRaf: false, virtualScroll: holdAtLimit });
      lenis.on("scroll", ScrollTrigger.update);
      gsap.ticker.lagSmoothing(0);
    }
    function holdAtLimit(scroll) {
      var limit = scrollLimit && !/^touch/.test(scroll.event.type) ? scrollLimit() : Infinity;
      if (scroll.deltaY <= 0 || lenis.targetScroll > limit + 1) return true;
      // Never zero: Lenis would leave that event to the browser. The pixel above is for that.
      scroll.deltaY = Math.min(scroll.deltaY, Math.max(limit - lenis.targetScroll, 0.01));
      return true;
    }
    function raf(time) {
      if (lenis) lenis.raf(time * 1000);
    }
    gsap.ticker.add(raf);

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

    // Hero: far layers trail behind the ground, the sign lifts away.
    var hero = { trigger: ".hero", start: "top top", end: "bottom top", scrub: true };
    $$("[data-depth]").forEach(function (layer) {
      gsap.to(layer, { y: 420 * Number(layer.getAttribute("data-depth")), ease: "none", scrollTrigger: hero });
    });
    gsap.to(".sign", { y: 90, ease: "none", scrollTrigger: hero });

    // Example: commands arrive one after the other.
    gsap.from("#example .out__row", {
      autoAlpha: 0, x: -24, duration: 0.45, ease: "power2.out", stagger: 0.16, clearProps: "all",
      scrollTrigger: { trigger: "#example .session", start: "top 72%", once: true }
    });

    // Safety: blocks being placed.
    gsap.from(".bento__cell", {
      autoAlpha: 0, y: -46, scale: 0.94, duration: 0.5, ease: "bounce.out", stagger: 0.07, clearProps: "all",
      scrollTrigger: { trigger: "[data-bento]", start: "top 74%", once: true }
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
      gsap.ticker.remove(raf);
      if (lenis) lenis.destroy();
      lenis = null;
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
    var trigger = {
      trigger: dig, start: "top " + BAR, end: function () { return "+=" + distance(); },
      pin: true, scrub: true, invalidateOnRefresh: true, refreshPriority: 2
    };
    var tunnel = gsap.timeline({ defaults: { ease: "none" }, scrollTrigger: trigger })
      .to(track, { x: function () { return -distance(); } }, 0)
      .to(cart, { x: function () { return dig.clientWidth - cart.offsetWidth - 80; } }, 0);
    pins.why = tunnel.scrollTrigger;

    return function () {
      delete pins.why;
      dig.classList.remove("is-pinned");
    };
  });

  // Relink: the stage holds still while the scroll walks through the four steps. The first
  // time, each step also waits for its animation and some reading before the next one.
  var STEP_SCROLL = 900;
  var READING_TIME = [1200, 4500, 2800, 2800];

  media.add("(prefers-reduced-motion: no-preference) and (min-height: 600px)", function () {
    if (!relink) return;
    relink.classList.add("is-pinned");
    // Pin only what fits between the two bars; otherwise the steps stay buttons.
    var spare = window.innerHeight - BAR - HOTBAR - relink.offsetHeight;
    if (spare < 0) {
      relink.classList.remove("is-pinned");
      return;
    }
    setStep(1);
    var clicked = 0;
    var reading = 0;
    var isRead = [false, false, false, false];

    function currentStep() {
      return Number(relink.getAttribute("data-step"));
    }
    function read() {
      var step = currentStep();
      window.clearTimeout(reading);
      if (isRead[step - 1]) return;
      reading = window.setTimeout(function () { isRead[step - 1] = true; }, READING_TIME[step - 1]);
    }
    function show(step) {
      if (step === currentStep()) return;
      setStep(step);
      read();
    }
    // A quick scroll does not cut the files on their way to the backup, or back from it.
    function isMovingFiles() {
      return relink.getAnimations({ subtree: true }).some(function (animation) {
        return animation.animationName === "passage" && animation.playState === "running";
      });
    }
    function follow() {
      relink.style.setProperty("--walked", (pin.progress * 4) % 1);
      if (clicked || isMovingFiles()) return;
      show(Math.min(4, Math.floor(pin.progress * 4) + 1));
    }
    function onArrival(event) {
      if (event.animationName === "passage") follow();
    }
    relink.addEventListener("animationend", onArrival);

    var pin = ScrollTrigger.create({
      trigger: relink, start: "top " + Math.round(BAR + spare / 2), end: "+=" + STEP_SCROLL * 4, pin: true, refreshPriority: 1,
      onEnter: read,
      onUpdate: follow
    });
    pins.instances = pin;
    scrollLimit = function () {
      var unread = isRead.indexOf(false);
      return unread < 0 ? Infinity : pin.start + STEP_SCROLL * (unread + 1) - 2;
    };
    goToStep = function (step) {
      var y = pin.start + STEP_SCROLL * (step - 0.5);
      // A click answers at once, without the steps on the way.
      show(step);
      window.clearTimeout(clicked);
      clicked = window.setTimeout(function () {
        clicked = 0;
        follow();
      }, 900);
      if (lenis) lenis.scrollTo(y, { duration: 0.8 });
      else window.scrollTo(0, y);
    };
    return function () {
      goToStep = null;
      scrollLimit = null;
      window.clearTimeout(clicked);
      window.clearTimeout(reading);
      relink.removeEventListener("animationend", onArrival);
      delete pins.instances;
      relink.classList.remove("is-pinned");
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
  $$("details.qa").forEach(function (item) {
    item.addEventListener("toggle", function () {
      ScrollTrigger.refresh();
    });
  });
})();
