/* FDA-PH Product Registration Dossier — the local interface.
 *
 * Every rule lives in the Go package behind /api. This file reads the answers
 * and draws them. Everything is built with createElement and textContent: a
 * product name or a note is whatever the owner typed, and goes in as text. */
(function () {
  "use strict";

  var state = null;

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }
  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }
  function byId(id) { return document.getElementById(id); }
  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message || "";
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
  }

  /* Pesos and percentages travel as integers of hundredths, parsed from the
     typed string without floating-point arithmetic. */
  function toHundredths(raw) {
    var s = String(raw || "").replace(/[₱,\s]/g, "");
    if (s === "") return 0;
    var m = /^(\d{1,12})(?:\.(\d{1,2}))?$/.exec(s);
    if (!m) throw new Error("“" + raw + "” is not an amount (up to two decimals)");
    return parseInt(m[1], 10) * 100 + parseInt(((m[2] || "") + "00").slice(0, 2), 10);
  }
  function fromHundredths(n) {
    var whole = Math.floor(n / 100), frac = n % 100;
    return String(whole).replace(/\B(?=(\d{3})+(?!\d))/g, ",") + "." + (frac < 10 ? "0" : "") + frac;
  }
  function pesos(n) { return "₱" + fromHundredths(n); }

  function api(method, path, body) {
    var asOf = byId("asof").value;
    var url = path + (asOf ? (path.indexOf("?") < 0 ? "?" : "&") + "asOf=" + encodeURIComponent(asOf) : "");
    var opts = { method: method, headers: {} };
    if (body !== undefined) { opts.headers["Content-Type"] = "application/json"; opts.body = JSON.stringify(body); }
    return fetch(url, opts).then(function (res) {
      return res.json().then(function (data) {
        if (!res.ok) throw new Error(data.error || ("request failed: " + res.status));
        return data;
      });
    });
  }
  function save(method, path, body, okMessage) {
    return api(method, path, body).then(function (data) {
      state = data; render(); flash(okMessage, "ok"); return data;
    }).catch(function (err) { flash(err.message, "bad"); throw err; });
  }
  function load() {
    return api("GET", "/api/state").then(function (data) { state = data; render(); })
      .catch(function (err) { flash(err.message, "bad"); });
  }

  /* ---------- tabs ---------- */
  document.querySelectorAll("[data-tab]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      document.querySelectorAll("[data-tab]").forEach(function (b) { b.setAttribute("aria-pressed", String(b === btn)); });
      document.querySelectorAll(".panel").forEach(function (p) { p.hidden = p.id !== "panel-" + btn.getAttribute("data-tab"); });
      flash("");
    });
  });

  var STAGES = [["not_started", "Not started"], ["preparing", "Preparing the pack"], ["filed", "Filed"],
    ["under_review", "Under evaluation"], ["deficiency", "FDA asked for more"], ["approved", "Approved"]];
  function stageLabel(s) { for (var i = 0; i < STAGES.length; i++) if (STAGES[i][0] === s) return STAGES[i][1]; return s; }

  /* ---------- render ---------- */
  function render() {
    byId("data-file").textContent = state.dataFile;
    if (!byId("asof").value) byId("asof").value = state.asOf;
    renderOverview();
    renderBusiness();
    renderChecklist(byId("lto-checklist"), "lto", state.ltoChecklist);
    byId("lto-progress").textContent = progressText(state.ltoChecklist);
    renderStageForm(byId("lto-form"), state.lto, function (app) { return save("PUT", "/api/lto", app, "LTO saved."); });
    renderProducts();
    renderCPR();
    renderFees();
    renderSettings();
  }

  function renderReminders(list, items) {
    clear(list);
    items.forEach(function (r) {
      var li = el("li", r.level);
      li.appendChild(el("b", null, r.scope));
      li.appendChild(document.createTextNode(r.text));
      list.appendChild(li);
    });
  }

  function renderOverview() {
    renderReminders(byId("reminders"), state.reminders.length ? state.reminders : [{ level: "info", scope: "All clear", text: "Nothing needs doing as of this day." }]);
    var body = byId("timeline").tBodies[0];
    clear(body);
    state.timeline.forEach(function (m) {
      var tr = el("tr");
      tr.appendChild(el("td", null, m.scope));
      var tier = el("td");
      if (m.tier) tier.appendChild(el("span", "chip " + m.tier, m.tier === "outside" ? "outside FDA" : m.tier));
      tr.appendChild(tier);
      tr.appendChild(el("td", null, m.fileBy || "—"));
      tr.appendChild(el("td", null, (m.approveBy || "—") + (m.actual ? " ✓" : "")));
      tr.appendChild(el("td", null, m.note));
      body.appendChild(tr);
    });
  }

  function renderBusiness() {
    var b = state.business;
    byId("b-name").value = b.name; byId("b-address").value = b.address;
    byId("b-entity").value = b.entity; byId("b-activity").value = b.activity;
    byId("b-rep").checked = b.byRepresentative;
  }

  function progressText(rows) {
    var done = rows.filter(function (r) { return r.status !== "pending"; }).length;
    var req = rows.filter(function (r) { return r.status === "pending" && !r.optional; }).length;
    return done + " of " + rows.length + " marked · " + req + " required pending";
  }

  function renderChecklist(host, scope, rows) {
    clear(host);
    var ul = el("ul", "items");
    rows.forEach(function (r) {
      var li = el("li");
      var sel = el("select");
      sel.setAttribute("aria-label", "Status of " + r.title);
      [["pending", "Pending"], ["ready", "Ready"], ["na", "Not applicable"]].forEach(function (o) {
        var opt = el("option", null, o[1]); opt.value = o[0]; sel.appendChild(opt);
      });
      sel.value = r.status;
      var main = el("div");
      main.appendChild(el("div", "title", r.title));
      main.appendChild(el("div", "detail", r.detail));
      var meta = el("div", "meta");
      if (r.notarize) meta.appendChild(el("span", "tagn", "notarize — confirm"));
      if (r.optional) meta.appendChild(el("span", "tagn", "if it applies"));
      meta.appendChild(document.createTextNode(r.basis));
      main.appendChild(meta);
      var note = el("input");
      note.type = "text"; note.maxLength = 2000; note.value = r.note;
      note.placeholder = "Where the paper is kept, who is getting it";
      note.setAttribute("aria-label", "Note for " + r.title);
      main.appendChild(note);
      function push() {
        save("PUT", "/api/item", { scope: scope, id: r.id, status: sel.value, note: note.value }, "Saved: " + r.title).catch(function () {});
      }
      sel.addEventListener("change", push);
      note.addEventListener("change", push);
      li.appendChild(sel); li.appendChild(main);
      ul.appendChild(li);
    });
    host.appendChild(ul);
  }

  function renderStageForm(form, app, onSave) {
    clear(form);
    function field(label, input) {
      var f = el("div", "field"), l = el("label", null, label);
      input.id = form.id + "-" + label.replace(/\W+/g, "-").toLowerCase();
      l.htmlFor = input.id;
      f.appendChild(l); f.appendChild(input); form.appendChild(f);
      return input;
    }
    var stage = el("select");
    STAGES.forEach(function (s) { var o = el("option", null, s[1]); o.value = s[0]; stage.appendChild(o); });
    stage.value = app.stage;
    field("Stage", stage);
    var number = el("input"); number.type = "text"; number.maxLength = 100; number.value = app.number;
    field("Reference or certificate no.", number);
    var dates = {};
    [["filedOn", "Filed on"], ["lastActivityOn", "Last word from the FDA"], ["responseDueOn", "Response due (deficiency)"],
      ["approvedOn", "Approved on"], ["expiresOn", "Expires on (as printed)"]].forEach(function (d) {
      var i = el("input"); i.type = "date"; i.value = app[d[0]] || ""; dates[d[0]] = field(d[1], i);
    });
    var row = el("div", "btnrow"), btn = el("button", "btn primary", "Save application");
    btn.type = "submit"; row.appendChild(btn); form.appendChild(row);
    form.onsubmit = function (e) {
      e.preventDefault();
      var out = { stage: stage.value, number: number.value.trim() };
      Object.keys(dates).forEach(function (k) { out[k] = dates[k].value; });
      onSave(out).catch(function () {});
    };
  }

  /* ---------- products ---------- */
  function readAnswers() {
    function num(id) {
      var v = byId(id).value.trim();
      if (v === "") return null;
      if (!/^\d+(\.\d+)?$/.test(v)) throw new Error("“" + v + "” is not a number");
      return Number(v);
    }
    return {
      kind: byId("p-kind").value, storage: byId("p-storage").value, staple: byId("p-staple").value,
      hermetic: byId("p-hermetic").checked, acidified: byId("p-acidified").checked, readyToEat: byId("p-rte").checked,
      meatBased: byId("p-meat").checked, organic: byId("p-organic").checked, claims: byId("p-claims").checked,
      ph: num("p-ph"), aw: num("p-aw")
    };
  }
  function fillProduct(p) {
    var a = p ? p.answers : {};
    byId("p-id").value = p ? p.id : "";
    byId("p-name").value = p ? p.name : ""; byId("p-brand").value = p ? p.brand : "";
    byId("p-variants").value = p ? p.variants : 1;
    byId("p-kind").value = a.kind || "processed"; byId("p-storage").value = a.storage || "shelf_stable";
    byId("p-staple").value = a.staple || "";
    byId("p-hermetic").checked = !!a.hermetic; byId("p-acidified").checked = !!a.acidified; byId("p-rte").checked = !!a.readyToEat;
    byId("p-meat").checked = !!a.meatBased; byId("p-organic").checked = !!a.organic; byId("p-claims").checked = !!a.claims;
    byId("p-ph").value = a.ph == null ? "" : a.ph; byId("p-aw").value = a.aw == null ? "" : a.aw;
    byId("p-save").textContent = p ? "Save changes" : "Add product";
    preview();
  }
  function showClassification(host, c, itemCount) {
    clear(host);
    host.appendChild(el("div", "k", "Screening"));
    host.appendChild(el("div", "v", c.label));
    var ul = el("ul", "reasons");
    (c.reasons.length ? c.reasons : ["No measurement or answer moves it off the medium tier."]).forEach(function (r) { ul.appendChild(el("li", null, r)); });
    host.appendChild(ul);
    if (itemCount !== undefined) host.appendChild(el("div", "sub", itemCount + " documents in this product's CPR pack."));
  }
  var previewTimer = null;
  function preview() {
    clearTimeout(previewTimer);
    previewTimer = setTimeout(function () {
      var answers;
      try { answers = readAnswers(); } catch (err) { flash(err.message, "bad"); return; }
      api("POST", "/api/classify", answers).then(function (res) {
        showClassification(byId("classify-preview"), res.classification, res.items.length);
      }).catch(function (err) { flash(err.message, "bad"); });
    }, 150);
  }
  byId("product-form").addEventListener("input", preview);
  byId("product-form").addEventListener("change", preview);
  byId("p-clear").addEventListener("click", function () { fillProduct(null); });
  byId("product-form").addEventListener("submit", function (e) {
    e.preventDefault();
    var body;
    try {
      body = { id: byId("p-id").value, name: byId("p-name").value, brand: byId("p-brand").value,
        variants: parseInt(byId("p-variants").value, 10) || 1, answers: readAnswers() };
    } catch (err) { flash(err.message, "bad"); return; }
    save("PUT", "/api/product", body, "Product saved.").then(function () { fillProduct(null); }).catch(function () {});
  });

  function renderProducts() {
    var body = byId("product-table").tBodies[0];
    clear(body);
    byId("product-empty").hidden = state.products.length > 0;
    state.products.forEach(function (p) {
      var tr = el("tr");
      var name = el("td"); name.appendChild(el("div", null, p.name));
      if (p.brand) name.appendChild(el("div", "hint", p.brand));
      tr.appendChild(name);
      var tier = el("td"); tier.appendChild(el("span", "chip " + p.classification.tier, p.classification.label)); tr.appendChild(tier);
      tr.appendChild(el("td", "num", p.variants));
      tr.appendChild(el("td", null, p.outstanding.length ? p.outstanding.length + " pending" : "complete"));
      tr.appendChild(el("td", null, stageLabel(p.cpr.stage)));
      var act = el("td");
      var edit = el("button", "btn ghost small", "Edit"); edit.type = "button";
      edit.addEventListener("click", function () { fillProduct(p); byId("p-name").focus(); });
      var del = el("button", "btn ghost small", "Delete"); del.type = "button";
      del.addEventListener("click", function () {
        if (window.confirm("Delete " + p.name + " and everything recorded against it?")) save("DELETE", "/api/product?id=" + encodeURIComponent(p.id), undefined, "Deleted.").catch(function () {});
      });
      act.appendChild(edit); act.appendChild(del); tr.appendChild(act);
      body.appendChild(tr);
    });
  }

  function renderCPR() {
    var host = byId("cpr-list");
    clear(host);
    byId("cpr-empty").hidden = state.products.length > 0;
    state.products.forEach(function (p) {
      var card = el("div", "product-card");
      card.appendChild(el("h3", null, p.name + (p.brand ? " · " + p.brand : "") + " — " + p.variants + " variant(s)"));
      var c = el("div", "result-primary");
      showClassification(c, p.classification);
      card.appendChild(c);
      if (p.classification.tier === "outside") { host.appendChild(card); return; }
      var h = el("h4", null, "CPR document pack "); h.appendChild(el("span", "progress", progressText(p.checklist)));
      card.appendChild(h);
      var list = el("div"); card.appendChild(list);
      renderChecklist(list, p.id, p.checklist);
      card.appendChild(el("h4", null, "CPR application"));
      var form = el("form", "stage-form"); form.id = "cpr-form-" + p.id; card.appendChild(form);
      renderStageForm(form, p.cpr, function (app) { return save("PUT", "/api/cpr?id=" + encodeURIComponent(p.id), app, "CPR saved for " + p.name + "."); });
      host.appendChild(card);
    });
  }
  byId("print").addEventListener("click", function () { window.print(); });

  /* ---------- fees ---------- */
  function addOtherLine(line) {
    var row = el("div", "other-line");
    var label = el("input"); label.type = "text"; label.placeholder = "e.g. Notarization"; label.value = line ? line.label : "";
    label.setAttribute("aria-label", "Cost label");
    var amt = el("input"); amt.type = "text"; amt.inputMode = "decimal"; amt.placeholder = "₱"; amt.value = line ? fromHundredths(line.amount) : "";
    amt.setAttribute("aria-label", "Cost amount in pesos");
    var per = el("label", "check"); var cb = el("input"); cb.type = "checkbox"; cb.checked = !!(line && line.perVariant);
    per.appendChild(cb); per.appendChild(document.createTextNode("per variant"));
    var rm = el("button", "btn ghost small", "Remove"); rm.type = "button";
    rm.addEventListener("click", function () { row.remove(); });
    row.appendChild(label); row.appendChild(amt); row.appendChild(per); row.appendChild(rm);
    byId("other-lines").appendChild(row);
  }
  byId("add-line").addEventListener("click", function () { addOtherLine(null); });

  function renderFees() {
    var est = state.estimate, f = state.params.fees;
    byId("fee-total").textContent = state.totalText;
    byId("fee-sub").textContent = "LTO and CPR fees at your schedule, plus the surcharge per payment, plus your other costs.";
    renderReminders(byId("fee-warnings"), est.warnings.map(function (w) { return { level: "warn", scope: "Fees", text: w }; }));
    var body = byId("fee-table").tBodies[0];
    clear(body);
    est.rows.forEach(function (r) {
      var tr = el("tr");
      tr.appendChild(el("td", null, r.label));
      [String(r.count), pesos(r.unit), pesos(r.fee), pesos(r.lrf), pesos(r.total)].forEach(function (v) { tr.appendChild(el("td", "num", v)); });
      body.appendChild(tr);
    });
    var tot = el("tr", "total"); tot.appendChild(el("td", null, "Total")); for (var i = 0; i < 4; i++) tot.appendChild(el("td"));
    tot.appendChild(el("td", "num", state.totalText)); body.appendChild(tot);
    byId("f-lto").value = fromHundredths(f.lto);
    byId("f-low").value = fromHundredths(f.cpr.low); byId("f-medium").value = fromHundredths(f.cpr.medium); byId("f-high").value = fromHundredths(f.cpr.high);
    byId("f-lrf").value = fromHundredths(f.lrfBasisPoints); byId("f-lrfmin").value = fromHundredths(f.lrfMinimum);
    clear(byId("other-lines"));
    f.other.forEach(addOtherLine);
  }

  function saveParams(mutate, message) {
    var p = JSON.parse(JSON.stringify(state.params));
    try { mutate(p); } catch (err) { flash(err.message, "bad"); return; }
    save("PUT", "/api/params", p, message).catch(function () {});
  }
  byId("fee-form").addEventListener("submit", function (e) {
    e.preventDefault();
    saveParams(function (p) {
      p.fees.lto = toHundredths(byId("f-lto").value);
      p.fees.cpr = { low: toHundredths(byId("f-low").value), medium: toHundredths(byId("f-medium").value), high: toHundredths(byId("f-high").value) };
      p.fees.lrfBasisPoints = toHundredths(byId("f-lrf").value);
      p.fees.lrfMinimum = toHundredths(byId("f-lrfmin").value);
      p.fees.other = [];
      byId("other-lines").querySelectorAll(".other-line").forEach(function (row) {
        var inputs = row.querySelectorAll("input");
        if (!inputs[0].value.trim() && !inputs[1].value.trim()) return;
        p.fees.other.push({ label: inputs[0].value.trim(), amount: toHundredths(inputs[1].value), perVariant: inputs[2].checked });
      });
    }, "Fee schedule saved.");
  });

  /* ---------- settings ---------- */
  var SETTINGS = [["s-prepare", "prepareDays"], ["s-lto", "ltoReviewDays"], ["s-follow", "followUpDays"]];
  var REVIEW = [["s-low", "low"], ["s-medium", "medium"], ["s-high", "high"]];
  function renderSettings() {
    var p = state.params;
    SETTINGS.forEach(function (s) { byId(s[0]).value = p[s[1]]; });
    REVIEW.forEach(function (s) { byId(s[0]).value = p.cprReviewDays[s[1]]; });
    byId("s-tiers").value = p.expiryTiers.join(", ");
  }
  function intOf(id) {
    var v = byId(id).value.trim();
    if (!/^\d+$/.test(v)) throw new Error("“" + v + "” is not a whole number of days");
    return parseInt(v, 10);
  }
  byId("settings-form").addEventListener("submit", function (e) {
    e.preventDefault();
    saveParams(function (p) {
      SETTINGS.forEach(function (s) { p[s[1]] = intOf(s[0]); });
      REVIEW.forEach(function (s) { p.cprReviewDays[s[1]] = intOf(s[0]); });
      p.expiryTiers = byId("s-tiers").value.split(",").map(function (t) {
        t = t.trim(); if (!/^\d+$/.test(t)) throw new Error("“" + t + "” is not a number of days"); return parseInt(t, 10);
      });
    }, "Settings saved.");
  });
  byId("s-defaults").addEventListener("click", function () {
    saveParams(function (p) {
      var d = state.defaults;
      p.prepareDays = d.prepareDays; p.ltoReviewDays = d.ltoReviewDays; p.followUpDays = d.followUpDays;
      p.cprReviewDays = d.cprReviewDays; p.expiryTiers = d.expiryTiers;
    }, "Planning settings restored to the defaults.");
  });

  byId("business-form").addEventListener("submit", function (e) {
    e.preventDefault();
    save("PUT", "/api/business", { name: byId("b-name").value, address: byId("b-address").value,
      entity: byId("b-entity").value, activity: byId("b-activity").value, byRepresentative: byId("b-rep").checked }, "Establishment saved.").catch(function () {});
  });
  byId("asof").addEventListener("change", load);

  load().then(function () { fillProduct(null); });
})();
