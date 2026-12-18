// SPDX-License-Identifier: AGPL-3.0-or-later
// The Activity screen's filter bar, made quicker with a keyboard.
//
// Without this file every part of the bar still works: Add filter is a
// popover of links, the time control a popover with a GET form, and each pill
// two links. This adds:
//
// - a search field over Add filter, which hides what does not match in every
//   section, with the arrow keys moving through what is left (a combobox over
//   a multi-select listbox) and Enter taking the option reached;
// - Shift or Alt with Enter or a click on an option, or on a row's actor,
//   project, kind or channel, excludes that term instead of adding it;
// - Arrow Down in an empty filter box opens Add filter;
// - an address in the old parameters is replaced by the one the screen means.
//
// The decisions (which words, what matches, what a key does) are in
// decide.js and covered by internal/web/jstest.
(function () {
  "use strict";
  var tix = window.tix;
  if (!tix || !document.addEventListener || !tix.afExclude || !tix.afMatches || !tix.afStep) {
    return;
  }

  var seq = 0;

  function bar() {
    return document.getElementById("activity-bar");
  }

  function canonical() {
    var b = bar();
    var want = b && b.getAttribute("data-af-canonical");
    if (!want || !window.history || !history.replaceState) {
      return;
    }
    if (location.pathname + location.search !== want) {
      history.replaceState(history.state, "", want + location.hash);
    }
  }

  function options(menu) {
    return Array.prototype.slice.call(menu.querySelectorAll("a.afopt"));
  }

  function shown(menu) {
    return options(menu).filter(function (a) {
      return !a.parentNode.hidden;
    });
  }

  function enhance(menu) {
    if (menu.tixAf) {
      return;
    }
    menu.tixAf = { index: -1 };
    var input = menu.querySelector("[data-af-search]");
    var list = menu.querySelector("[data-af-list]");
    if (!input || !list) {
      return;
    }
    seq++;
    list.id = list.id || "af-list-" + seq;
    list.setAttribute("role", "listbox");
    list.setAttribute("aria-multiselectable", "true");
    Array.prototype.forEach.call(menu.querySelectorAll("[data-af-group]"), function (ul) {
      ul.setAttribute("role", "group");
    });
    Array.prototype.forEach.call(menu.querySelectorAll(".afopt-row, .afopt-none"), function (li) {
      li.setAttribute("role", "presentation");
    });
    options(menu).forEach(function (a, i) {
      a.id = list.id + "-" + i;
      a.setAttribute("role", "option");
      a.setAttribute("tabindex", "-1");
      a.setAttribute("aria-selected", a.hasAttribute("data-af-selected") ? "true" : "false");
    });
    Array.prototype.forEach.call(menu.querySelectorAll("[data-af-not]"), function (a) {
      a.setAttribute("tabindex", "-1");
    });
    input.hidden = false;
    input.setAttribute("role", "combobox");
    input.setAttribute("aria-controls", list.id);
    input.setAttribute("aria-expanded", "true");
    input.setAttribute("aria-autocomplete", "list");
  }

  function highlight(menu, index) {
    var input = menu.querySelector("[data-af-search]");
    var list = shown(menu);
    options(menu).forEach(function (a) {
      a.classList.remove("is-active");
    });
    menu.tixAf.index = index;
    var a = list[index];
    if (!a) {
      input.removeAttribute("aria-activedescendant");
      return;
    }
    a.classList.add("is-active");
    input.setAttribute("aria-activedescendant", a.id);
    if (a.scrollIntoView) {
      a.scrollIntoView({ block: "nearest" });
    }
  }

  function search(menu) {
    var typed = menu.querySelector("[data-af-search]").value;
    var any = false;
    options(menu).forEach(function (a) {
      var hit = tix.afMatches(typed, a.textContent + " " + (a.getAttribute("data-af-term") || ""));
      a.parentNode.hidden = !hit;
      any = any || hit;
    });
    Array.prototype.forEach.call(menu.querySelectorAll("[data-af-group]"), function (ul) {
      var some = ul.querySelector(".afopt-row:not([hidden])");
      ul.hidden = !some && typed !== "";
      var head = ul.getAttribute("aria-labelledby");
      var h = head && document.getElementById(head);
      if (h && h.tagName === "H4") {
        h.hidden = ul.hidden;
      }
    });
    Array.prototype.forEach.call(menu.querySelectorAll("[data-af-section]"), function (sec) {
      sec.hidden = typed !== "" && !sec.querySelector("[data-af-group]:not([hidden]) .afopt-row:not([hidden])");
    });
    var empty = menu.querySelector("[data-af-empty]");
    if (empty) {
      empty.hidden = any;
    }
    highlight(menu, typed ? 0 : -1);
  }

  function go(a, exclude) {
    var target = a;
    if (exclude) {
      var not = a.parentNode.querySelector("[data-af-not]");
      if (not) {
        target = not;
      }
    }
    target.click();
  }

  document.addEventListener("toggle", function (event) {
    var menu = event.target;
    if (!menu || !menu.matches || !menu.matches("[data-af-menu]") || event.newState !== "open") {
      return;
    }
    enhance(menu);
    var input = menu.querySelector("[data-af-search]");
    if (input && !input.hidden) {
      input.value = "";
      search(menu);
      input.focus();
    }
  }, true);

  document.addEventListener("input", function (event) {
    var input = event.target;
    if (input && input.matches && input.matches("[data-af-search]")) {
      search(input.closest("[data-af-menu]"));
    }
  });

  document.addEventListener("keydown", function (event) {
    var el = event.target;
    if (!el || !el.matches || event.isComposing) {
      return;
    }
    if (el.matches("#activity-filter") && event.key === "ArrowDown" && el.value === "" &&
        el.getAttribute("aria-expanded") !== "true") {
      var menu = document.getElementById("af-add");
      if (menu && menu.showPopover) {
        event.preventDefault();
        menu.showPopover();
      }
      return;
    }
    if (!el.matches("[data-af-search]")) {
      return;
    }
    var owner = el.closest("[data-af-menu]");
    var list = shown(owner);
    var d = tix.afStep(event.key, list.length, owner.tixAf ? owner.tixAf.index : -1);
    if (d.act === "move") {
      event.preventDefault();
      highlight(owner, d.index);
    } else if (d.act === "take") {
      event.preventDefault();
      go(list[d.index], event.shiftKey || event.altKey);
    }
  });

  document.addEventListener("click", function (event) {
    if (!(event.shiftKey || event.altKey) || event.button !== 0) {
      return;
    }
    var a = event.target && event.target.closest ? event.target.closest("a") : null;
    if (!a) {
      return;
    }
    if (a.matches("a.afopt")) {
      event.preventDefault();
      go(a, true);
      return;
    }
    var term = a.getAttribute("data-af-term");
    if (!term && a.matches(".who-link")) {
      var row = a.closest("[data-af-actor]");
      term = row && row.getAttribute("data-af-actor");
    }
    if (!term || !a.closest("#live-feed")) {
      return;
    }
    event.preventDefault();
    var b = bar();
    var expr = tix.afExclude(b ? b.getAttribute("data-af-expr") : "", term);
    location.assign("/activity?filter=" + encodeURIComponent(expr));
  }, true);

  document.addEventListener("click", function (event) {
    var jump = event.target && event.target.closest ? event.target.closest("[data-af-jump]") : null;
    if (!jump) {
      return;
    }
    var menu = jump.closest("[data-af-menu]");
    var sec = document.getElementById("af-" + jump.getAttribute("data-af-jump"));
    if (!menu || !sec) {
      return;
    }
    event.preventDefault();
    var input = menu.querySelector("[data-af-search]");
    if (input && input.value) {
      input.value = "";
      search(menu);
    }
    if (sec.scrollIntoView) {
      sec.scrollIntoView({ block: "start" });
    }
    var first = sec.querySelector("a.afopt");
    var at = shown(menu).indexOf(first);
    if (menu.tixAf && at >= 0) {
      highlight(menu, at);
    }
    if (input && !input.hidden) {
      input.focus();
    }
  });

  canonical();
  document.addEventListener("htmx:load", canonical);
})();
