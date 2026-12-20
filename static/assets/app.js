/* app.js — progressive enhancements only.
 * - Reveals copy buttons and copies code blocks to the clipboard.
 * - Updates the native <progress> reading indicator while an article scrolls.
 * Pages are fully usable without this file.
 */
(function () {
  "use strict";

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
