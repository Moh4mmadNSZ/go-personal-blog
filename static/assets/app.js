/* app.js — progressive enhancements only.
 * - Adds the mobile navigation toggle and keeps it accessible.
 * - Reveals sections gently on scroll (skipped for reduced motion).
 * - Reveals copy buttons and copies code blocks to the clipboard.
 * - Updates the native <progress> reading indicator while an article scrolls.
 * Pages are fully usable without this file.
 */
(function () {
  "use strict";

  var root = document.documentElement;
  root.classList.add("js");

  // Mobile navigation ------------------------------------------------------
  var header = document.querySelector("[data-site-header]");
  var toggle = header ? header.querySelector(".nav-toggle") : null;
  var menu = header ? header.querySelector(".site-nav") : null;

  if (header && toggle && menu) {
    toggle.hidden = false;

    var setNav = function (open) {
      header.classList.toggle("nav-open", open);
      toggle.setAttribute("aria-expanded", open ? "true" : "false");
      var label = toggle.querySelector(".nav-toggle-text");
      if (label) {
        label.textContent = open ? "Close" : "Menu";
      }
    };

    toggle.addEventListener("click", function () {
      setNav(!header.classList.contains("nav-open"));
    });

    menu.addEventListener("click", function (event) {
      if (event.target.closest("a")) {
        setNav(false);
      }
    });

    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && header.classList.contains("nav-open")) {
        setNav(false);
        toggle.focus();
      }
    });

    window.addEventListener(
      "resize",
      function () {
        if (window.innerWidth > 860 && header.classList.contains("nav-open")) {
          setNav(false);
        }
      },
      { passive: true }
    );
  }

  // Scroll reveal ----------------------------------------------------------
  var revealItems = document.querySelectorAll("[data-reveal]");
  var reduceMotion =
    window.matchMedia &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  if (revealItems.length > 0) {
    if (reduceMotion || !("IntersectionObserver" in window)) {
      revealItems.forEach(function (item) {
        item.classList.add("is-visible");
      });
    } else {
      var observer = new IntersectionObserver(
        function (entries, obs) {
          entries.forEach(function (entry) {
            if (entry.isIntersecting) {
              entry.target.classList.add("is-visible");
              obs.unobserve(entry.target);
            }
          });
        },
        { rootMargin: "0px 0px -8% 0px", threshold: 0.08 }
      );
      revealItems.forEach(function (item) {
        observer.observe(item);
      });
    }
  }

  // Code copy buttons ------------------------------------------------------
  var copyButtons = document.querySelectorAll("[data-copy]");

  if (copyButtons.length > 0) {
    var live = document.createElement("div");
    live.className = "sr-only";
    live.setAttribute("role", "status");
    live.setAttribute("aria-live", "polite");
    // Keep the status region inside the main landmark rather than directly
    // under <body>.
    (document.querySelector("main") || document.body).appendChild(live);

    var announce = function (message) {
      live.textContent = "";
      window.setTimeout(function () {
        live.textContent = message;
      }, 50);
    };

    copyButtons.forEach(function (button) {
      button.hidden = false;

      button.addEventListener("click", function () {
        var wrap = button.closest(".code-wrap");
        var code = wrap ? wrap.querySelector("pre code") : null;
        if (!code) {
          return;
        }
        var text = code.textContent || "";

        var finish = function (ok) {
          if (ok) {
            button.textContent = "Copied";
            button.setAttribute("data-state", "copied");
            button.setAttribute("aria-label", "Copied to clipboard");
            announce("Code copied to clipboard.");
          } else {
            button.textContent = "Copy failed";
            button.setAttribute("data-state", "error");
            button.setAttribute("aria-label", "Copy failed");
            announce("Could not copy code to clipboard.");
          }
          window.setTimeout(function () {
            button.textContent = "Copy";
            button.removeAttribute("data-state");
            button.setAttribute("aria-label", "Copy code to clipboard");
          }, 2000);
        };

        if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
          navigator.clipboard.writeText(text).then(
            function () {
              finish(true);
            },
            function () {
              finish(false);
            }
          );
        } else {
          finish(false);
        }
      });
    });
  }

  // Reading progress -------------------------------------------------------
  var progress = document.querySelector(".reading-progress");
  var article = document.querySelector("[data-article]");

  if (progress && article) {
    var ticking = false;

    var update = function () {
      ticking = false;
      var rect = article.getBoundingClientRect();
      var total = rect.height - window.innerHeight;
      var value = 100;
      if (total > 0) {
        var read = Math.min(Math.max(-rect.top, 0), total);
        value = Math.round((read / total) * 100);
      }
      progress.value = value;
    };

    var requestUpdate = function () {
      if (!ticking) {
        ticking = true;
        window.requestAnimationFrame(update);
      }
    };

    window.addEventListener("scroll", requestUpdate, { passive: true });
    window.addEventListener("resize", requestUpdate, { passive: true });
    update();
  }
})();
