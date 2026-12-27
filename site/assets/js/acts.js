(function () {
  "use strict";

  // The safety section in motion. The scroll places its blocks, and takes them out on the way up. While a
  // block is on the screen, it acts out what it says, again and again. An act starts and ends as the page
  // is without this file, so nothing jumps when it repeats, and the static page is never an unfinished one.
  const { gsap, ScrollTrigger, ELO_SPILL: spill } = window;
  const bento = document.querySelector("[data-bento]");
  if (!gsap || !ScrollTrigger || !spill || !bento) return;

  const cells = [...bento.querySelectorAll(".bento__cell")];
  const check = bento.querySelector("[data-check]");
  const LINE = "none";
  const SWING = { keyframes: { rotation: [0, -18, 14, -9, 5, 0], easeEach: "sine.inOut" }, duration: 1 };
  const hop = (height) => ({ keyframes: { y: [0, -height, 0], easeEach: "sine.inOut" } });
  const PULSE = { keyframes: { scale: [1, 1.14, 1], easeEach: "sine.inOut" } };

  // Each act lasts from 0 to 1, and actTime says how long that is. `enter` is for what happens only once.
  const ACTS = {
    // The originals drop into place. What tries to write over them bounces off, every time.
    keep(act, { icon, bits, bad }, enter) {
      gsap.set(bits, { y: -70, opacity: 0 });
      enter.to(bits, { y: 0, opacity: 1, duration: 0.4, ease: "power2.out", stagger: 0.12 });
      gsap.set(bad, { x: 90 });
      act.to(bad, { opacity: 1, duration: 0.06 }, 0)
        .to(bad, { x: 2, duration: 0.3, ease: "power2.in" }, 0)
        .to(icon, { ...PULSE, duration: 0.3 }, 0.3)
        .to(bits, { keyframes: { x: [0, -5, 0] }, duration: 0.14 }, 0.3)
        .to(bad, { x: 80, y: 60, rotation: 200, duration: 0.4, ease: "power1.out" }, 0.3)
        .to(bad, { opacity: 0, duration: 0.12 }, 0.58);
    },
    // The block rolls into the refusal, and goes back to where it was.
    refuse(act, { icon, other }) {
      const reach = () => icon.offsetLeft + icon.offsetWidth - other.offsetLeft - 8;
      act.to(other, { x: reach, rotation: -90, duration: 0.35, ease: "power2.in" })
        .to(other, { x: 0, rotation: 0, duration: 0.6, ease: "bounce.out" })
        .to(icon, { keyframes: { x: [0, -7, 6, -4, 2, 0] }, duration: 0.22 }, 0.35);
    },
    // The link of another program waves at you, and stays.
    show(act, { icon, bits }) {
      act.to(icon, { ...SWING, transformOrigin: "20% 10%" })
        .to(bits.at(-1), { ...hop(16), duration: 0.26, repeat: 1 }, 0.2);
    },
    // The spyglass goes over each file, and the corrupted one falls out.
    verify(act, { icon, row, bits, bad }) {
      act.to(bits, { opacity: 0.2, duration: 0.08 })
        .to(icon, { x: () => row.offsetLeft + row.offsetWidth - icon.offsetWidth / 2, duration: 0.54 }, 0.06)
        .to(bits, { opacity: 1, duration: 0.05, stagger: 0.075 }, 0.14)
        .to(bad, { opacity: 1, duration: 0.05 }, 0.54)
        .to(bad, { y: 70, x: 26, rotation: 220, duration: 0.26, ease: "power2.in" }, 0.62)
        .to(bad, { opacity: 0, duration: 0.08 }, 0.82)
        .to(icon, { x: 0, duration: 0.34, ease: "power2.inOut" }, 0.66);
    },
    // The others leave and come back, and the one that you changed never moves out.
    spare(act, { icon, bits }) {
      const isOwn = (bit) => bit.matches(".bit--own");
      const others = bits.filter((bit) => !isOwn(bit));
      act.to(icon, { ...SWING, transformOrigin: "85% 10%" })
        .to(others, { y: 50, opacity: 0, duration: 0.16, ease: "power2.in", stagger: 0.06 }, 0.06)
        .to(bits.filter(isOwn), { ...hop(12), duration: 0.2 }, 0.32)
        .set(others, { y: -40 }, 0.54)
        .to(others, { y: 0, opacity: 1, duration: 0.3, ease: "bounce.out", stagger: 0.08 }, 0.56);
    },
    // Everything that will change is listed, and then the screen waits for you.
    ask(act, { icon, plan }) {
      gsap.set(plan, { transformOrigin: "0 50%" });
      act.to(plan, { scaleX: 0, duration: 0.1, ease: "power2.in" })
        .to(plan, { scaleX: 1, duration: 0.18, ease: "power3.out", stagger: 0.16 }, 0.14)
        .to(icon, { ...PULSE, duration: 0.22, repeat: 1 }, 0.56);
    },
    // The clock goes back, and takes one change with each turn.
    undo(act, { icon, bits }) {
      act.to(icon, { rotation: -720, duration: 1, ease: "power1.inOut" })
        .to(bits, { opacity: 0.15, y: 6, duration: 0.08, stagger: { each: 0.1, from: "end" } }, 0.08)
        .to(bits, { opacity: 1, y: 0, duration: 0.12, ease: "back.out(3)", stagger: 0.05 }, 0.66);
    },
    // Elo goes away, and the instances do not.
    stay(act, { icon, bits }) {
      act.to(icon, { scale: 0.4, y: 10, duration: 0.14, ease: "power2.in" })
        .to(icon, { scale: 1, y: 0, duration: 0.5, ease: "elastic.out(1.2, 0.4)" }, 0.18)
        .to(bits, { ...hop(14), duration: 0.24, stagger: 0.1 }, 0.3);
    }
  };

  // No two blocks take the same time, or all of them would move together.
  const actTime = (cell) => 2.6 + cells.indexOf(cell) * 0.17;

  function act(cell, enter) {
    const art = cell.querySelector(".bento__art");
    const [icon, other] = art.querySelectorAll(".ico");
    const scene = gsap.timeline({ paused: true, repeat: -1, repeatDelay: 0.15, defaults: { ease: LINE } });
    ACTS[cell.dataset.act](scene, {
      icon, other,
      row: art.querySelector(".bits"),
      bits: [...art.querySelectorAll(".bit:not(.bit--bad)")],
      bad: art.querySelector(".bit--bad"),
      plan: art.querySelectorAll(".plan i")
    }, enter);
    return scene.timeScale(1 / actTime(cell));
  }

  // The links are read from top to bottom, and fill the hearts, which then go up and down as in a
  // regeneration. The scroll moves what is around them, because status.js changes the lines.
  function read(enter) {
    const out = check.querySelector("[data-check-out]");
    const hearts = check.querySelector(".check__hearts");
    gsap.set(out, { clipPath: "inset(-5% -10% 100% -10%)" });
    gsap.set(hearts, { clipPath: "inset(-400% 100% -400% -100%)" });
    enter.to(out, { clipPath: "inset(-5% -10% -5% -10%)", duration: 0.8 }, 0.3)
      .to(hearts, { clipPath: "inset(-400% -100% -400% -100%)", duration: 0.4 }, 0.9);
    return gsap.timeline({ paused: true, repeat: -1, repeatDelay: 1.2 })
      .to(hearts.children, { ...hop(6), duration: 0.35, stagger: 0.09 });
  }

  // Where a block is without its own motion, which would move the start and the end of it.
  const isInside = (cell) => cell.offsetParent === bento;
  const topOf = (cell) => cell.offsetTop - (isInside(cell) ? 0 : bento.offsetTop);
  const leftOf = (cell) => cell.offsetLeft - (isInside(cell) ? 0 : bento.offsetLeft);
  // In a row, each block starts a little after the one on its left.
  const startOf = (cell) => topOf(cell) + Math.round(leftOf(cell) / bento.offsetWidth * 120);

  function follow(cell) {
    const isCheck = cell === check;
    const start = () => `top+=${startOf(cell)} 92%`;
    gsap.set(cell, { y: 70, opacity: 0 });
    const enter = gsap.timeline({
      defaults: { ease: LINE },
      scrollTrigger: { trigger: bento, start, end: () => `top+=${startOf(cell)} ${isCheck ? 35 : 60}%`, scrub: 0.3, invalidateOnRefresh: true }
    }).to(cell, { y: 0, opacity: 1, duration: 0.5, ease: "power2.out" });
    const scene = isCheck ? read(enter) : act(cell, enter);
    ScrollTrigger.create({
      trigger: bento, start, end: () => `top+=${topOf(cell) + cell.offsetHeight} top`,
      onToggle: ({ isActive }) => scene.paused(!isActive),
      onLeaveBack: () => scene.pause(0),
      // The distances of an act change with the page, so it starts again.
      onRefresh: ({ isActive }) => scene.pause(0).invalidate().paused(!isActive)
    });
  }

  gsap.matchMedia().add("(prefers-reduced-motion: no-preference)", () => {
    const term = check.querySelector(".term");
    const chain = bento.querySelector('[data-act="show"]');
    const listening = new AbortController();

    cells.forEach(follow);

    // ── what happens to the links ──

    // They only move what no act moves. A heart keeps its transform, because it is in the middle of one.
    function breakLink(reaction, row, heart) {
      reaction.fromTo(term, { x: -8 }, { x: 0, duration: 0.6, ease: "elastic.out(1.2, 0.3)", clearProps: "transform" }, 0)
        .fromTo(row, { x: 26 }, { x: 0, duration: 0.5, ease: "back.out(3)", clearProps: "transform" }, 0)
        .fromTo(heart, { scale: 1.6 }, { scale: 1, duration: 0.5, ease: "back.out(2)" }, 0);
      spill(heart.parentNode, { name: "orbs--shards", from: heart, count: 10, spread: 0.04, across: 60, up: 70 });
    }

    function repairLink(reaction, row, heart) {
      const grass = getComputedStyle(document.documentElement).getPropertyValue("--grass").trim();
      reaction.fromTo(row, { x: -18, backgroundColor: grass }, { x: 0, backgroundColor: "transparent", duration: 0.9, ease: "power2.out", clearProps: "transform,backgroundColor" }, 0)
        .fromTo(heart, { scale: 0 }, { scale: 1, duration: 0.6, ease: "back.out(4)" }, 0);
      spill(heart.parentNode, { from: heart, count: 16, spread: 0.15, across: 80, up: 100 });
    }

    // The block about the links of other programs says why.
    function refuseLink(reaction, row) {
      const tell = (isTold) => chain.classList.toggle("is-told", isTold);
      tell(true);
      reaction.to(row, { keyframes: { x: [0, -7, 7, -5, 5, -2, 0] }, duration: 0.5, ease: LINE, clearProps: "transform" }, 0)
        .call(tell, [false], 2.2);
    }

    const REACTIONS = { gone: breakLink, swapped: breakLink, refused: refuseLink, repaired: repairLink, cleared: repairLink };
    let reaction = gsap.timeline();

    // The one before ends at once, or two of them would move the same thing.
    document.addEventListener("elo:check", ({ detail: { moment, folder } }) => {
      const rows = [...check.querySelectorAll("[data-folder]")];
      const index = rows.findIndex((row) => row.dataset.folder === folder);
      reaction.progress(1);
      reaction = gsap.timeline();
      REACTIONS[moment](reaction, rows[index], check.querySelectorAll(".check__hearts .ico")[index]);
    }, { signal: listening.signal });

    return () => {
      listening.abort();
      chain.classList.remove("is-told");
    };
  });
})();
