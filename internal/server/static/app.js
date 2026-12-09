// Small UI helpers for bandapp. Everything else is htmx.
(() => {
  // The pages the user came through in the app, for the back links: htmx swaps
  // the body to open a page, so document.referrer doesn't follow along. The
  // trail starts over on a full load and after the browser's own back or
  // forward, where it's unknown where the user ends up.
  let trail = []; // earlier pages, the previous one last
  let current = location.href;
  let goingBack = false; // a back link started the history step
  document.addEventListener("htmx:after:swap", (e) => {
    if (e.target !== document.body || location.href === current) return;
    trail.push(current);
    current = location.href;
  });
  window.addEventListener("popstate", () => {
    if (goingBack) trail.pop();
    else trail = [];
    goingBack = false;
    current = location.href;
  });

  // A detail view's back link returns to the page the user came from, when
  // that was another page of the app. Otherwise, such as when the page was
  // opened directly or after saving a form, it goes to its list. Listens in the
  // capture phase, before htmx follows the boosted link.
  document.addEventListener("click", (e) => {
    if (!e.target.closest("a[data-back]")) return;
    const previous = trail.at(-1);
    if (!previous || /\/(new|edit)$/.test(new URL(previous).pathname)) return;
    e.preventDefault();
    e.stopPropagation();
    goingBack = true;
    history.back();
  }, true);

  // Reorder / remove band rows in the event form.
  document.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-move]");
    if (btn) {
      const row = btn.closest("li");
      switch (btn.dataset.move) {
        case "up":
          row.previousElementSibling?.before(row);
          break;
        case "down":
          row.nextElementSibling?.after(row);
          break;
        case "remove":
          row.remove();
          break;
      }
      return;
    }

    // Dismiss the error toast.
    if (e.target.closest("[data-dismiss]")) {
      document.getElementById("toast").replaceChildren();
    }
  });

  // A band row's headliner checkbox posts the band's name, so it follows the
  // band when rows are reordered or removed.
  document.addEventListener("input", (e) => {
    if (!e.target.matches(".band-row input[name=band]")) return;
    const check = e.target.closest(".band-row").querySelector("input[name=headliner]");
    if (check) check.value = e.target.value;
  });

  // The event form's end time follows the start time while it is the default,
  // a few hours later, and stays put once the user has changed it. Keep the
  // offset in step with models.DefaultEventLength.
  const defaultEventHours = 3;
  const endAfter = (start) => {
    const m = /^(\d{2}):(\d{2})/.exec(start);
    if (!m) return "";
    const h = (Number(m[1]) + defaultEventHours) % 24;
    return `${String(h).padStart(2, "0")}:${m[2]}`;
  };
  document.addEventListener("input", (e) => {
    if (!e.target.matches(".form input[name=time]")) return;
    const end = e.target.form.querySelector("input[name=end_time]");
    const was = e.target.dataset.was ?? e.target.defaultValue;
    if (end && (end.value === "" || end.value === endAfter(was))) end.value = endAfter(e.target.value);
    e.target.dataset.was = e.target.value;
  });

  // Give the sticky search bar its backdrop only while it is stuck to the top,
  // which CSS can't detect: watch the page header above it, and call the bar
  // stuck once the header has scrolled up past the bar's sticky offset.
  let headObserver;
  const watchSearchBar = () => {
    headObserver?.disconnect();
    const bar = document.querySelector(".search-bar");
    const head = document.querySelector(".page-head");
    if (!bar || !head) return;
    const offset = parseFloat(getComputedStyle(bar).top) || 0;
    headObserver = new IntersectionObserver(
      ([entry]) => bar.classList.toggle("stuck", !entry.isIntersecting && entry.boundingClientRect.top < offset),
      { rootMargin: `${-offset}px 0px 0px 0px` },
    );
    headObserver.observe(head);
  };
  watchSearchBar();
  document.addEventListener("htmx:after:swap", (e) => {
    if (e.target === document.body) watchSearchBar();
  });

  // The event list is chronological and opens scrolled to the split between past
  // and upcoming gigs (#now). Only on page loads: search results replace just
  // #list, and must not scroll the search box away while typing.
  const scrollToNow = () => document.getElementById("now")?.scrollIntoView({ block: "start" });
  scrollToNow();
  document.addEventListener("htmx:after:swap", (e) => {
    // htmx 4 scrolls a new page to the top just before this event, after
    // htmx:after:settle, so scroll from here.
    if (e.target === document.body) requestAnimationFrame(scrollToNow);
  });

  // Logo contrast. Logos are shown on a dark background, which hides logos with
  // dark artwork on a transparent background. Once a logo has loaded, look at its
  // visible pixels and give it a light background (class "on-light") when most of
  // the artwork reads better on light than on dark.
  const LOGOS = "img.logo, img.hero-logo, img.logo-preview";
  const SAMPLE = 64; // logos are sampled at most this many pixels wide or high
  const decisions = new Map(); // logo URL -> needs a light background

  // Relative luminance (WCAG) of the dark logo background, --logo-dark: #0c0814.
  const DARK_BG = 0.0035;
  // Relative luminance of the light logo background, --logo-light: #f3eff8.
  const LIGHT_BG = 0.87;

  const linear = (c) => {
    c /= 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  };

  // needsLightBackground reports whether the logo's artwork contrasts better with
  // the light background than with the dark one.
  const needsLightBackground = (img) => {
    let w = img.naturalWidth || SAMPLE;
    let h = img.naturalHeight || SAMPLE;
    const scale = Math.min(1, SAMPLE / Math.max(w, h));
    w = Math.max(1, Math.round(w * scale));
    h = Math.max(1, Math.round(h * scale));

    const canvas = document.createElement("canvas");
    canvas.width = w;
    canvas.height = h;
    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    ctx.drawImage(img, 0, 0, w, h);
    const px = ctx.getImageData(0, 0, w, h).data;

    let ink = 0; // total opacity of all visible pixels
    let preferLight = 0; // ... of the pixels that contrast better on light
    for (let i = 0; i < px.length; i += 4) {
      const a = px[i + 3] / 255;
      if (a < 0.1) continue;
      const l = 0.2126 * linear(px[i]) + 0.7152 * linear(px[i + 1]) + 0.0722 * linear(px[i + 2]);
      ink += a;
      if ((LIGHT_BG + 0.05) / (l + 0.05) > (l + 0.05) / (DARK_BG + 0.05)) preferLight += a;
    }

    // An (almost) opaque image brings its own background, so leave it alone.
    if (ink === 0 || ink > 0.97 * w * h) return false;
    return preferLight > ink / 2;
  };

  const checkLogo = (img) => {
    if (!img.matches?.(LOGOS) || !img.complete) return;
    let light = decisions.get(img.src);
    if (light === undefined) {
      try {
        light = needsLightBackground(img);
      } catch {
        return; // the image couldn't be read (e.g. broken); keep the default background
      }
      decisions.set(img.src, light);
    }
    img.classList.toggle("on-light", light);
  };

  // Images fire "load" for every new page htmx swaps in; load doesn't bubble, so capture it.
  document.addEventListener("load", (e) => checkLogo(e.target), true);
  // Logos that finished loading before this deferred script ran.
  document.querySelectorAll(LOGOS).forEach(checkLogo);
})();
