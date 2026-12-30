(function () {
  "use strict";

  var REPO = "3nderXP/elo";

  function $(sel, root) {
    return (root || document).querySelector(sel);
  }

  function $$(sel, root) {
    return Array.prototype.slice.call((root || document).querySelectorAll(sel));
  }

  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
      return navigator.clipboard.writeText(text);
    }
    return new Promise(function (resolve, reject) {
      var area = document.createElement("textarea");
      area.value = text;
      area.setAttribute("readonly", "");
      area.style.position = "fixed";
      area.style.top = "-1000px";
      area.style.opacity = "0";
      document.body.appendChild(area);
      area.select();
      try {
        document.execCommand("copy") ? resolve() : reject(new Error("copy rejected"));
      } catch (err) {
        reject(err);
      } finally {
        document.body.removeChild(area);
      }
    });
  }

  var toastTimer = null;

  function hideToast() {
    var toast = $("[data-toast]");
    clearTimeout(toastTimer);
    if (toast) toast.hidden = true;
  }

  function showToast(ok) {
    var toast = $("[data-toast]");
    if (!toast) return;
    // An open dialog covers everything outside of it.
    ($("dialog[open]") || document.body).appendChild(toast);
    if (window.ELO_SOUND) window.ELO_SOUND.play(ok ? "pop" : "fail");
    toast.hidden = false;
    $("[data-toast-ok]", toast).hidden = !ok;
    $("[data-toast-fail]", toast).hidden = ok;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(hideToast, 4500);
  }

  function initWindows() {
    var alertBox = $("[data-alert]");
    var closed = null;

    function setMax(win, on) {
      var button = $('[data-win="max"]', win);
      // Hold the slot open so the page does not jump while the window floats.
      win.parentNode.style.minHeight = on ? win.parentNode.offsetHeight + "px" : "";
      win.classList.toggle("is-max", on);
      button.setAttribute("aria-pressed", on ? "true" : "false");
    }

    function setMin(win, on) {
      win.classList.toggle("is-min", on);
      $('[data-win="min"]', win).setAttribute("aria-pressed", on ? "true" : "false");
    }

    $$("[data-window]").forEach(function (win) {
      win.addEventListener("click", function (event) {
        var button = event.target.closest("[data-win]");
        if (!button) return;
        var action = button.getAttribute("data-win");
        if (action === "min") {
          setMax(win, false);
          setMin(win, !win.classList.contains("is-min"));
        } else if (action === "max") {
          setMin(win, false);
          setMax(win, !win.classList.contains("is-max"));
        } else if (alertBox && alertBox.showModal) {
          setMax(win, false);
          closed = win;
          win.classList.add("is-closed");
          alertBox.showModal();
        }
      });
    });

    document.addEventListener("keydown", function (event) {
      if (event.key !== "Escape" || event.defaultPrevented) return;
      $$("[data-window].is-max").forEach(function (win) {
        setMax(win, false);
      });
    });

    if (alertBox) {
      alertBox.addEventListener("close", function () {
        if (!closed) return;
        closed.classList.remove("is-closed");
        setMin(closed, false);
        closed = null;
      });
      $$("[data-alert-close]", alertBox).forEach(function (button) {
        button.addEventListener("click", function () {
          alertBox.close();
        });
      });
    }

    $$("[data-toast-close]").forEach(function (button) {
      button.addEventListener("click", hideToast);
    });
  }

  function visitorSystem() {
    var system = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || "";
    if (/^win/i.test(system)) return "windows";
    if (/^(mac|iphone|ipad)/i.test(system)) return "macos";
    return "linux";
  }

  // The guide is one element: its window borrows it from the section, and returns it. Without this
  // script, or in a browser without dialogs, the buttons go to the section.
  function initGuide() {
    var guide = $("[data-guide]");
    var home = $("[data-guide-home]");
    var setup = $("[data-setup]");
    if (!guide || !setup) return;

    function choose(system) {
      $('input[value="' + system + '"]', guide).checked = true;
    }

    $("[data-guide-phone]", guide).hidden = !/Android|iPhone|iPad|Mobile/.test(navigator.userAgent);
    choose(visitorSystem());
    if (!setup.showModal) return;

    document.addEventListener("click", function (event) {
      var link = event.target.closest && event.target.closest("[data-install]");
      if (!link || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      choose(link.getAttribute("data-install") || visitorSystem());
      // The page behind the window must not change its size.
      home.style.minHeight = home.offsetHeight + "px";
      $("[data-setup-body]", setup).appendChild(guide);
      setup.showModal();
      $("input:checked", guide).focus();
    });

    setup.addEventListener("close", function () {
      hideToast();
      home.appendChild(guide);
      home.style.minHeight = "";
    });

    // A click on the dialog itself is outside of its content, on the backdrop.
    setup.addEventListener("click", function (event) {
      if (event.target === setup || event.target.closest("[data-setup-close]")) setup.close();
    });
  }

  // Nothing is asked from YouTube before the click. Without this script, or in a browser without
  // dialogs, the button is a link to the video.
  function initVideo() {
    var cinema = $("[data-cinema]");
    if (!cinema || !cinema.showModal) return;
    var screen = $("[data-cinema-screen]", cinema);

    function player(address) {
      var frame = document.createElement("iframe");
      var id = new URL(address).searchParams.get("v");
      frame.title = $("[data-cinema-title]", cinema).textContent;
      frame.allow = "autoplay; encrypted-media; fullscreen; picture-in-picture";
      // YouTube refuses to play when it does not know which site asks.
      frame.referrerPolicy = "strict-origin-when-cross-origin";
      frame.src = "https://www.youtube-nocookie.com/embed/" + id + "?autoplay=1&rel=0&hl=" + document.documentElement.lang;
      return frame;
    }

    document.addEventListener("click", function (event) {
      var link = event.target.closest && event.target.closest("[data-video]");
      if (!link || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      $("[data-cinema-link]", cinema).href = link.href;
      screen.appendChild(player(link.href));
      // Safari does not focus a link that is clicked, and the window gives the focus back to what had it.
      link.focus();
      cinema.showModal();
    });

    // Taking the player out is what stops the video.
    cinema.addEventListener("close", function () { screen.textContent = ""; });

    cinema.addEventListener("click", function (event) {
      if (event.target === cinema || event.target.closest("[data-cinema-close], [data-cinema-link]")) cinema.close();
    });
  }

  function initCopy() {
    $$("button[data-copy]").forEach(function (button) {
      var source = button.getAttribute("data-copy");
      if (!source) {
        var holder = button.parentNode.querySelector("[data-copy]");
        source = holder ? holder.textContent.trim() : "";
      }
      if (!source) return;
      var timer = null;
      button.addEventListener("click", function () {
        copyText(source).then(
          function () {
            button.classList.add("is-done");
            showToast(true);
          },
          function () {
            button.classList.add("is-failed");
            showToast(false);
          }
        );
        clearTimeout(timer);
        timer = setTimeout(function () {
          button.classList.remove("is-done", "is-failed");
        }, 1600);
      });
    });
  }

  function initHotbar() {
    var slots = $$(".hotbar__slot");
    if (!slots.length) return;
    document.addEventListener("keydown", function (event) {
      if (event.metaKey || event.ctrlKey || event.altKey || event.defaultPrevented) return;
      if ($("dialog[open]")) return;
      if (event.target.closest && event.target.closest("[data-tui-screen], input, textarea, select")) return;
      var slot = /^[1-9]$/.test(event.key) ? slots[Number(event.key) - 1] : null;
      if (slot) slot.click();
    });
  }

  function initLangMenu() {
    var menus = $$("[data-lang-menu]");
    if (!menus.length) return;

    function closeAll(keep) {
      menus.forEach(function (menu) {
        if (menu !== keep) menu.removeAttribute("open");
      });
    }

    $$("[data-lang-close]").forEach(function (button) {
      button.addEventListener("click", function () {
        var menu = button.closest("[data-lang-menu]");
        closeAll(null);
        $("summary", menu).focus();
      });
    });

    document.addEventListener("elo:lang", function () {
      closeAll(null);
    });

    document.addEventListener("keydown", function (event) {
      if (event.key !== "Escape") return;
      var open = menus.filter(function (menu) {
        return menu.hasAttribute("open");
      });
      if (!open.length) return;
      closeAll(null);
      var trigger = $("summary", open[0]);
      if (trigger) trigger.focus();
    });

    document.addEventListener("click", function (event) {
      var inside = menus.filter(function (menu) {
        return menu.contains(event.target);
      });
      closeAll(inside[0] || null);
    });
  }

  function initSpy() {
    var links = $$(".hotbar__slot");
    var targets = links
      .map(function (link) {
        return document.getElementById(link.getAttribute("href").slice(1));
      })
      .filter(Boolean);
    if (!targets.length || !("IntersectionObserver" in window)) return;
    var ratios = new Map();
    var observer = new IntersectionObserver(
      function (entries) {
        entries.forEach(function (entry) {
          ratios.set(entry.target.id, entry.isIntersecting ? entry.intersectionRatio : 0);
        });
        var best = null;
        var bestRatio = 0;
        ratios.forEach(function (ratio, id) {
          if (ratio > bestRatio) {
            bestRatio = ratio;
            best = id;
          }
        });
        links.forEach(function (link) {
          link.classList.toggle("is-current", best !== null && link.getAttribute("href") === "#" + best);
        });
      },
      { rootMargin: "-25% 0px -60% 0px", threshold: [0, 0.25, 0.5, 1] }
    );
    targets.forEach(function (target) {
      observer.observe(target);
    });
  }

  // Nobody is always the first on the wall. The free place stays at the end.
  function shufflePeople() {
    var wall = $("[data-people]");
    if (!wall) return;
    var people = $$("[data-person]", wall);
    var free = wall.lastElementChild;
    while (people.length) {
      wall.insertBefore(people.splice(Math.floor(Math.random() * people.length), 1)[0], free);
    }
  }

  function initVersion() {
    var badges = $$("[data-repo-version]");
    if (!badges.length || !window.fetch) return;

    fetch("https://api.github.com/repos/" + REPO + "/releases/latest", {
      headers: { Accept: "application/vnd.github+json" }
    })
      .then(function (response) {
        if (!response.ok) throw new Error("release lookup failed");
        return response.json();
      })
      .then(function (data) {
        var tag = (data && data.tag_name ? data.tag_name : "").trim();
        if (!/^v?\d/.test(tag)) return;
        if (tag.charAt(0) !== "v") tag = "v" + tag.slice(1);
        badges.forEach(function (badge) {
          badge.textContent = tag;
        });      })
      .catch(function () {
        return;
      });
  }

  initGuide();
  initVideo();
  initCopy();
  initWindows();
  initHotbar();
  initLangMenu();
  initSpy();
  shufflePeople();
  initVersion();
})();
