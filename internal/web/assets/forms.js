// SPDX-License-Identifier: AGPL-3.0-or-later
// The create and settings forms: Add with details, New project and a
// project's settings, each marked form[data-form].
//
// Ctrl+Enter, or Cmd+Enter, submits through requestSubmit, so the browser's
// own required checks and assets/busy.js still run. Escape inside a popover
// or the task dialog is theirs and is left alone; in a disclosure it closes the
// disclosure, and in a form drawn in place after a refusal it follows the
// form's Cancel link.
//
// An action dialog (dialog[data-dlg], internal/web/actiondlg.go) opens from
// its button, a[data-dlg-open], which is a link to the same screen with the
// dialog drawn in place when scripting is off. Here the link opens the dialog
// as a modal one instead: focus stays inside it, Escape and Cancel close it,
// and focus goes back to the button. A dialog the server drew open, because
// the address asked for it or a submission from it was refused, is turned
// into the modal one as soon as it is on the page.
//
// The new project form suggests its key from the name as the name is typed,
// until the reader types a key of their own, and says what the project's
// tasks will be numbered.
//
// The one-line add box, input[data-quickadd], asks the server what its line
// will set a moment after the reader stops typing and draws the answer in the
// row its data-quickadd-target names. Only the latest answer is drawn, so a
// slow reply never overwrites a newer one.
//
// An ordered list of choices, ol[data-colorder] such as the columns of a task
// export, has an up and a down button on each row, button[data-colmove]. A
// click moves the row, so the order the form posts its checkboxes in is the
// order the reader arranged. Focus stays on the button that was pressed.
//
// A list of like inputs, such as the First admins of a new tenant, has an
// Add another button, button[data-addrow], naming the list. A click copies
// the list's last row, empty and without its refusal, and focuses it; the
// button hides once the list holds data-addrow-max rows. It is hidden until
// this script is here, and without it the rows the server drew are all.
//
// A housekeeping rule's number of days, label.hkdays, is shown only while its
// select[data-hk-mode] says "days"; choosing that option moves focus into it.
//
// Everything here is decoration over an ordinary form post: with scripting
// off every form still submits, and the keyboard line stays hidden because
// nothing would honour it.
(function () {
  "use strict";

  // Bulgarian is the one non-Latin language the interface speaks, so a name
  // typed in it still yields a key. The table is the official streamlined
  // transliteration.
  var CYRILLIC = {
    "а": "a", "б": "b", "в": "v", "г": "g", "д": "d", "е": "e", "ж": "zh",
    "з": "z", "и": "i", "й": "y", "к": "k", "л": "l", "м": "m", "н": "n",
    "о": "o", "п": "p", "р": "r", "с": "s", "т": "t", "у": "u", "ф": "f",
    "х": "h", "ц": "ts", "ч": "ch", "ш": "sh", "щ": "sht", "ъ": "a", "ь": "y",
    "ю": "yu", "я": "ya",
  };

  var MAX = 12;

  // suggestKey derives a project key from a name: the first word that has a
  // letter in it, lower case, letters and digits only, at most MAX long, with
  // a number added when the key is already taken. Empty when nothing usable
  // is left.
  function suggestKey(name, taken) {
    var plain = "";
    var lower = String(name || "").toLowerCase();
    for (var i = 0; i < lower.length; i++) {
      var c = lower.charAt(i);
      plain += Object.prototype.hasOwnProperty.call(CYRILLIC, c) ? CYRILLIC[c] : c;
    }
    plain = plain.normalize ? plain.normalize("NFD").replace(/[̀-ͯ]/g, "") : plain;
    var words = plain.split(/[^a-z0-9]+/);
    var key = "";
    for (var j = 0; j < words.length; j++) {
      var word = words[j].replace(/^[0-9]+/, "");
      if (word) {
        key = word.slice(0, MAX);
        break;
      }
    }
    if (!key) return "";
    var used = {};
    for (var k = 0; k < (taken || []).length; k++) used[String(taken[k]).toLowerCase()] = true;
    if (!used[key]) return key;
    for (var n = 2; n < 100; n++) {
      var candidate = key.slice(0, MAX - String(n).length) + n;
      if (!used[candidate]) return candidate;
    }
    return key;
  }

  function closestForm(node) {
    return node && node.closest ? node.closest("form[data-form]") : null;
  }

  function preview(form) {
    var target = form.querySelector("[data-key-target]");
    var shown = form.querySelector("[data-key-preview]");
    if (!target || !shown) return;
    shown.textContent = (target.value.trim() || target.placeholder || "key").toUpperCase() + "-1";
  }

  var QUICK_DELAY = 200;
  var quickSeq = 0;
  var quickTimer = null;

  // quickURL carries the box's project too, so the preview can say when the
  // line asks for a state that project's workflow starts no new task in.
  function quickURL(input) {
    var url = input.getAttribute("data-quickadd") + "?title=" + encodeURIComponent(input.value);
    var elements = input.form && input.form.elements;
    var project = elements && elements.namedItem ? elements.namedItem("project_ref") : null;
    if (project && project.value) url += "&project_ref=" + encodeURIComponent(project.value);
    return url;
  }

  // onQuickInput schedules the preview for the box's current line, reporting
  // whether the input was a quick-add box at all.
  function onQuickInput(input) {
    if (!input || !input.hasAttribute || !input.hasAttribute("data-quickadd")) return false;
    var target = document.getElementById(input.getAttribute("data-quickadd-target"));
    if (!target) return true;
    if (quickTimer) clearTimeout(quickTimer);
    var seq = ++quickSeq;
    quickTimer = setTimeout(function () {
      quickTimer = null;
      if (!input.value.trim()) {
        target.innerHTML = "";
        return;
      }
      fetch(quickURL(input), { credentials: "same-origin" })
        .then(function (resp) { return resp.ok ? resp.text() : null; })
        .then(function (html) { if (html !== null && seq === quickSeq) target.innerHTML = html; })
        .catch(function () {});
    }, QUICK_DELAY);
    return true;
  }

  function onInput(event) {
    var input = event.target;
    if (onQuickInput(input)) return;
    var form = closestForm(input);
    if (!form) return;
    if (input.hasAttribute("data-key-target")) {
      if (input.value.trim()) input.setAttribute("data-key-edited", "");
      else input.removeAttribute("data-key-edited");
      preview(form);
      return;
    }
    if (!input.hasAttribute("data-key-source")) return;
    var target = form.querySelector("[data-key-target]");
    if (!target || target.hasAttribute("data-key-edited")) return;
    var taken = (target.getAttribute("data-taken") || "").split(" ").filter(Boolean);
    target.value = suggestKey(input.value, taken);
    preview(form);
  }

  function onKeydown(event) {
    var form = closestForm(event.target);
    if (!form) return;
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      if (form.requestSubmit) form.requestSubmit();
      else form.submit();
      return;
    }
    if (event.key !== "Escape" || event.defaultPrevented) return;
    if (form.closest("[popover]") || form.closest("dialog")) return;
    var fold = form.closest("details[open]");
    if (fold) {
      event.preventDefault();
      fold.open = false;
      var summary = fold.querySelector("summary");
      if (summary) summary.focus();
      return;
    }
    var cancel = form.querySelector("[data-form-cancel]");
    if (cancel && cancel.href) {
      event.preventDefault();
      window.location.assign(cancel.href);
    }
  }

  function reveal(root) {
    var scope = root || document;
    var mac = /Mac|iPhone|iPad/.test((window.navigator && window.navigator.platform) || "");
    var lines = scope.querySelectorAll("[data-form-keys]");
    for (var i = 0; i < lines.length; i++) {
      lines[i].hidden = false;
      var mod = lines[i].querySelector("[data-form-mod]");
      if (mod && mac) mod.textContent = "⌘";
    }
    var adders = scope.querySelectorAll("button[data-addrow]");
    for (var a = 0; a < adders.length; a++) adders[a].hidden = rowsFull(adders[a]);
    var forms = scope.querySelectorAll("form[data-form]");
    for (var j = 0; j < forms.length; j++) {
      var target = forms[j].querySelector("[data-key-target]");
      if (target && target.value.trim()) target.setAttribute("data-key-edited", "");
      preview(forms[j]);
    }
  }

  // shortLabels puts every compact project picker's options in their short
  // form, the key alone, while the screen is narrow and back when it widens.
  // A native select cuts its text at the end, so on a phone the name is what
  // goes and the key stays whole (projectlabel.go).
  function shortLabels(scope, narrow) {
    var options = (scope || document).querySelectorAll("option[data-short]");
    for (var i = 0; i < options.length; i++) {
      var o = options[i];
      if (!o.hasAttribute("data-full")) o.setAttribute("data-full", o.textContent);
      o.textContent = narrow ? o.getAttribute("data-short") : o.getAttribute("data-full");
    }
  }

  // -- action dialogs -------------------------------------------------------

  var dialogOpener = null;

  function firstField(dlg) {
    var field = dlg.querySelector("[aria-invalid=\"true\"]") ||
      dlg.querySelector("input:not([type=hidden]):not([disabled]), select:not([disabled]), textarea:not([disabled])");
    return field || dlg.querySelector("[data-dlg-close]");
  }

  // showDialog opens one action dialog as a modal one, remembering what to
  // give focus back to.
  function showDialog(dlg, from) {
    if (!dlg || typeof dlg.showModal !== "function") return false;
    if (dlg.open) dlg.close();
    dlg.classList.remove("is-inplace");
    dialogOpener = from || null;
    dlg.showModal();
    var field = firstField(dlg);
    if (field && typeof field.focus === "function") field.focus();
    return true;
  }

  // forgetDialog takes the dialog out of the address once it is closed, the
  // parameter and the fragment naming it both, so a reload does not open it
  // again and nothing on the screen stays marked as the place it landed.
  function forgetDialog(id) {
    var loc = window.location;
    if (!loc || !window.history || !window.history.replaceState) return;
    var named = id && loc.hash === "#" + id;
    if (loc.search.indexOf("dialog=") < 0 && !named) return;
    var q = loc.search.slice(1).split("&").filter(function (p) { return p && p.indexOf("dialog=") !== 0; }).join("&");
    window.history.replaceState(window.history.state, "", loc.pathname + (q ? "?" + q : "") + (named ? "" : loc.hash));
  }

  function onDialogClose(event) {
    var dlg = event.target;
    if (!dlg || !dlg.hasAttribute || !dlg.hasAttribute("data-dlg")) return;
    forgetDialog(dlg.id);
    var back = dialogOpener;
    dialogOpener = null;
    if (back && document.contains(back) && typeof back.focus === "function") back.focus();
  }

  function onDialogClick(event) {
    var target = event.target;
    if (!target || typeof target.closest !== "function") return;
    var close = target.closest("[data-dlg-close]");
    if (close) {
      var dlg = close.closest("dialog[data-dlg]");
      if (dlg && typeof dlg.close === "function" && !dlg.classList.contains("is-inplace")) {
        event.preventDefault();
        event.stopPropagation();
        dlg.close();
      }
      return;
    }
    var open = target.closest("[data-dlg-open]");
    if (!open || event.button > 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    if (showDialog(document.getElementById(open.getAttribute("data-dlg-open")), open)) {
      event.preventDefault();
      event.stopPropagation();
    }
  }

  // promote turns a dialog the server drew open in place into the modal one.
  function promote(scope) {
    var drawn = (scope || document).querySelectorAll("dialog[data-dlg].is-inplace[open]");
    for (var i = 0; i < drawn.length; i++) {
      var opener = document.querySelector("[data-dlg-open=\"" + drawn[i].id + "\"]");
      showDialog(drawn[i], opener);
    }
  }

  // onHousekeepingMode shows a rule's days beside "After a number of days"
  // and hides them for any other choice.
  function onHousekeepingMode(event) {
    var select = event.target;
    if (!select || !select.hasAttribute || !select.hasAttribute("data-hk-mode")) return;
    var row = select.closest(".hkinputs");
    var days = row ? row.querySelector(".hkdays") : null;
    if (!days) return;
    days.hidden = select.value !== "days";
    var input = days.querySelector("input");
    if (!days.hidden && input && typeof input.focus === "function") input.focus();
  }

  // onColumnMove moves a row of an ordered choice list up or down by one.
  function onColumnMove(event) {
    var target = event.target;
    if (!target || typeof target.closest !== "function") return false;
    var btn = target.closest("button[data-colmove]");
    if (!btn) return false;
    var row = btn.closest("li");
    var list = row ? row.parentNode : null;
    if (!list) return false;
    event.preventDefault();
    var up = btn.getAttribute("data-colmove") === "up";
    var other = up ? row.previousElementSibling : row.nextElementSibling;
    if (!other) return true;
    list.insertBefore(up ? row : other, up ? other : row);
    if (typeof btn.focus === "function") btn.focus();
    return true;
  }

  // rowsList is the list an Add another button grows.
  function rowsList(btn) {
    var id = btn.getAttribute("data-addrow");
    return id ? document.getElementById(id) : null;
  }

  // rowsFull reports whether the button's list holds as many rows as it may.
  function rowsFull(btn) {
    var list = rowsList(btn);
    var most = parseInt(btn.getAttribute("data-addrow-max"), 10);
    return !list || (most > 0 && list.children.length >= most);
  }

  // onAddRow appends an empty copy of a list's last row.
  function onAddRow(event) {
    var target = event.target;
    if (!target || typeof target.closest !== "function") return false;
    var btn = target.closest("button[data-addrow]");
    if (!btn) return false;
    event.preventDefault();
    var list = rowsList(btn);
    var last = list ? list.lastElementChild : null;
    if (!last || rowsFull(btn)) return true;
    var row = last.cloneNode(true);
    var notes = row.querySelectorAll(".field-error");
    for (var i = 0; i < notes.length; i++) notes[i].remove();
    var input = row.querySelector("input");
    if (input) {
      input.value = "";
      input.removeAttribute("value");
      input.removeAttribute("aria-invalid");
      input.removeAttribute("aria-describedby");
      input.id = list.id + "-" + list.children.length;
    }
    list.appendChild(row);
    btn.hidden = rowsFull(btn);
    if (input && typeof input.focus === "function") input.focus();
    return true;
  }

  window.tixForms = {
    suggestKey: suggestKey, onKeydown: onKeydown, onInput: onInput, reveal: reveal, shortLabels: shortLabels,
    showDialog: showDialog, onDialogClick: onDialogClick, promote: promote, onHousekeepingMode: onHousekeepingMode,
    forgetDialog: forgetDialog,
    onColumnMove: onColumnMove, onAddRow: onAddRow,
  };

  if (typeof document === "undefined" || !document.addEventListener) return;
  document.addEventListener("keydown", onKeydown);
  document.addEventListener("input", onInput);
  document.addEventListener("change", onHousekeepingMode);
  document.addEventListener("click", onDialogClick, true);
  document.addEventListener("click", onColumnMove);
  document.addEventListener("click", onAddRow);
  document.addEventListener("close", onDialogClose, true);
  reveal(document);
  promote(document);
  var narrow = window.matchMedia ? window.matchMedia("(max-width: 639px)") : null;
  function fit(scope) { if (narrow) shortLabels(scope, narrow.matches); }
  fit(document);
  if (narrow && narrow.addEventListener) narrow.addEventListener("change", function () { fit(document); });
  document.addEventListener("htmx:load", function (event) {
    var scope = event.target && event.target.querySelectorAll ? event.target : document;
    reveal(scope);
    fit(scope);
    promote(scope);
  });
})();
