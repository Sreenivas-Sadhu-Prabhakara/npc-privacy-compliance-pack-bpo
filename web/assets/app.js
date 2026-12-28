/* NPC Privacy Compliance Pack for BPO — the local interface.
 *
 * Every rule lives in the Go package behind /api: the three-condition breach
 * test, the 72-hour clock, the registration triage, the section 13 check on
 * sensitive personal information. This file reads the answers and draws them.
 * It works nothing out for itself, so there is no second copy of any rule to
 * drift out of step with the one that is tested.
 *
 * Everything is built with createElement and textContent rather than innerHTML:
 * a client name, a breach description and a category of personal data are
 * whatever the owner typed, and they go into the page as text, never as markup.
 */
(function () {
  "use strict";

  /* ---------- small helpers ---------- */

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function clear(node) {
    while (node.firstChild) node.removeChild(node.firstChild);
  }

  function byId(id) { return document.getElementById(id); }

  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message;
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
  }

  function api(method, path, body, raw) {
    var options = { method: method, headers: {} };
    if (body !== undefined && body !== null) {
      if (typeof body === "string") {
        options.headers["Content-Type"] = "text/csv";
        options.body = body;
      } else {
        options.headers["Content-Type"] = "application/json";
        options.body = JSON.stringify(body);
      }
    }
    return fetch(path, options).then(function (response) {
      var type = response.headers.get("Content-Type") || "";
      if (raw || type.indexOf("application/json") < 0) {
        if (!response.ok) throw new Error("the tool returned " + response.status);
        return response.text();
      }
      return response.json().then(function (payload) {
        if (!response.ok) throw new Error((payload && payload.error) || ("the tool returned " + response.status));
        return payload;
      });
    });
  }

  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  function lines(value) {
    return String(value || "").split("\n").map(function (s) { return s.trim(); })
      .filter(function (s) { return s.length > 0; });
  }

  function num(id) {
    var value = byId(id).value;
    if (value === "" || value === null) return 0;
    var parsed = Number(value);
    return isFinite(parsed) && parsed > 0 ? Math.floor(parsed) : 0;
  }

  // The <input type="date"> and <input type="datetime-local"> controls want
  // their own formats, and the API hands back RFC 3339. These two convert, and
  // nothing else in the file touches a date string.
  function toDateInput(stamp) {
    return stamp ? String(stamp).slice(0, 10) : "";
  }

  function toLocalInput(stamp) {
    return stamp ? String(stamp).slice(0, 16) : "";
  }

  function widthClass(done, total) {
    if (!total) return "w0";
    return "w" + (Math.round((done / total) * 10) * 10);
  }

  /* ---------- state the page keeps ---------- */

  var state = null;       // the last /api/state payload
  var editing = [];       // the categories in the activity form
  var lastManual = "";

  function basisInfo(code) {
    if (!state) return null;
    for (var i = 0; i < state.bases.length; i++) {
      if (state.bases[i].code === code) return state.bases[i];
    }
    return null;
  }

  function activityName(id) {
    if (!state) return id;
    for (var i = 0; i < state.activities.length; i++) {
      if (state.activities[i].id === id) return state.activities[i].name;
    }
    return id;
  }

  /* ---------- tabs ---------- */

  var tabs = Array.prototype.slice.call(document.querySelectorAll("[data-tab]"));

  function show(name) {
    tabs.forEach(function (button) {
      var on = button.getAttribute("data-tab") === name;
      button.setAttribute("aria-pressed", on ? "true" : "false");
      var panel = byId("panel-" + button.getAttribute("data-tab"));
      if (panel) panel.hidden = !on;
    });
    flash("");
    if (name === "breach") loadLedger();
  }

  tabs.forEach(function (button) {
    button.addEventListener("click", function () { show(button.getAttribute("data-tab")); });
  });

  /* ---------- where we stand ---------- */

  function drawCounts() {
    var box = byId("stand-counts");
    clear(box);
    var open = state.open.length;
    var overdue = 0;
    state.open.forEach(function (entry) { if (entry.assessment.overdue) overdue++; });

    [
      { n: state.activities.length, l: "processing activities", k: state.activities.length ? "" : "amber" },
      { n: state.counts.gap || 0, l: "gaps in the pack", k: (state.counts.gap || 0) ? "amber" : "green" },
      { n: state.counts.question || 0, l: "questions to answer", k: "grey" },
      { n: open, l: "breaches still owed", k: open ? "amber" : "green" },
      { n: overdue, l: "past 72 hours", k: overdue ? "red" : "green" },
      { n: state.incidents, l: "register entries", k: "grey" },
      { n: state.drills, l: "drills run", k: state.drills ? "green" : "amber" }
    ].forEach(function (cell) {
      var card = el("div", "c" + (cell.k ? " " + cell.k : ""));
      card.appendChild(el("div", "n", cell.n));
      card.appendChild(el("div", "l", cell.l));
      box.appendChild(card);
    });
  }

  // drawTriage renders the registration answer. It is used on two panels, so it
  // takes the host node.
  function drawTriage(host, triage, withTriggers) {
    clear(host);
    var tone = triage.verdict === "required" ? "yes"
      : triage.verdict === "unknown" ? "unknown" : "no";
    var panel = el("div", "verdict " + tone);
    panel.appendChild(el("div", "k", "Registration with the National Privacy Commission"));
    panel.appendChild(el("div", "v",
      triage.verdict === "required" ? "Appears to be mandatory"
        : triage.verdict === "unknown" ? "Cannot be answered yet"
          : "Not mandatory on these criteria"));
    panel.appendChild(el("div", "sub", triage.headline));
    if (triage.advice) panel.appendChild(el("p", "advice", triage.advice));
    if (triage.statusNote) panel.appendChild(el("p", "statusnote", triage.statusNote));
    if (triage.expiring) panel.appendChild(el("p", "expiring", triage.expiring));

    if (withTriggers && triage.triggers) {
      var list = el("ul", "triggers");
      triage.triggers.forEach(function (trigger) {
        var klass = !trigger.known ? "unsure" : trigger.met ? "met" : "unmet";
        var item = el("li", klass);
        item.appendChild(el("span", "mark", !trigger.known ? "unknown" : trigger.met ? "MET" : "not met"));
        var body = el("span");
        body.appendChild(document.createTextNode(trigger.text));
        body.appendChild(el("span", "cite", trigger.cite));
        item.appendChild(body);
        list.appendChild(item);
      });
      panel.appendChild(list);
    }
    host.appendChild(panel);
  }

  function drawFindings(host, findings) {
    clear(host);
    if (!findings.length) {
      host.appendChild(el("p", "empty", "Nothing outstanding that this tool can see. That is not a finding that the pack is complete — it only knows what you typed in."));
      return;
    }
    var list = el("ul", "findings");
    findings.forEach(function (finding) {
      var item = el("li", finding.level);
      if (finding.activity) item.appendChild(el("span", "where", activityName(finding.activity)));
      item.appendChild(document.createTextNode(finding.text));
      if (finding.cite) item.appendChild(el("span", "cite", finding.cite));
      list.appendChild(item);
    });
    host.appendChild(list);
  }

  function drawOpen() {
    var host = byId("stand-open");
    clear(host);
    if (!state.open.length) {
      host.appendChild(el("p", "empty", "Nothing open. Every entry in the register either needs no notification or has had its steps recorded."));
      return;
    }
    state.open.forEach(function (entry) {
      host.appendChild(drawEntry(entry, false));
    });
  }

  /* ---------- checklists ---------- */

  function drawChecklist(hostID, progressID, items) {
    var host = byId(hostID);
    clear(host);
    var list = el("ul", "checklist");
    var done = 0;
    items.forEach(function (item) {
      if (item.done) done++;
      var row = el("li", item.done ? "done" : "");
      var label = el("label");
      var box = document.createElement("input");
      box.type = "checkbox";
      box.checked = !!item.done;
      box.addEventListener("change", function () {
        api("PUT", "api/tick", { key: item.key, done: box.checked })
          .then(function () { return refresh(); })
          .catch(function (err) { box.checked = !box.checked; fail(err); });
      });
      label.appendChild(box);

      var text = el("span", "text");
      text.appendChild(document.createTextNode(item.text));
      var chip = el("span", "basis " + item.basis,
        item.basis === "statute" ? "fixed by law" : item.basis === "guidance" ? "NPC guidance" : "our own suggestion");
      var cite = el("span", "cite");
      cite.appendChild(chip);
      if (item.cite) {
        cite.appendChild(document.createTextNode(" "));
        cite.appendChild(el("span", "basis", item.cite));
      }
      text.appendChild(cite);
      label.appendChild(text);
      row.appendChild(label);
      list.appendChild(row);
    });
    host.appendChild(list);

    var progress = byId(progressID);
    clear(progress);
    var bar = el("span", "bar");
    bar.appendChild(el("i", widthClass(done, items.length)));
    progress.appendChild(bar);
    progress.appendChild(el("span", null, done + " of " + items.length));
  }

  /* ---------- records of processing ---------- */

  function drawRecords() {
    var body = byId("records-table").querySelector("tbody");
    clear(body);
    byId("records-empty").hidden = state.activities.length > 0;

    state.activities.forEach(function (activity) {
      var row = el("tr", activity.categories.some(function (c) { return c.sensitive; }) ? "sensitive" : "");

      var first = el("td");
      first.appendChild(el("strong", null, activity.name));
      first.appendChild(el("span", "sub2", activity.purpose));
      row.appendChild(first);

      var role = el("td");
      role.appendChild(document.createTextNode(
        activity.role === "pic" ? "Controller" : activity.role === "pip" ? "Processor" : "Both"));
      if (activity.system) role.appendChild(el("span", "sub2", activity.system));
      row.appendChild(role);

      row.appendChild(el("td", null, activity.client || "—"));

      var data = el("td");
      var labels = activity.categories.map(function (c) { return c.label; });
      data.appendChild(document.createTextNode(labels.length ? labels.join(", ") : "—"));
      var sensitive = activity.categories.filter(function (c) { return c.sensitive; })
        .map(function (c) { return c.label; });
      if (sensitive.length) data.appendChild(el("span", "sub2", "sensitive: " + sensitive.join(", ")));
      row.appendChild(data);

      var ground = el("td", "mono");
      var info = basisInfo(activity.basis);
      ground.appendChild(document.createTextNode(info ? info.cite : activity.basis));
      if (info) ground.appendChild(el("span", "sub2", info.label));
      row.appendChild(ground);

      var count = el("td", "num mono");
      count.appendChild(document.createTextNode(activity.subjectCount ? String(activity.subjectCount) : "—"));
      if (activity.sensitiveSubjectCount) {
        count.appendChild(el("span", "sub2", activity.sensitiveSubjectCount + " sensitive"));
      }
      row.appendChild(count);

      var issues = state.findings.filter(function (f) { return f.activity === activity.id; });
      var gaps = issues.filter(function (f) { return f.level === "gap"; }).length;
      var questions = issues.filter(function (f) { return f.level === "question"; }).length;
      var review = el("td", "mono");
      review.appendChild(document.createTextNode(gaps ? gaps + " gap" + (gaps === 1 ? "" : "s") : "—"));
      if (questions) review.appendChild(el("span", "sub2", questions + " to check"));
      row.appendChild(review);

      var acts = el("td", "acts");
      var edit = el("button", null, "Edit");
      edit.type = "button";
      edit.addEventListener("click", function () { loadActivity(activity); });
      acts.appendChild(edit);
      var remove = el("button", "danger", "Remove");
      remove.type = "button";
      remove.addEventListener("click", function () {
        api("DELETE", "api/activity?id=" + encodeURIComponent(activity.id))
          .then(function () { flash("Removed “" + activity.name + "”.", "ok"); return refresh(); })
          .catch(fail);
      });
      acts.appendChild(remove);
      row.appendChild(acts);

      body.appendChild(row);
    });
  }

  function drawStarters() {
    var host = byId("starters");
    clear(host);
    var grid = el("div", "starters");
    state.starters.forEach(function (starter) {
      var card = el("div", "starter");
      card.appendChild(el("h4", null, starter.label));
      card.appendChild(el("p", null, starter.note));
      var button = el("button", null, "Add this activity");
      button.type = "button";
      button.addEventListener("click", function () {
        api("POST", "api/starter?label=" + encodeURIComponent(starter.label))
          .then(function (saved) {
            flash("Added “" + saved.name + "”. Now edit it to match what your business actually does.", "ok");
            return refresh();
          })
          .catch(fail);
      });
      card.appendChild(button);
      grid.appendChild(card);
    });
    host.appendChild(grid);
  }

  /* ---------- the activity form ---------- */

  function drawCategories() {
    var host = byId("a-categories");
    clear(host);
    if (!editing.length) {
      host.appendChild(el("p", "empty", "No category of personal data yet. Until there is one, the sensitivity, the ground and every breach assessment that touches this activity rest on nothing."));
      return;
    }
    var grid = el("div", "catlist");
    editing.forEach(function (category, index) {
      var card = el("div", "cat" + (category.sensitive ? " sens" : ""));
      card.appendChild(el("span", "label", category.label));

      var toggle = el("label");
      var box = document.createElement("input");
      box.type = "checkbox";
      box.checked = !!category.sensitive;
      box.addEventListener("change", function () {
        editing[index].sensitive = box.checked;
        drawCategories();
      });
      toggle.appendChild(box);
      toggle.appendChild(document.createTextNode("sensitive"));
      card.appendChild(toggle);

      var remove = el("button", null, "×");
      remove.type = "button";
      remove.setAttribute("aria-label", "Remove " + category.label);
      remove.addEventListener("click", function () {
        editing.splice(index, 1);
        drawCategories();
      });
      card.appendChild(remove);
      grid.appendChild(card);
    });
    host.appendChild(grid);
  }

  function addCategory(label, sensitive) {
    label = String(label || "").trim();
    if (!label) return;
    var key = label.toLowerCase();
    for (var i = 0; i < editing.length; i++) {
      if (editing[i].label.toLowerCase() === key) return;
    }
    editing.push({ label: label, sensitive: !!sensitive });
    drawCategories();
  }

  function drawQuickCategories() {
    var host = byId("a-quickcats");
    clear(host);
    var datalist = byId("cat-suggestions");
    clear(datalist);
    state.suggestions.forEach(function (suggestion) {
      var option = document.createElement("option");
      option.value = suggestion.label;
      datalist.appendChild(option);

      var button = el("button", suggestion.limb ? "sens" : null, suggestion.label);
      button.type = "button";
      if (suggestion.why) button.title = suggestion.why;
      button.addEventListener("click", function () { addCategory(suggestion.label, !!suggestion.limb); });
      host.appendChild(button);
    });
  }

  function drawBasisHelp() {
    var host = byId("a-basis-help");
    clear(host);
    var info = basisInfo(byId("a-basis").value);
    if (!info) return;
    host.appendChild(document.createTextNode(info.summary));
    if (info.caution) {
      host.appendChild(document.createElement("br"));
      host.appendChild(el("strong", null, "Check: "));
      host.appendChild(document.createTextNode(info.caution));
    }
    host.appendChild(el("span", "cite", info.cite));
  }

  function loadActivity(activity) {
    byId("activity-heading").textContent = "Edit “" + activity.name + "”";
    byId("a-id").value = activity.id;
    byId("a-name").value = activity.name;
    byId("a-role").value = activity.role;
    byId("a-purpose").value = activity.purpose;
    byId("a-client").value = activity.client || "";
    byId("a-system").value = activity.system || "";
    byId("a-subjects").value = (activity.subjects || []).join("\n");
    byId("a-basis").value = activity.basis;
    byId("a-basisnote").value = activity.basisNote || "";
    byId("a-recipients").value = activity.recipients || "";
    byId("a-retention").value = activity.retention || "";
    byId("a-security").value = activity.security || "";
    byId("a-offshore").checked = !!activity.offshore;
    byId("a-offshorenote").value = activity.offshoreNote || "";
    byId("a-offshore-field").hidden = !activity.offshore;
    byId("a-automated").checked = !!activity.automated;
    byId("a-count").value = activity.subjectCount || "";
    byId("a-scount").value = activity.sensitiveSubjectCount || "";
    editing = (activity.categories || []).map(function (c) {
      return { label: c.label, sensitive: !!c.sensitive };
    });
    drawCategories();
    drawBasisHelp();
    show("activity");
  }

  function resetActivityForm() {
    byId("activity-heading").textContent = "Add a processing activity";
    byId("activity-form").reset();
    byId("a-id").value = "";
    byId("a-offshore-field").hidden = true;
    editing = [];
    drawCategories();
    drawBasisHelp();
  }

  byId("a-addcat").addEventListener("click", function () {
    var input = byId("a-newcat");
    var known = null;
    state.suggestions.forEach(function (suggestion) {
      if (suggestion.label.toLowerCase() === input.value.trim().toLowerCase()) known = suggestion;
    });
    addCategory(input.value, known ? !!known.limb : false);
    input.value = "";
    input.focus();
  });

  byId("a-newcat").addEventListener("keydown", function (event) {
    if (event.key === "Enter") {
      event.preventDefault();
      byId("a-addcat").click();
    }
  });

  byId("a-basis").addEventListener("change", drawBasisHelp);
  byId("a-offshore").addEventListener("change", function () {
    byId("a-offshore-field").hidden = !byId("a-offshore").checked;
  });
  byId("activity-reset").addEventListener("click", resetActivityForm);

  byId("activity-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var payload = {
      id: byId("a-id").value || "",
      name: byId("a-name").value,
      purpose: byId("a-purpose").value,
      role: byId("a-role").value,
      client: byId("a-client").value,
      system: byId("a-system").value,
      subjects: lines(byId("a-subjects").value),
      categories: editing,
      basis: byId("a-basis").value,
      basisNote: byId("a-basisnote").value,
      recipients: byId("a-recipients").value,
      offshore: byId("a-offshore").checked,
      offshoreNote: byId("a-offshorenote").value,
      retention: byId("a-retention").value,
      security: byId("a-security").value,
      automated: byId("a-automated").checked,
      subjectCount: num("a-count"),
      sensitiveSubjectCount: num("a-scount"),
      updatedAt: null
    };
    api("PUT", "api/activity", payload)
      .then(function (saved) {
        flash("Saved “" + saved.name + "”.", "ok");
        resetActivityForm();
        return refresh();
      })
      .then(function () { show("records"); })
      .catch(fail);
  });

  /* ---------- the DPO and organisation forms ---------- */

  byId("dpo-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var payload = {
      dpo: {
        name: byId("d-name").value,
        position: byId("d-position").value,
        email: byId("d-email").value,
        phone: byId("d-phone").value,
        designated: byId("d-designated").value || null,
        instrument: byId("d-instrument").value,
        registered: !!byId("d-registeredon").value,
        registeredOn: byId("d-registeredon").value || null,
        published: byId("d-published").value,
        cops: lines(byId("d-cops").value),
        notes: byId("d-notes").value
      }
    };
    api("PUT", "api/settings", payload)
      .then(function (fresh) { state = fresh; draw(); flash("Saved the DPO record.", "ok"); })
      .catch(fail);
  });

  byId("org-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var payload = {
      org: {
        name: byId("o-name").value,
        trade: byId("o-trade").value,
        address: byId("o-address").value,
        registration: byId("o-registration").value,
        headcount: num("o-headcount"),
        sensitiveSubjects: num("o-sensitive"),
        riskyProcessing: byId("o-risk").value,
        email: byId("o-email").value,
        phone: ""
      }
    };
    api("PUT", "api/settings", payload)
      .then(function (fresh) { state = fresh; draw(); flash("Saved the organisation.", "ok"); })
      .catch(fail);
  });

  byId("settings-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var payload = {
      settings: {
        employeeThreshold: num("s-empthreshold"),
        sensitiveThreshold: num("s-sensthreshold"),
        registrationStatus: byId("s-status").value,
        registrationRef: byId("s-ref").value,
        registrationFiled: byId("s-filed").value || null,
        registrationExpires: byId("s-expires").value || null,
        annualReportDue: byId("s-annual").value,
        manualReviewed: byId("s-manualreviewed").value || null,
        piaReviewed: byId("s-piareviewed").value || null,
        ticks: {}
      }
    };
    api("PUT", "api/settings", payload)
      .then(function (fresh) { state = fresh; draw(); flash("Saved.", "ok"); })
      .catch(fail);
  });

  function drawForms() {
    byId("o-name").value = state.org.name || "";
    byId("o-trade").value = state.org.trade || "";
    byId("o-address").value = state.org.address || "";
    byId("o-registration").value = state.org.registration || "";
    byId("o-email").value = state.org.email || "";
    byId("o-headcount").value = state.org.headcount || "";
    byId("o-sensitive").value = state.org.sensitiveSubjects || "";
    byId("o-risk").value = state.org.riskyProcessing || "";

    byId("d-name").value = state.dpo.name || "";
    byId("d-position").value = state.dpo.position || "";
    byId("d-email").value = state.dpo.email || "";
    byId("d-phone").value = state.dpo.phone || "";
    byId("d-designated").value = toDateInput(state.dpo.designated);
    byId("d-registeredon").value = toDateInput(state.dpo.registeredOn);
    byId("d-instrument").value = state.dpo.instrument || "";
    byId("d-published").value = state.dpo.published || "";
    byId("d-cops").value = (state.dpo.cops || []).join("\n");
    byId("d-notes").value = state.dpo.notes || "";

    byId("s-empthreshold").value = state.settings.employeeThreshold;
    byId("s-sensthreshold").value = state.settings.sensitiveThreshold;
    byId("s-status").value = state.settings.registrationStatus;
    byId("s-ref").value = state.settings.registrationRef || "";
    byId("s-filed").value = toDateInput(state.settings.registrationFiled);
    byId("s-expires").value = toDateInput(state.settings.registrationExpires);
    byId("s-annual").value = state.settings.annualReportDue || "";
    byId("s-manualreviewed").value = toDateInput(state.settings.manualReviewed);
    byId("s-piareviewed").value = toDateInput(state.settings.piaReviewed);
  }

  /* ---------- the breach register ---------- */

  function drawEntry(entry, withForm) {
    var incident = entry.incident;
    var assessment = entry.assessment;
    var klass = "entry";
    if (incident.drill) klass += " drill";
    else if (assessment.verdict === "required") klass += " required";
    else if (assessment.verdict === "assume-required") klass += " assume";
    else klass += " settled";
    if (assessment.correctedBy) klass += " superseded";

    var card = el("div", klass);

    var head = el("div", "head");
    head.appendChild(el("span", "ref", incident.ref));
    head.appendChild(el("span", "title", incident.title));
    if (incident.drill) head.appendChild(el("span", "flagd drill", "DRILL"));
    if (assessment.overdue) head.appendChild(el("span", "flagd corrected", "PAST 72 HOURS"));
    if (assessment.correctedBy) head.appendChild(el("span", "flagd corrected", "corrected by " + assessment.correctedBy));
    if (incident.corrects) head.appendChild(el("span", "flagd", "corrects " + incident.corrects));
    card.appendChild(head);

    card.appendChild(el("p", "verdictline", assessment.headline));

    if (assessment.deadline) {
      var clock = el("div", "clock");
      var tone = assessment.overdue ? "past" : "";
      clock.appendChild(el("span", "left " + tone, assessment.remainingText));
      clock.appendChild(el("span", null, "deadline " + assessment.deadline));
      clock.appendChild(el("span", null, "knew " + incident.discovered));
      card.appendChild(clock);
    }
    if (assessment.recordLagText) card.appendChild(el("p", "lag", assessment.recordLagText));
    if (assessment.noDelay) card.appendChild(el("p", "nodelay", assessment.noDelayWhy));

    var dl = el("dl");
    function pair(key, value) {
      if (!value && value !== 0) return;
      var wrap = el("div");
      wrap.appendChild(el("dt", null, key));
      wrap.appendChild(el("dd", null, value));
      dl.appendChild(wrap);
    }
    pair("Entry written", incident.recordedAt);
    pair("Affected data subjects", incident.subjects ? incident.subjects : "not estimated");
    pair("Sensitive data involved", incident.sensitive);
    pair("Acquired by an outsider", incident.acquired);
    pair("Real risk of serious harm", incident.seriousHarm);
    if (incident.activities && incident.activities.length) {
      pair("Records of processing", incident.activities.map(activityName).join(", "));
    }
    pair("Systems affected", incident.systems);
    if (assessment.fullReportDue) pair("Full report due", assessment.fullReportDue);
    card.appendChild(dl);

    if (incident.description) {
      var desc = el("dl");
      var wrap = el("div");
      wrap.appendChild(el("dt", null, "Nature of the breach"));
      wrap.appendChild(el("dd", null, incident.description));
      desc.appendChild(wrap);
      card.appendChild(desc);
    }

    var steps = el("ul", "runbook");
    assessment.steps.forEach(function (step) {
      var row = el("li", step.done ? (step.late ? "done late" : "done") : (step.overdue || (assessment.overdue && step.due) ? "overdue" : ""));
      row.appendChild(el("span", "tick", step.done ? "✓" : "○"));
      var body = el("span");
      body.appendChild(document.createTextNode(step.text));
      var meta = [];
      if (step.done && step.at) meta.push("recorded " + step.at + (step.late ? ", after it was due on " + step.due : ""));
      if (!step.done && step.due) meta.push((step.overdue ? "past due since " : "due ") + step.due);
      if (step.cite) meta.push(step.cite);
      if (meta.length) body.appendChild(el("span", "cite", meta.join(" · ")));
      row.appendChild(body);
      steps.appendChild(row);
    });
    card.appendChild(steps);

    if (assessment.fullReportFrom) {
      card.appendChild(el("p", "lag", assessment.fullReportFrom));
    }

    if (incident.events && incident.events.length) {
      var events = el("ul", "events");
      incident.events.forEach(function (event) {
        var row = el("li");
        row.appendChild(el("span", "when", event.at + " "));
        var label = "";
        state.eventKinds.forEach(function (kind) { if (kind.code === event.kind) label = kind.label; });
        row.appendChild(document.createTextNode(label || event.kind));
        if (event.note) row.appendChild(document.createTextNode(" — " + event.note));
        if (event.by) row.appendChild(document.createTextNode(" (recorded by " + event.by + ")"));
        row.appendChild(el("span", "when", " · written " + event.recordedAt));
        events.appendChild(row);
      });
      card.appendChild(events);
    }

    if (assessment.gaps && assessment.gaps.length) {
      var gaps = el("ul", "gapslist");
      assessment.gaps.forEach(function (gap) { gaps.appendChild(el("li", null, gap)); });
      card.appendChild(gaps);
    }

    var actions = el("div", "btnrow");
    var draft = el("a", "btn ghost", incident.drill ? "Draft (drill)" : "Notification draft");
    draft.href = "api/notification.md?ref=" + encodeURIComponent(incident.ref);
    draft.setAttribute("download", "");
    actions.appendChild(draft);
    if (!assessment.correctedBy) {
      var correct = el("button", "btn ghost", "Append a correction");
      correct.type = "button";
      correct.addEventListener("click", function () {
        byId("i-corrects").value = incident.ref;
        byId("i-title").value = incident.title + " — corrected";
        byId("i-drill").checked = !!incident.drill;
        byId("i-title").focus();
        flash("Fill in the corrected facts and append. Entry " + incident.ref + " stays in the register.", "ok");
      });
      actions.appendChild(correct);
    }
    card.appendChild(actions);

    if (withForm !== false && !assessment.correctedBy) card.appendChild(eventForm(incident.ref));
    return card;
  }

  function eventForm(ref) {
    var form = document.createElement("form");
    form.className = "eventform";

    var kindField = el("div", "field");
    kindField.appendChild(el("label", null, "Record a step"));
    var kind = document.createElement("select");
    state.eventKinds.forEach(function (option) {
      var node = document.createElement("option");
      node.value = option.code;
      node.textContent = option.label;
      kind.appendChild(node);
    });
    var kindBox = el("div", "inp");
    kindBox.appendChild(kind);
    kindField.appendChild(kindBox);
    form.appendChild(kindField);

    var whenField = el("div", "field");
    whenField.appendChild(el("label", null, "When it happened"));
    var when = document.createElement("input");
    when.type = "datetime-local";
    var whenBox = el("div", "inp");
    whenBox.appendChild(when);
    whenField.appendChild(whenBox);
    form.appendChild(whenField);

    var noteField = el("div", "field wide");
    noteField.appendChild(el("label", null, "Note, and who recorded it"));
    var note = document.createElement("input");
    note.type = "text";
    note.maxLength = 2000;
    note.placeholder = "what was done";
    var noteBox = el("div", "inp");
    noteBox.appendChild(note);
    noteField.appendChild(noteBox);
    var by = document.createElement("input");
    by.type = "text";
    by.maxLength = 200;
    by.placeholder = "recorded by";
    var byBox = el("div", "inp");
    byBox.appendChild(by);
    noteField.appendChild(byBox);
    form.appendChild(noteField);

    var row = el("div", "btnrow wide");
    var submit = el("button", "btn primary", "Append this step");
    submit.type = "submit";
    row.appendChild(submit);
    form.appendChild(row);

    form.addEventListener("submit", function (event) {
      event.preventDefault();
      api("POST", "api/event", {
        ref: ref,
        event: { kind: kind.value, at: when.value || null, note: note.value, by: by.value, recordedAt: null }
      })
        .then(function () { flash("Appended to " + ref + ".", "ok"); return refresh(); })
        .then(loadLedger)
        .catch(fail);
    });
    return form;
  }

  function loadLedger() {
    if (!state) return Promise.resolve();
    var drills = byId("ledger-drills").checked ? "yes" : "no";
    return api("GET", "api/ledger?drills=" + drills)
      .then(function (payload) {
        var host = byId("ledger-body");
        clear(host);
        if (!payload.entries.length) {
          host.appendChild(el("p", "empty", "Nothing in the register yet. Run a drill: the register takes one, numbers it apart, and the runbook behaves exactly as it would on the day."));
          return;
        }
        payload.entries.forEach(function (entry) { host.appendChild(drawEntry(entry, true)); });
      })
      .catch(fail);
  }

  byId("ledger-drills").addEventListener("change", function () { loadLedger().catch(fail); });

  byId("incident-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var picked = Array.prototype.slice.call(byId("i-activities").selectedOptions)
      .map(function (option) { return option.value; });
    var payload = {
      ref: "",
      recordedAt: null,
      drill: byId("i-drill").checked,
      title: byId("i-title").value,
      discovered: byId("i-discovered").value || null,
      description: byId("i-description").value,
      activities: picked,
      systems: byId("i-systems").value,
      subjects: num("i-subjects"),
      sensitive: byId("i-sensitive").value,
      acquired: byId("i-acquired").value,
      seriousHarm: byId("i-harm").value,
      harm: byId("i-harmnote").value,
      measures: byId("i-measures").value,
      corrects: byId("i-corrects").value,
      events: null
    };
    api("POST", "api/incident", payload)
      .then(function (saved) {
        flash("Appended " + saved.ref + " to the register. It cannot be edited or deleted — append a correction if anything is wrong.", "ok");
        byId("incident-form").reset();
        return refresh();
      })
      .then(loadLedger)
      .catch(fail);
  });

  byId("annual-run").addEventListener("click", function () {
    var year = byId("annual-year").value;
    api("GET", "api/annual?year=" + encodeURIComponent(year))
      .then(function (report) {
        var host = byId("annual-body");
        clear(host);
        var counts = el("div", "counts");
        [
          { n: report.total, l: "incidents in " + report.year, k: "grey" },
          { n: report.notifiable, l: "notification required", k: report.notifiable ? "red" : "green" },
          { n: report.undecided, l: "still undecided", k: report.undecided ? "amber" : "green" },
          { n: report.notRequired, l: "no notification needed", k: "grey" },
          { n: report.overdue, l: "past 72 hours", k: report.overdue ? "red" : "green" },
          { n: report.drills, l: "drills (not reported)", k: "grey" }
        ].forEach(function (cell) {
          var card = el("div", "c " + cell.k);
          card.appendChild(el("div", "n", cell.n));
          card.appendChild(el("div", "l", cell.l));
          counts.appendChild(card);
        });
        host.appendChild(counts);
        host.appendChild(el("p", "note", report.dueNote
          ? "You have recorded the submission date as: " + report.dueNote
          : "No submission date is recorded. This tool asserts none — take it from the Commission's current notice and set it under Data & settings."));
        if (!report.total) {
          host.appendChild(el("p", "empty", "Nothing to report for that year. The report is still owed: a nil return is a return."));
        }
        report.entries.forEach(function (assessment) {
          var line = el("p", "verdictline");
          line.appendChild(el("span", "basis", assessment.ref));
          line.appendChild(document.createTextNode(" " + assessment.headline));
          host.appendChild(line);
        });
      })
      .catch(fail);
  });

  /* ---------- the generated manual ---------- */

  byId("manual-preview").addEventListener("click", function () {
    api("GET", "api/manual.md", null, true)
      .then(function (text) {
        lastManual = text;
        var body = byId("manual-body");
        body.textContent = text;
        body.hidden = false;
        flash("Generated. Every “[TO FILL IN: …]” is a fact this tool does not have — it will not invent one.", "ok");
      })
      .catch(fail);
  });

  byId("manual-print").addEventListener("click", function () {
    if (!lastManual) { flash("Generate the manual first.", "bad"); return; }
    window.print();
  });

  /* ---------- CSV import ---------- */

  byId("import-run").addEventListener("click", function () {
    var input = byId("import-file");
    if (!input.files || !input.files.length) {
      flash("Choose a CSV file first.", "bad");
      return;
    }
    var reader = new FileReader();
    reader.onload = function () {
      api("POST", "api/activities.csv?mode=" + encodeURIComponent(byId("import-mode").value), String(reader.result))
        .then(function (report) {
          var host = byId("import-report");
          clear(host);
          host.appendChild(el("p", "note", "Loaded. The pack now holds " + report.activities +
            " processing activities. The breach register was not touched."));
          if (report.warnings.length) {
            host.appendChild(el("p", "note", report.warnings.length + " row(s) could not be read and were skipped:"));
            var list = el("ul", "warn-list");
            report.warnings.forEach(function (warning) { list.appendChild(el("li", null, warning)); });
            host.appendChild(list);
          }
          return refresh();
        })
        .catch(fail);
    };
    reader.onerror = function () { flash("That file could not be read.", "bad"); };
    reader.readAsText(input.files[0]);
  });

  /* ---------- drawing it all ---------- */

  function fillSelect(select, options, value, label) {
    var current = select.value;
    clear(select);
    options.forEach(function (option) {
      var node = document.createElement("option");
      node.value = option[value];
      node.textContent = option[label];
      select.appendChild(node);
    });
    if (current) select.value = current;
  }

  function draw() {
    byId("data-file").textContent = state.dataFile;
    byId("data-file").title = state.dataFile;
    byId("data-file-full").textContent = state.dataFile;

    fillSelect(byId("a-role"), state.roles, "code", "label");
    fillSelect(byId("a-basis"), state.bases.map(function (basis) {
      return { code: basis.code, label: basis.cite + " — " + basis.label };
    }), "code", "label");
    drawQuickCategories();
    drawBasisHelp();

    var activities = byId("i-activities");
    var chosen = Array.prototype.slice.call(activities.selectedOptions).map(function (o) { return o.value; });
    clear(activities);
    state.activities.forEach(function (activity) {
      var option = document.createElement("option");
      option.value = activity.id;
      option.textContent = activity.name;
      option.selected = chosen.indexOf(activity.id) >= 0;
      activities.appendChild(option);
    });

    var corrects = byId("i-corrects");
    var keep = corrects.value;
    clear(corrects);
    var none = document.createElement("option");
    none.value = "";
    none.textContent = "Not a correction";
    corrects.appendChild(none);
    state.open.forEach(function (entry) {
      if (entry.assessment.correctedBy) return;
      var option = document.createElement("option");
      option.value = entry.incident.ref;
      option.textContent = entry.incident.ref + " — " + entry.incident.title;
      corrects.appendChild(option);
    });
    corrects.value = keep;

    drawCounts();
    drawTriage(byId("stand-triage"), state.triage, false);
    drawTriage(byId("reg-triage"), state.triage, true);
    drawOpen();
    drawFindings(byId("stand-findings"), state.findings);
    drawChecklist("reg-checklist", "reg-progress", state.checklists.registration);
    drawChecklist("dpo-checklist", "dpo-progress", state.checklists.dpo);
    drawChecklist("manual-checklist", "manual-progress", state.checklists.manual);
    drawRecords();
    drawStarters();
    drawForms();
  }

  function refresh() {
    return api("GET", "api/state").then(function (fresh) {
      state = fresh;
      draw();
      return null;
    });
  }

  api("GET", "api/state")
    .then(function (fresh) {
      state = fresh;
      byId("annual-year").value = Number(String(fresh.now).slice(0, 4));
      draw();
      resetActivityForm();
    })
    .catch(function (err) {
      flash("The tool could not be reached: " + (err.message || err), "bad");
    });
})();
