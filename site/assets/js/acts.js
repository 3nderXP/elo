(function () {
  "use strict";

  // The safety section in motion: the scroll places its blocks, and makes each one act out what it
  // says, forward and back. An act ends as the page is without this file, so the static page is never an
  // unfinished one. An act starts from what `set` gives and only uses `to`, which goes back the same way.
  const { gsap, ScrollTrigger, ELO_SPILL: spill } = window;
  const bento = document.querySelector("[data-bento]");
  if (!gsap || !ScrollTrigger || !spill || !bento) return;

  const cells = [...bento.querySelectorAll(".bento__cell")];
  const check = bento.querySelector("[data-check]");
  const SWING = { keyframes: { rotation: [0, -18, 14, -9, 5, 0] }, duration: 1 };

  // Each act lasts from 0 to 1.
  const ACTS = {
    // The originals drop into place. What tries to write over them bounces off.
    keep(act, { icon, bits, bad }) {
      gsap.set(bits, { y: -70, opacity: 0 });
      gsap.set(bad, { x: 90 });
      act.to(bits, { y: 0, opacity: 1, duration: 0.28, ease: "power2.out", stagger: 0.08 })
        .to(bad, { opacity: 1, duration: 0.05 }, 0.48)
        .to(bad, { x: 2, duration: 0.18, ease: "power1.in" }, 0.48)
        .to(icon, { keyframes: { scale: [1, 1.14, 1] }, duration: 0.2 }, 0.66)
        .to(bad, { x: 80, y: 60, rotation: 200, duration: 0.34, ease: "power1.out" }, 0.66)
        .to(bad, { opacity: 0, duration: 0.1 }, 0.9);
    },
    // The block rolls into the refusal, and goes back to where it was.
    refuse(act, { icon, other }) {
      const reach = () => icon.offsetLeft + icon.offsetWidth - other.offsetLeft - 8;
      act.to(other, { x: reach, rotation: -90, duration: 0.45, ease: "power1.in" })
        .to(other, { x: 0, rotation: 0, duration: 0.55, ease: "power2.out" })
        .to(icon, { keyframes: { x: [0, -7, 5, -3, 0] }, duration: 0.25 }, 0.45);
    },
    // The link of another program waves at you, and stays.
    show(act, { icon, bits }) {
      act.to(icon, { ...SWING, transformOrigin: "20% 10%" })
        .to(bits.at(-1), { keyframes: { y: [0, -16, 0, -10, 0] }, duration: 0.7 }, 0.3);
    },
    // The spyglass goes over each file, and the corrupted one falls out.
    verify(act, { icon, row, bits, bad }) {
      gsap.set(bits, { opacity: 0.2 });
      act.to(icon, { x: () => row.offsetLeft + row.offsetWidth - icon.offsetWidth / 2, duration: 0.68 })
        .to(bits, { opacity: 1, duration: 0.06, stagger: 0.085 }, 0.12)
        .to(bad, { opacity: 1, duration: 0.05 }, 0.6)
        .to(bad, { y: 70, x: 26, rotation: 220, duration: 0.3, ease: "power1.in" }, 0.68)
        .to(bad, { opacity: 0, duration: 0.08 }, 0.9)
        .to(icon, { x: 0, duration: 0.3, ease: "power1.inOut" }, 0.7);
    },
    // The others leave and come back, and the one that you changed never moves out.
    spare(act, { icon, bits }) {
      const isOwn = (bit) => bit.matches(".bit--own");
      const others = bits.filter((bit) => !isOwn(bit));
      act.to(icon, { ...SWING, transformOrigin: "85% 10%" })
        .to(others, { y: 50, opacity: 0, duration: 0.26, ease: "power1.in", stagger: 0.08 }, 0.06)
        .to(bits.filter(isOwn), { keyframes: { y: [0, -12, 0] }, duration: 0.22 }, 0.4)
        .set(others, { y: -40 }, 0.56)
        .to(others, { y: 0, opacity: 1, duration: 0.32, ease: "power2.out", stagger: 0.08 }, 0.58);
    },
    // Everything that will change is listed, and then the screen waits for you.
    ask(act, { icon, plan }) {
      gsap.set(plan, { scaleX: 0, transformOrigin: "0 50%" });
      act.to(plan, { scaleX: 1, duration: 0.3, stagger: 0.21 })
        .to(icon, { keyframes: { scale: [1, 1.14, 1] }, duration: 0.28 }, 0.72);
    },
    // The clock goes back, and takes one change with each turn.
    undo(act, { icon, bits }) {
      act.to(icon, { rotation: -720, duration: 1 })
        .to(bits, { opacity: 0.15, y: 6, duration: 0.1, stagger: { each: 0.1, from: "end" } }, 0.04)
        .to(bits, { opacity: 1, y: 0, duration: 0.12, stagger: 0.07 }, 0.6);
    },
    // Elo goes away, and the instances do not.
    stay(act, { icon, bits }) {
      gsap.set(icon, { scale: 0.4, y: 10 });
      act.to(icon, { scale: 1, y: 0, duration: 0.5, ease: "back.out(2.5)" })
        .to(bits, { keyframes: { y: [0, -14, 0] }, duration: 0.36, stagger: 0.14 }, 0.34);
    }
  };

  const LINE = "none";

  function act(cell) {
    const art = cell.querySelector(".bento__art");
    const [icon, other] = art.querySelectorAll(".ico");
    const scene = gsap.timeline({ defaults: { ease: LINE } });
    ACTS[cell.dataset.act](scene, {
      icon, other,
      row: art.querySelector(".bits"),
      bits: [...art.querySelectorAll(".bit:not(.bit--bad)")],
      bad: art.querySelector(".bit--bad"),
      plan: art.querySelectorAll(".plan i")
    });
    return scene;
  }

  // The links are read from top to bottom, and fill the hearts. It moves what is around them, because
  // status.js changes the lines, and a broken link moves its own.
  function read() {
    const out = check.querySelector("[data-check-out]");
    const hearts = check.querySelector(".check__hearts");
    gsap.set(out, { clipPath: "inset(-5% -10% 100% -10%)" });
    gsap.set(hearts, { clipPath: "inset(-400% 100% -400% -100%)" });
    return gsap.timeline({ defaults: { ease: LINE } })
      .to(out, { clipPath: "inset(-5% -10% -5% -10%)", duration: 0.7 })
      .to(hearts, { clipPath: "inset(-400% -100% -400% -100%)", duration: 0.4 }, 0.6);
  }

  // Where a block is without its own motion, which would move the start and the end of it.
  const isInside = (cell) => cell.offsetParent === bento;
  const topOf = (cell) => cell.offsetTop - (isInside(cell) ? 0 : bento.offsetTop);
  const leftOf = (cell) => cell.offsetLeft - (isInside(cell) ? 0 : bento.offsetLeft);
  // In a row, each block starts a little after the one on its left.
  const delayOf = (cell) => Math.round(leftOf(cell) / bento.offsetWidth * 120);

  function follow(cell) {
    const isCheck = cell === check;
    const bottom = () => (isCheck ? `top+=${topOf(cell)} 35%` : `top+=${topOf(cell) + cell.offsetHeight + delayOf(cell)} 48%`);
    gsap.set(cell, { y: 70, opacity: 0 });
    gsap.timeline({
      scrollTrigger: {
        trigger: bento, start: () => `top+=${topOf(cell) + delayOf(cell)} 92%`, end: bottom, scrub: 0.3, invalidateOnRefresh: true
      }
    })
      .to(cell, { y: 0, opacity: 1, duration: 0.25, ease: "power2.out" })
      .add(isCheck ? read() : act(cell), 0.12);
  }

  gsap.matchMedia().add("(prefers-reduced-motion: no-preference)", () => {
    const term = check.querySelector(".term");
    const chain = bento.querySelector('[data-act="show"]');
    const listening = new AbortController();

    cells.forEach(follow);

    // ── what happens to the links ──

    // These answer a click, so they follow the clock. They only move what no act moves.
    function breakLink(reaction, row, heart) {
      reaction.fromTo(term, { x: -8 }, { x: 0, duration: 0.6, ease: "elastic.out(1.2, 0.3)", clearProps: "transform" }, 0)
        .fromTo(row, { x: 26 }, { x: 0, duration: 0.5, ease: "back.out(3)", clearProps: "transform" }, 0)
        .fromTo(heart, { scale: 1.6 }, { scale: 1, duration: 0.5, ease: "back.out(2)", clearProps: "transform" }, 0);
      spill(heart.parentNode, { name: "orbs--shards", from: heart, count: 10, spread: 0.04, across: 60, up: 70 });
    }

    function repairLink(reaction, row, heart) {
      const grass = getComputedStyle(document.documentElement).getPropertyValue("--grass").trim();
      reaction.fromTo(row, { x: -18, backgroundColor: grass }, { x: 0, backgroundColor: "transparent", duration: 0.9, ease: "power2.out", clearProps: "transform,backgroundColor" }, 0)
        .fromTo(heart, { scale: 0 }, { scale: 1, duration: 0.6, ease: "back.out(4)", clearProps: "transform" }, 0);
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
