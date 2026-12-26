(function () {
  "use strict";

  // Original effects, synthesized on demand. No audio file ships with the page
  // and nothing here is sampled from the game.

  var STORE_KEY = "elo.sound";
  var Context = window.AudioContext || window.webkitAudioContext;
  var ctx = null;
  var master = null;
  var enabled = read() !== "off";

  function read() {
    try {
      return window.localStorage.getItem(STORE_KEY);
    } catch (err) {
      return null;
    }
  }

  function write(value) {
    try {
      window.localStorage.setItem(STORE_KEY, value);
    } catch (err) {
      return;
    }
  }

  function envelope(ac, out, at, length, peak) {
    var gain = ac.createGain();
    gain.gain.setValueAtTime(0.0001, at);
    gain.gain.exponentialRampToValueAtTime(peak, at + 0.004);
    gain.gain.exponentialRampToValueAtTime(0.0001, at + length);
    gain.connect(out);
    return gain;
  }

  function tone(ac, out, at, type, from, to, length, peak) {
    var osc = ac.createOscillator();
    osc.type = type;
    osc.frequency.setValueAtTime(from, at);
    osc.frequency.exponentialRampToValueAtTime(to, at + length);
    osc.connect(envelope(ac, out, at, length, peak));
    osc.start(at);
    osc.stop(at + length + 0.02);
  }

  function noise(ac, out, at, kind, frequency, length, peak) {
    var size = Math.ceil(ac.sampleRate * length);
    var buffer = ac.createBuffer(1, size, ac.sampleRate);
    var data = buffer.getChannelData(0);
    for (var i = 0; i < size; i += 1) data[i] = Math.random() * 2 - 1;
    var source = ac.createBufferSource();
    var filter = ac.createBiquadFilter();
    source.buffer = buffer;
    filter.type = kind;
    filter.frequency.value = frequency;
    filter.Q.value = 1.2;
    source.connect(filter);
    filter.connect(envelope(ac, out, at, length, peak));
    source.start(at);
  }

  // A knock on wood or stone: a snap of noise over a few resonances that die
  // at their own pace. Each mode is [frequency, level, decay].
  function knock(ac, out, at, modes, p) {
    noise(ac, out, at, "bandpass", modes[modes.length - 1][0] * 1.6 * p, 0.018, modes[0][1] * 0.8);
    modes.forEach(function (mode) {
      tone(ac, out, at, "sine", mode[0] * p * 1.06, mode[0] * p, mode[2], mode[1]);
    });
  }

  // A buzzing source shaped by formants. Slow it is a hinge, fast it is a voice.
  // pitch is a list of [time, frequency]; formants are [frequency, Q, level].
  function voice(ac, out, at, pitch, formants, length, p) {
    var osc = ac.createOscillator();
    var body = ac.createGain();
    osc.type = "sawtooth";
    pitch.forEach(function (point, i) {
      if (i === 0) osc.frequency.setValueAtTime(point[1] * p, at);
      else osc.frequency.linearRampToValueAtTime(point[1] * p, at + point[0]);
    });
    body.gain.setValueAtTime(0.0001, at);
    body.gain.linearRampToValueAtTime(1, at + length * 0.15);
    body.gain.setValueAtTime(1, at + length * 0.6);
    body.gain.linearRampToValueAtTime(0.0001, at + length);
    body.connect(out);
    formants.forEach(function (formant) {
      var filter = ac.createBiquadFilter();
      var level = ac.createGain();
      filter.type = "bandpass";
      filter.frequency.value = formant[0] * p;
      filter.Q.value = formant[1];
      level.gain.value = formant[2];
      osc.connect(filter);
      filter.connect(level);
      level.connect(body);
    });
    osc.start(at);
    osc.stop(at + length + 0.02);
  }

  // Air moved by something light, such as a page or a lid. It has no pitch, only a color that
  // goes from one frequency to another.
  function swish(ac, out, at, from, to, length, peak) {
    var size = Math.ceil(ac.sampleRate * length);
    var buffer = ac.createBuffer(1, size, ac.sampleRate);
    var data = buffer.getChannelData(0);
    for (var i = 0; i < size; i += 1) data[i] = Math.random() * 2 - 1;
    var source = ac.createBufferSource();
    var filter = ac.createBiquadFilter();
    var gain = ac.createGain();
    source.buffer = buffer;
    filter.type = "bandpass";
    filter.Q.value = 0.8;
    filter.frequency.setValueAtTime(from, at);
    filter.frequency.exponentialRampToValueAtTime(to, at + length);
    gain.gain.setValueAtTime(0.0001, at);
    gain.gain.linearRampToValueAtTime(peak, at + length * 0.35);
    gain.gain.linearRampToValueAtTime(0.0001, at + length);
    source.connect(filter);
    filter.connect(gain);
    gain.connect(out);
    source.start(at);
  }

  // A sheet of paper: noise broken in small crackles, because a smooth one sounds like wind.
  function paper(ac, out, at, color, length, peak) {
    var size = Math.ceil(ac.sampleRate * length);
    var buffer = ac.createBuffer(1, size, ac.sampleRate);
    var data = buffer.getChannelData(0);
    var crackle = 0;
    for (var i = 0; i < size; i += 1) {
      var progress = i / size;
      if (Math.random() < 700 / ac.sampleRate) crackle = 0.4 + Math.random() * 0.6;
      crackle *= 1 - 260 / ac.sampleRate;
      data[i] = (Math.random() * 2 - 1) * (0.15 + crackle) * Math.sin(Math.PI * Math.pow(progress, 0.7));
    }
    var source = ac.createBufferSource();
    var filter = ac.createBiquadFilter();
    var gain = ac.createGain();
    source.buffer = buffer;
    filter.type = "bandpass";
    filter.Q.value = 0.6;
    filter.frequency.value = color;
    gain.gain.value = peak;
    source.connect(filter);
    filter.connect(gain);
    gain.connect(out);
    source.start(at);
  }

  // The cover of a book that lands on its pages.
  function cover(ac, out, at, p) {
    noise(ac, out, at, "lowpass", 420 * p, 0.07, 1.1);
    noise(ac, out, at, "bandpass", 1500 * p, 0.03, 0.35);
    tone(ac, out, at, "sine", 150 * p, 85 * p, 0.08, 0.4);
  }

  function bell(ac, out, at, note, peak) {
    [[1, 1, 0.55], [2, 0.45, 0.32], [3.01, 0.22, 0.2], [5.4, 0.1, 0.09]].forEach(function (part) {
      tone(ac, out, at, "sine", note * part[0], note * part[0], part[2], peak * part[1]);
    });
  }

  var LID = [[98, 0.9, 0.26], [187, 0.7, 0.18], [345, 0.4, 0.11], [760, 0.16, 0.05]];

  // p is a small random pitch factor, so repeated clicks never sound identical.
  var SOUNDS = {
    // Pressing a button: a dry, woody tock.
    click: function (ac, out, at, p) {
      knock(ac, out, at, [[505, 0.5, 0.13], [965, 0.42, 0.09], [1730, 0.2, 0.05]], p);
    },
    // Typing: footsteps on gravel, one grain at a time.
    tick: function (ac, out, at, p) {
      knock(ac, out, at, [[390, 0.35, 0.05], [1240, 0.16, 0.03]], p);
      noise(ac, out, at + 0.008, "bandpass", 1700 * p, 0.03, 0.25);
    },
    // Picking up an item. slot is its lower, shorter sibling for the hotbar.
    pop: function (ac, out, at, p) {
      tone(ac, out, at, "sine", 380 * p, 1250 * p, 0.09, 0.6);
    },
    slot: function (ac, out, at, p) {
      tone(ac, out, at, "sine", 270 * p, 760 * p, 0.07, 0.6);
    },
    // Chest: the latch lets go and the lid lifts, or the lid comes down and lands.
    open: function (ac, out, at, p) {
      knock(ac, out, at, [[205, 0.5, 0.1], [520, 0.25, 0.06]], p);
      swish(ac, out, at + 0.03, 380 * p, 1100 * p, 0.2, 0.35);
      knock(ac, out, at + 0.17, [[310, 0.3, 0.09], [690, 0.18, 0.06]], p);
    },
    shut: function (ac, out, at, p) {
      swish(ac, out, at, 900 * p, 320 * p, 0.12, 0.3);
      knock(ac, out, at + 0.1, LID, p);
      noise(ac, out, at + 0.1, "lowpass", 300, 0.09, 0.8);
    },
    // Languages: a dictionary. A page turns, the cover closes, and a choice runs through the pages
    // to the other language. It has no notes, which would sound like a notification.
    page: function (ac, out, at, p) {
      paper(ac, out, at, 3200 * p, 0.2, 1);
      paper(ac, out, at + 0.15, 1900 * p, 0.09, 1.2);
    },
    unpage: function (ac, out, at, p) {
      paper(ac, out, at, 2500 * p, 0.11, 0.9);
      cover(ac, out, at + 0.09, p);
    },
    translate: function (ac, out, at, p) {
      var when = at;
      for (var i = 0; i < 8; i += 1) {
        paper(ac, out, when, (3600 - i * 170) * p, 0.05, 0.7 + Math.random() * 0.4);
        when += 0.028 + i * 0.004;
      }
      cover(ac, out, when + 0.03, p);
    },
    // Taking damage: a thud and a short grunt.
    hurt: function (ac, out, at, p) {
      knock(ac, out, at, [[125, 0.8, 0.16], [410, 0.35, 0.07]], p);
      voice(ac, out, at + 0.01, [[0, 205], [0.05, 230], [0.24, 105]], [[640, 6, 1], [1080, 8, 0.7], [2450, 9, 0.2]], 0.25, p);
    },
    // A nasal, disapproving "hrm-hm".
    fail: function (ac, out, at, p) {
      var nose = [[290, 5, 1], [980, 9, 0.55], [2300, 10, 0.25]];
      voice(ac, out, at, [[0, 150], [0.08, 172], [0.17, 138]], nose, 0.18, p);
      voice(ac, out, at + 0.21, [[0, 140], [0.1, 124], [0.3, 92]], nose, 0.3, p);
    },
    // XP orbs being collected: a flurry of small glass pings, never the same.
    xp: function (ac, out, at) {
      for (var i = 0; i < 9; i += 1) {
        var note = 1050 * Math.pow(2, (i * 0.9 + Math.random() * 5) / 12);
        var when = at + i * 0.075 + Math.random() * 0.03;
        tone(ac, out, when, "sine", note * 0.97, note, 0.2, 0.3);
        tone(ac, out, when, "sine", note * 2.76, note * 2.76, 0.07, 0.08);
      }
      bell(ac, out, at + 0.78, 1568, 0.28);
      bell(ac, out, at + 0.86, 2093, 0.24);
    },
    // Levelling up: a quick run of glassy bells.
    level: function (ac, out, at) {
      [784, 988, 1175, 1568, 1976].forEach(function (note, i) {
        bell(ac, out, at + i * 0.065, note, 0.3);
      });
      bell(ac, out, at + 0.4, 2349, 0.22);
    }
  };

  // Loudness match between effects, measured rather than guessed.
  var LEVEL = { click: 0.63, tick: 1.2, pop: 1.2, slot: 1.2, open: 1.2, shut: 0.4, hurt: 0.66, fail: 1.1, level: 1, xp: 1.2, page: 0.45, unpage: 0.6, translate: 0.5 };

  function perform(ac, out, name, at, p) {
    var gain = ac.createGain();
    gain.gain.value = LEVEL[name];
    gain.connect(out);
    SOUNDS[name](ac, gain, at, p);
  }

  // passive: set by scroll-driven effects. Browsers keep audio locked until the
  // first click, tap or key, and a sound queued before that would go off late.
  function play(name, passive) {
    if (!enabled || !Context || !SOUNDS[name]) return;
    if (passive && !(navigator.userActivation ? navigator.userActivation.hasBeenActive : ctx && ctx.state === "running")) return;
    if (!ctx) {
      ctx = new Context();
      // Safety net for overlapping effects; a single one stays below it.
      master = ctx.createDynamicsCompressor();
      master.threshold.value = -3;
      master.knee.value = 0;
      master.ratio.value = 20;
      master.attack.value = 0.001;
      master.release.value = 0.08;
      master.connect(ctx.destination);
    }
    if (ctx.state === "suspended") ctx.resume();
    perform(ctx, master, name, ctx.currentTime + 0.005, 0.94 + Math.random() * 0.12);
  }

  function soundFor(target) {
    if (target.closest("[data-sound-toggle]")) return null;
    if (target.closest("button[data-copy]")) return null;
    if (target.closest('[data-win="close"]')) return "hurt";
    if (target.closest(".alert a")) return "level";
    if (target.closest("[data-lang-close]")) return "unpage";
    if (target.closest("[data-lang]")) return "translate";
    var summary = target.closest("summary");
    if (summary && summary.closest("[data-lang-menu]")) return summary.parentNode.open ? "unpage" : "page";
    if (summary) return summary.parentNode.open ? "shut" : "open";
    if (target.closest(".hotbar__slot")) return "slot";
    if (target.closest("button, .btn, .links a, .brand, .app__item, .app__tab, .app__choice, .app__field")) return "click";
    return null;
  }

  function init() {
    var toggle = document.querySelector("[data-sound-toggle]");

    // Capture phase: the state of a <details> is still the one before the click.
    document.addEventListener("click", function (event) {
      var name = event.target.closest ? soundFor(event.target) : null;
      if (name) play(name);
    }, true);

    document.addEventListener("keydown", function (event) {
      if (event.metaKey || event.ctrlKey || event.altKey) return;
      if (!event.target.closest || !event.target.closest("[data-tui-screen]")) return;
      if (event.key === "Enter") play("click");
      else if (event.key.length === 1 || /^(Arrow(Up|Down)|Backspace|Escape|Home|End)$/.test(event.key)) play("tick");
    });

    if (!toggle) return;
    if (!Context) {
      toggle.hidden = true;
      return;
    }
    toggle.setAttribute("aria-pressed", enabled ? "true" : "false");
    toggle.addEventListener("click", function () {
      enabled = !enabled;
      write(enabled ? "on" : "off");
      toggle.setAttribute("aria-pressed", enabled ? "true" : "false");
      play("pop");
    });
  }

  window.ELO_SOUND = { play: play, perform: perform, names: Object.keys(SOUNDS) };
  init();
})();
