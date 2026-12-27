(function () {
  "use strict";

  // The safety section in motion: its blocks are placed one by one, and each acts out what it says.
  // An act ends as the page is without this file, so the static page is never an unfinished one. What
  // comes in the middle of an act needs `immediateRender: false`, or it is already there before it.
  const { gsap, ScrollTrigger, ELO_SPILL: spill } = window;
  const bento = document.querySelector("[data-bento]");
  if (!gsap || !ScrollTrigger || !spill || !bento) return;

  const cells = [...bento.querySelectorAll(".bento__cell")];
  const check = bento.querySelector("[data-check]");
  const SHAKE = [-7, 7, -5, 5, -2, 0];

  const swing = (icon, origin) => ({ target: icon, vars: { rotation: 0, keyframes: { rotation: [0, -18, 14, -9, 5, 0] }, transformOrigin: origin, duration: 1.3, ease: "sine.inOut" } });

  const ACTS = {
    // The originals drop into place. What tries to write over them bounces off.
    keep(act, { icon, bits, bad }) {
      act.from(bits, { y: -90, opacity: 0, duration: 0.55, ease: "bounce.out", stagger: 0.1 })
        .fromTo(bad, { x: 90, y: 0, rotation: 0, opacity: 1 }, { x: 2, duration: 0.3, ease: "power2.in", immediateRender: false }, "+=0.1")
        .to(bad, { x: 80, y: 60, rotation: 200, duration: 0.55, ease: "power1.out" })
        .fromTo(icon, { scale: 1.12 }, { scale: 1, duration: 0.6, ease: "elastic.out(1.2, 0.35)", immediateRender: false }, "<")
        .to(bad, { opacity: 0, duration: 0.2 }, "<0.35");
    },
    // The block runs into the refusal, and goes back to where it was.
    refuse(act, { icon, other }) {
      const reach = () => icon.offsetLeft + icon.offsetWidth - other.offsetLeft - 8;
      act.to(other, { x: reach, duration: 0.38, ease: "power2.in" })
        .to(other, { x: 0, duration: 0.8, ease: "bounce.out" })
        .fromTo(other, { rotation: -35 }, { rotation: 0, duration: 0.6, ease: "power2.out", immediateRender: false }, "<")
        .to(icon, { keyframes: { x: SHAKE }, duration: 0.45, ease: "none" }, "<");
    },
    // The link of another program waves at you, and stays.
    show(act, { icon, bits }) {
      const { target, vars } = swing(icon, "20% 10%");
      act.to(target, vars)
        .to(bits.at(-1), { keyframes: { y: [0, -16, 0, -10, 0] }, duration: 0.9, ease: "sine.inOut" }, 0.2);
    },
    // The spyglass goes over each file, and the corrupted one falls out.
    verify(act, { icon, row, bits, bad }) {
      act.to(icon, { x: () => row.offsetLeft + row.offsetWidth - icon.offsetWidth / 2, duration: 1.1, ease: "none" })
        .fromTo(bits, { opacity: 0.2 }, { opacity: 1, duration: 0.12, stagger: 1 / 9 }, 0.2)
        .fromTo(bad, { opacity: 1, x: 0, y: 0, rotation: 0 }, { y: 70, x: 26, rotation: 220, duration: 0.6, ease: "power2.in", immediateRender: false }, 0.95)
        .to(bad, { opacity: 0, duration: 0.15 }, "-=0.15")
        .to(icon, { x: 0, duration: 0.5, ease: "power2.inOut" }, "-=0.2");
    },
    // The others leave and come back, and the one that you changed never moves out.
    spare(act, { icon, bits }) {
      const others = bits.filter((bit) => !bit.matches(".bit--own"));
      const { target, vars } = swing(icon, "85% 10%");
      act.to(target, vars)
        .to(others, { y: 50, opacity: 0, duration: 0.35, ease: "power2.in", stagger: 0.1 }, 0.1)
        .to(bits.find((bit) => bit.matches(".bit--own")), { keyframes: { y: [0, -12, 0] }, duration: 0.4 }, 0.5)
        .fromTo(others, { y: -40, opacity: 0 }, { y: 0, opacity: 1, duration: 0.45, ease: "bounce.out", stagger: 0.1, immediateRender: false }, 1.1);
    },
    // Everything that will change is listed, and then the screen waits for you.
    ask(act, { icon, plan }) {
      act.from(plan, { scaleX: 0, transformOrigin: "0 50%", duration: 0.35, ease: "power3.out", stagger: 0.22 })
        .to(icon, { keyframes: { scale: [1, 1.14, 1, 1.14, 1] }, duration: 0.9, ease: "sine.inOut" });
    },
    // The clock goes back, and takes one change with each turn.
    undo(act, { icon, bits }) {
      act.to(icon, { rotation: -720, duration: 1.7, ease: "power1.inOut" })
        .set(icon, { rotation: 0 })
        .to(bits, { opacity: 0.15, y: 6, duration: 0.15, stagger: { each: 0.28, from: "end" } }, 0.2)
        .to(bits, { opacity: 1, y: 0, duration: 0.25, ease: "back.out(3)", stagger: 0.06 }, 1.8);
    },
    // Elo goes away, and the instances do not.
    stay(act, { art, icon, bits }) {
      act.call(() => spill(art, { from: icon, count: 14, spread: 0.12, across: 70, up: 90 }), null, 0.2)
        .fromTo(icon, { scale: 0.4, y: 10 }, { scale: 1, y: 0, duration: 0.9, ease: "elastic.out(1.3, 0.4)", immediateRender: false }, 0.15)
        .to(bits, { keyframes: { y: [0, -14, 0] }, duration: 0.45, ease: "sine.inOut", stagger: 0.12 }, 0.4);
    }
  };

  function prepare(cell) {
    const art = cell.querySelector(".bento__art");
    const [icon, other] = art.querySelectorAll(".ico");
    const act = gsap.timeline({ paused: true });
    ACTS[cell.dataset.act](act, {
      art, icon, other,
      row: art.querySelector(".bits"),
      bits: [...art.querySelectorAll(".bit:not(.bit--bad)")],
      bad: art.querySelector(".bit--bad"),
      plan: art.querySelectorAll(".plan i")
    });
    return act;
  }

  gsap.matchMedia().add("(prefers-reduced-motion: no-preference)", () => {
    const acts = new Map(cells.filter((cell) => cell.dataset.act).map((cell) => [cell, prepare(cell)]));
    const term = check.querySelector(".term");
    const hearts = [...check.querySelectorAll(".check__hearts .ico")];
    const chain = bento.querySelector('[data-act="show"]');
    const listening = new AbortController();
    const { signal } = listening;
    const placed = new Set();

    function perform(cell) {
      const act = acts.get(cell);
      if (act && placed.has(cell) && !act.isActive()) act.restart();
    }

    function land(cell) {
      spill(cell, { name: "orbs--chips", count: 9, spread: 0.05, across: 46, up: 40 });
      if (cell === check) readLinks();
    }

    // The links are read from top to bottom, and each one fills a heart.
    function readLinks() {
      const lines = check.querySelectorAll("[data-check-out] > *");
      gsap.from(lines, { opacity: 0, x: -14, duration: 0.25, ease: "power2.out", stagger: 0.09, delay: 0.25, clearProps: "all" });
      gsap.from(hearts, { scale: 0, duration: 0.45, ease: "back.out(3)", stagger: 0.09, delay: 0.7, clearProps: "all" });
    }

    gsap.set(cells, { opacity: 0 });
    ScrollTrigger.batch(cells, {
      start: "top 88%",
      once: true,
      onEnter(landing) {
        gsap.fromTo(landing, { opacity: 0, y: -90, scale: 0.95 }, { opacity: 1, y: 0, scale: 1, duration: 0.65, ease: "bounce.out", stagger: 0.12, clearProps: "all" });
        landing.forEach((cell, i) => {
          gsap.delayedCall(i * 0.12 + 0.24, land, [cell]);
          gsap.delayedCall(i * 0.12 + 0.75, () => {
            placed.add(cell);
            perform(cell);
          });
        });
      }
    });
    cells.forEach((cell) => cell.addEventListener("pointerenter", () => perform(cell), { signal }));

    // ── what happens to the links ──

    function breakLink(row, heart) {
      gsap.fromTo(term, { x: -10 }, { x: 0, duration: 0.7, ease: "elastic.out(1.4, 0.2)", clearProps: "transform" });
      gsap.fromTo(row, { x: 26 }, { x: 0, duration: 0.5, ease: "back.out(3)", clearProps: "transform" });
      gsap.fromTo(heart, { scale: 1.6 }, { scale: 1, duration: 0.5, ease: "back.out(2)", clearProps: "transform" });
      spill(heart.parentNode, { name: "orbs--shards", from: heart, count: 10, spread: 0.04, across: 60, up: 70 });
      const around = cells.filter((cell) => cell !== check && placed.has(cell));
      gsap.fromTo(around, { y: 7 }, { y: 0, duration: 0.6, ease: "elastic.out(1.3, 0.3)", stagger: 0.035, clearProps: "transform" });
    }

    function repairLink(row, heart) {
      const grass = getComputedStyle(document.documentElement).getPropertyValue("--grass").trim();
      gsap.fromTo(row, { x: -18, backgroundColor: grass }, { x: 0, backgroundColor: "transparent", duration: 0.9, ease: "power2.out", clearProps: "all" });
      gsap.fromTo(heart, { scale: 0 }, { scale: 1, duration: 0.6, ease: "back.out(4)", clearProps: "transform" });
      spill(heart.parentNode, { from: heart, count: 16, spread: 0.15, across: 80, up: 100 });
    }

    // The block about the links of other programs says why.
    function refuseLink(row) {
      gsap.to(row, { keyframes: { x: SHAKE }, duration: 0.5, ease: "none", clearProps: "transform" });
      chain.classList.add("is-told");
      gsap.delayedCall(2.2, () => chain.classList.remove("is-told"));
      perform(chain);
    }

    const REACTIONS = { gone: breakLink, swapped: breakLink, refused: refuseLink, repaired: repairLink, cleared: repairLink };

    document.addEventListener("elo:check", ({ detail: { moment, folder } }) => {
      const rows = [...check.querySelectorAll("[data-folder]")];
      const index = rows.findIndex((row) => row.dataset.folder === folder);
      REACTIONS[moment](rows[index], hearts[index]);
    }, { signal });

    return () => listening.abort();
  });
})();
