"use strict";
// Kube Drills UI: vanilla JS, no build step. Talks to the engine's JSON API.

const $ = (sel, el = document) => el.querySelector(sel);
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

const S = {
  library: null,   // {domains, tasks, exams, lint}
  state: null,     // current attempt view
  view: "labs",
  q: 1,            // selected question idx
  results: {},     // idx -> grade (fresh)
  solutions: {},   // idx -> text (revealed)
  tips: {},        // idx -> true when the lab tips are open
  fast: {},        // idx -> true when the fast route is open
  filter: "",      // labs filter text
  busy: {},        // idx -> label while checking
};

// ------------------------------------------------------------------ api

async function api(method, path, body) {
  const opt = { method, headers: { "X-CKA": "ui" } };
  if (body !== undefined) { opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  const r = await fetch(path, opt);
  const data = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(data.error || r.statusText);
  return data;
}

function toast(msg, err = false) {
  const t = document.createElement("div");
  t.className = "toast" + (err ? " err" : "");
  t.textContent = msg;
  document.body.appendChild(t);
  setTimeout(() => t.remove(), err ? 6000 : 2500);
}

// ------------------------------------------------------------------ routing

function route() {
  const [view, arg] = location.hash.replace(/^#/, "").split("/");
  S.view = view || (S.state?.attempt ? "attempt" : "path");
  if (S.view === "attempt" && arg) S.q = +arg || 1;
  render();
}
window.addEventListener("hashchange", route);
document.getElementById("tabs").addEventListener("click", (e) => {
  const v = e.target.dataset?.view;
  if (v) location.hash = v === "attempt" ? `attempt/${S.q}` : v;
});

// ------------------------------------------------------------------ polling

let pollTimer = null;
async function refresh() {
  try {
    S.state = await api("GET", "/api/state");
  } catch (e) { /* engine restarting */ }
  renderChrome();
  if (S.view === "attempt") renderAttempt();
  const preparing = S.state?.attempt?.status === "preparing";
  clearTimeout(pollTimer);
  pollTimer = setTimeout(refresh, preparing ? 1000 : 5000);
}

// ------------------------------------------------------------------ icons

const svg = (d, extra = "") => `<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" ${extra}>${d}</svg>`;
const I = {
  check: svg('<path d="M3.5 8.5l3 3 6-7"/>', 'stroke-width="2.2"'),
  x: svg('<path d="M4.5 4.5l7 7M11.5 4.5l-7 7"/>', 'stroke-width="2.2"'),
  search: svg('<circle cx="7" cy="7" r="4.5"/><path d="M10.5 10.5L14 14"/>'),
  play: svg('<path d="M5 3.5v9l7-4.5z" fill="currentColor" stroke="none"/>'),
  note: svg('<path d="M4 1.5h5.5L12.5 4.5v10h-8.5zM9.5 1.5v3h3M6 8h4.5M6 10.5h4.5"/>'),
  bolt: svg('<path d="M9 1.5 3.5 9H8l-1 5.5L12.5 7H8z"/>'),
  bulb: svg('<path d="M6 12.5h4M6.5 14.5h3M8 1.5a4.5 4.5 0 0 0-2.6 8.2c.4.3.6.7.6 1.2v.6h4v-.6c0-.5.2-.9.6-1.2A4.5 4.5 0 0 0 8 1.5z"/>'),
  code: svg('<path d="M5.5 4.5L2 8l3.5 3.5M10.5 4.5L14 8l-3.5 3.5"/>'),
  reset: svg('<path d="M2.5 8a5.5 5.5 0 1 0 1.6-3.9M2.5 2.5v3h3"/>'),
  flag: svg('<path d="M3.5 14.5v-12M3.5 2.5h8l-1.5 3 1.5 3h-8"/>'),
  stop: svg('<rect x="4" y="4" width="8" height="8" rx="1.5"/>'),
  grade: svg('<path d="M2.5 13.5h11M4.5 11V7M8 11V3.5M11.5 11V5.5"/>'),
  list: svg('<path d="M5.5 4h8M5.5 8h8M5.5 12h8M2.5 4h.01M2.5 8h.01M2.5 12h.01"/>', 'stroke-width="1.8"'),
  term: svg('<rect x="1.5" y="2.5" width="13" height="11" rx="2"/><path d="M4.5 6.5l2 1.5-2 1.5M8.5 10h3"/>'),
  warn: svg('<path d="M8 2l6.5 11.5h-13zM8 6.5v3M8 11.5h.01"/>'),
  route: svg('<circle cx="4" cy="12" r="1.8"/><circle cx="12" cy="4" r="1.8"/><path d="M5.8 12h3.7a2.5 2.5 0 0 0 0-5h-3a2.5 2.5 0 0 1 0-5h3.7"/>'),
  clock: svg('<circle cx="8" cy="9" r="5.5"/><path d="M8 6.5V9l1.6 1.2M6.5 1.8h3"/>'),
  chev: svg('<path d="M6 4l4 4-4 4"/>'),
  plus: svg('<path d="M8 3.5v9M3.5 8h9"/>'),
  chevL: svg('<path d="M10 4l-4 4 4 4"/>'),
};

// ------------------------------------------------------------------ chrome

function renderChrome() {
  markLive();
  const a = S.state?.attempt;
  $("#tab-attempt").hidden = !a;
  $("#chip").hidden = !a;
  document.querySelectorAll("#tabs button").forEach((b) => b.classList.toggle("active", b.dataset.view === S.view));
  if (!a) return;
  const prep = a.status === "preparing";
  $("#chip-dot").className = "live-dot" + (prep ? " preparing" : "");
  $("#chip-kind").textContent = a.kind;
  $("#chip-title").textContent = a.title + (prep ? " · preparing" : "");
  tickTimer();
}
$("#chip").addEventListener("click", (e) => { if (!e.target.closest("[data-end]")) location.hash = `attempt/${S.q}`; });

let timerBase = null; // {remaining, at}
function fmtClock(sec, hours) {
  const abs = Math.abs(sec), h = Math.floor(abs / 3600), m = Math.floor((abs % 3600) / 60), s = abs % 60;
  const body = hours ? `${h}:${String(m).padStart(2, "0")}` : `${Math.floor(abs / 60)}`;
  return (sec < 0 ? "+" : "") + `${body}:${String(s).padStart(2, "0")}`;
}

// optional lab timer: off, stopwatch, or a countdown. Remembered across labs;
// it runs from when setup finished, or from the last restart.
const labTimer = {
  get mode() { return localStorage.getItem("cka.labTimer") || "off"; },
  set mode(v) { localStorage.setItem("cka.labTimer", v); },
  start(a) {
    const r = +localStorage.getItem(`cka.labTimerStart.${a.id}`);
    return r || (a.started_at ? Date.parse(a.started_at) : null);
  },
  restart(a) { localStorage.setItem(`cka.labTimerStart.${a.id}`, String(Date.now())); labTimer.warned = null; },
  warned: null,
};
$("#lab-timer-mode").value = labTimer.mode;
$("#lab-timer-mode").addEventListener("change", (e) => {
  labTimer.mode = e.target.value;
  const a = S.state?.attempt;
  if (a?.kind === "lab" && e.target.value !== "off") labTimer.restart(a); // a fresh countdown from now
  tickTimer();
});
$("#lab-timer-reset").addEventListener("click", () => { const a = S.state?.attempt; if (a) { labTimer.restart(a); tickTimer(); toast("timer restarted"); } });

function tickTimer() {
  const el = $("#timer");
  const st = S.state, a = st?.attempt;
  const isLab = a?.kind === "lab" && a.status === "active";
  $("#lab-timer").hidden = !isLab;
  if (isLab) {
    const mode = labTimer.mode, start = labTimer.start(a);
    $("#lab-timer-reset").hidden = mode === "off";
    if (mode === "off" || !start) { el.hidden = true; return; }
    const elapsed = Math.max(0, Math.floor((Date.now() - start) / 1000));
    el.hidden = false;
    if (mode === "up") { el.textContent = fmtClock(elapsed); el.className = "timer"; return; }
    const left = +mode * 60 - elapsed;
    el.textContent = fmtClock(left);
    el.className = "timer" + (left < 0 ? " over" : left < 60 ? " low" : "");
    if (left <= 0 && labTimer.warned !== a.id + ":" + start) {
      labTimer.warned = a.id + ":" + start;
      toast(`${mode} minutes up. In the exam you'd flag this and move on.`, true);
    }
    return;
  }
  if (!a || a.kind !== "exam" || st.remaining_s == null) { el.hidden = true; return; }
  if (!timerBase || timerBase.id !== a.id || Math.abs(timerBase.remaining - st.remaining_s) > 3) {
    timerBase = { id: a.id, remaining: st.remaining_s, at: Date.now() };
  }
  const left = timerBase.remaining - Math.floor((Date.now() - timerBase.at) / 1000);
  el.hidden = false;
  el.textContent = fmtClock(left, true);
  el.className = "timer" + (left < 0 ? " over" : left < 900 ? " low" : "");
}
setInterval(tickTimer, 1000);

// ------------------------------------------------------------------ views

async function render() {
  renderChrome();
  const v = $("#view");
  v.className = S.view === "attempt" ? "attempt" : "";
  if (S.view === "path") await renderPath(v);
  else if (S.view === "labs") await renderLabs(v);
  else if (S.view === "exams") await renderExams(v);
  else if (S.view === "history") return renderHistory(v);
  else if (S.view === "tips") return renderTips(v);
  else if (S.view === "attempt") return renderAttempt();
  markLive();
}

// liveAttempt is the lab or exam in progress, if any.
function liveAttempt() {
  const a = S.state?.attempt;
  return a && (a.status === "active" || a.status === "preparing") ? a : null;
}

// markLive turns the Start button of whatever is in progress into Resume,
// and back again once it ends.
function markLive() {
  const live = liveAttempt();
  document.querySelectorAll("#view [data-start-lab], #view [data-start-lesson], #view [data-start-exam]").forEach((b) => {
    const { kind, ref } = startTarget(b);
    const on = live && live.kind === kind && live.ref === ref;
    if (on && b.dataset.orig == null) { b.dataset.orig = b.innerHTML; b.innerHTML = `${I.play}Resume`; b.classList.add("resume"); }
    else if (!on && b.dataset.orig != null) { b.innerHTML = b.dataset.orig; delete b.dataset.orig; b.classList.remove("resume"); }
  });
}

// startTarget reads what a Start button starts: a lab, a lesson or an exam.
function startTarget(el) {
  const d = el.dataset;
  return d.startLab ? { kind: "lab", ref: d.startLab, url: `/api/labs/${d.startLab}/start` }
    : d.startLesson ? { kind: "lesson", ref: d.startLesson, url: `/api/lessons/${d.startLesson}/start` }
    : { kind: "exam", ref: d.startExam, url: `/api/exams/${d.startExam}/start` };
}

function domainTitle(id) { return S.library?.domains.find((d) => d.ID === id)?.Title || id; }
function domainShort(id) {
  return { "cluster-architecture": "Cluster architecture", "workloads-scheduling": "Workloads & scheduling",
    "services-networking": "Services & networking", storage: "Storage", troubleshooting: "Troubleshooting" }[id] || domainTitle(id);
}

async function loadLibrary() { S.library = await api("GET", "/api/library"); }

function statusDot(stat) {
  if (!stat) return `<span class="status" title="not tried yet"></span>`;
  const pct = Math.round(stat.last * 100);
  if (stat.last >= 1) return `<span class="status full" title="solved · ${stat.tries} graded">${I.check}</span>`;
  if (stat.last > 0) return `<span class="status part" style="--p:${pct}%" title="last check ${pct}% · best ${Math.round(stat.best * 100)}%"></span>`;
  return `<span class="status zero" title="last check 0% · best ${Math.round(stat.best * 100)}%"></span>`;
}

function meterClass(p) { return p == null ? "" : p >= 66 ? "ok" : "bad"; }

async function renderLabs(v) {
  if (!S.library) await loadLibrary();
  const L = S.library;
  const h = await api("GET", "/api/history").catch(() => ({}));
  const stats = h.tasks || {};
  const labs = L.tasks.filter((t) => !t.hidden && !t.lesson); // lesson steps live in their lesson, on the path
  const solved = labs.filter((t) => stats[t.id]?.last >= 1).length;
  let html = "";
  if (L.lint?.length) html += `<div class="lint">content problems:\n${L.lint.map(esc).join("\n")}</div>`;
  html += `<div class="page-head"><div class="grow"><h1>Labs</h1>
      <p>${labs.length} hands-on tasks across the five CKA domains · <b style="color:var(--text)">${solved}</b> solved</p></div>
    <label class="search">${I.search}<input id="lab-filter" placeholder="Filter by name or tag" value="${esc(S.filter || "")}" autocomplete="off"></label></div>`;
  for (const d of L.domains) {
    const tasks = labs.filter((t) => t.domain === d.ID);
    if (!tasks.length) continue;
    const ds = (h.domains || []).find((x) => x.domain === d.ID);
    const pct = ds ? Math.round(ds.score * 100) : null;
    const done = tasks.filter((t) => stats[t.id]?.last >= 1).length;
    html += `<section class="domain"><div class="domain-head"><h2>${esc(domainShort(d.ID))}</h2>
      <span class="pill">${d.Weight}% of exam</span><span class="count">${done}/${tasks.length} solved</span>
      <span class="meter">${pct == null ? "" : `avg ${pct}% <span class="track"><span class="fill ${meterClass(pct)}" style="width:${pct}%;display:block"></span></span>`}</span></div>
      <div class="list">`;
    for (const t of tasks) {
      const hay = [t.title, t.id, ...(t.tags || [])].join(" ").toLowerCase();
      html += `<div class="item" data-hay="${esc(hay)}">${statusDot(stats[t.id])}
        <div><div class="title">${esc(t.title)}</div>
          <div class="sub"><span class="id">${esc(t.id)}</span>${(t.tags || []).slice(0, 4).map((x) => `<span class="tag">${esc(x)}</span>`).join("")}</div></div>
        <div class="facts">${t.node !== "cka-cp" ? `<span class="pill mono">${esc(t.node)}</span>` : ""}<span class="pill">${t.checks} checks</span></div>
        <button class="btn sm" data-start-lab="${esc(t.id)}">Start</button></div>`;
    }
    html += `</div></section>`;
  }
  html += `<div class="no-match" id="no-match">No labs match.</div>`;
  if (!L.tasks.length) html = `<div class="empty"><div class="icon">${I.list}</div><h1>No tasks yet</h1><p>Add a folder under content/tasks/.</p></div>`;
  v.innerHTML = html;
  applyFilter();
}

// ------------------------------------------------------------------ path

const LEVELS = { 1: "Intro", 2: "Core", 3: "Exam-level" };
function levelBadge(n) {
  return `<span class="level l${n}" title="${LEVELS[n]}"><i></i><i></i><i></i>${LEVELS[n]}</span>`;
}

// pathProgress works out which path steps are done from the history.
function pathProgress(L, P, h) {
  const stats = h.tasks || {};
  const examBest = {};
  for (const a of h.attempts || []) {
    if (a.kind === "exam" && a.summary?.graded && (examBest[a.ref] == null || a.summary.score > examBest[a.ref])) examBest[a.ref] = a.summary.score;
  }
  const task = (id) => L.tasks.find((t) => t.id === id);
  const lesson = (id) => (L.lessons || []).find((l) => l.id === id);
  const exam = (id) => L.exams.find((e) => e.id === id);
  // a step is done once a lab was fully solved, or an exam passed
  const info = (st) => {
    if (st.exam) {
      const e = exam(st.exam), best = examBest[st.exam];
      return { key: "e:" + st.exam, title: e?.title || st.exam, done: best != null && best >= (e?.pass ?? 66),
        tried: best != null, note: best != null ? `best ${best.toFixed(0)}%` : `${e?.questions ?? "?"} questions · ${(e?.duration ?? "").replace(/(\d+[hm])0s$/, "$1").replace(/h0m$/, "h")}`,
        btn: `<button class="btn sm" data-start-exam="${esc(st.exam)}">${I.clock}Start exam</button>` };
    }
    if (st.lesson) {
      const l = lesson(st.lesson), steps = l?.steps || [];
      const solved = steps.filter((id) => stats[id]?.best >= 1).length;
      return { key: "l:" + st.lesson, title: l?.title || st.lesson, done: steps.length > 0 && solved === steps.length,
        tried: steps.some((id) => stats[id]), lesson: l,
        note: `${solved ? `${solved}/` : ""}${steps.length} steps${l?.sections?.length ? ` · ${l.sections.length} sections` : ""}`,
        btn: `<button class="btn sm" data-start-lesson="${esc(st.lesson)}">Start</button>` };
    }
    const t = task(st.task), s = stats[st.task];
    return { key: "t:" + st.task, title: t?.title || st.task, done: s?.best >= 1, tried: !!s,
      note: s ? (s.best >= 1 ? "solved" : `best ${Math.round(s.best * 100)}%`) : `${t?.checks ?? "?"} checks`,
      btn: `<button class="btn sm" data-start-lab="${esc(st.task)}">Start</button>` };
  };
  const all = P.chapters.flatMap((c) => c.steps.map((st) => ({ c, st, i: info(st) })));
  // optional steps (rarely tested) show on the path but don't count
  const counted = all.filter((x) => !x.st.optional);
  const done = counted.filter((x) => x.i.done).length;
  // "next" carries on from where you last worked, not from the first gap:
  // steps you skipped on purpose stay where they are instead of jumping back
  // to the front. Past the end of the path it wraps to the first gap.
  const keyOf = { lab: "t:", lesson: "l:", exam: "e:" };
  let at = -1;
  for (const a of h.attempts || []) { // newest first
    at = all.findIndex((x) => x.i.key === (keyOf[a.kind] || "") + a.ref);
    if (at >= 0) break;
  }
  const open = (x) => !x.i.done && !x.st.optional;
  const next = (at >= 0 && open(all[at]) ? all[at] : null)
    || all.slice(at + 1).find(open) || all.find(open);
  const pct = counted.length ? Math.round((done / counted.length) * 100) : 0;
  return { stats, all, counted, done, next, pct };
}

// setPathMeter keeps the path progress ring in the top bar current.
function setPathMeter(done, total) {
  const pct = total ? Math.round((done / total) * 100) : 0, m = $("#path-meter");
  m.hidden = !total;
  m.title = `path: ${done} of ${total} steps done`;
  m.querySelector(".mini-ring").style.setProperty("--p", pct + "%");
  m.querySelector(".pm-pct").textContent = pct + "%";
}
async function updatePathMeter() {
  if (!S.library) await loadLibrary().catch(() => {});
  const P = S.library?.path;
  if (!P) return;
  const h = await api("GET", "/api/history").catch(() => null);
  if (!h) return;
  const { counted, done } = pathProgress(S.library, P, h);
  setPathMeter(done, counted.length);
}
$("#path-meter").addEventListener("click", () => { location.hash = "path"; });

async function renderPath(v) {
  if (!S.library) await loadLibrary();
  const L = S.library, P = L.path;
  if (!P) { location.hash = "labs"; return; }
  const h = await api("GET", "/api/history").catch(() => ({}));
  const { stats, all, counted, done, next, pct } = pathProgress(L, P, h);
  setPathMeter(done, counted.length);
  const live = liveAttempt();
  let html = "";
  if (L.lint?.length) html += `<div class="lint">content problems:\n${L.lint.map(esc).join("\n")}</div>`;
  html += `<div class="page-head"><div class="grow"><h1>${esc(P.title || "Path")}</h1>
      <p>Chapters in learning order. Lessons build up a topic in small steps, then a final lab puts it together from memory.</p></div></div>
    <div class="path-hero"><div class="ring" style="--p:${pct}%"><span>${pct}%</span></div>
      <div class="grow"><div class="hero-k">${done} of ${counted.length} steps done${all.length > counted.length ? ` <span class="hero-opt">+ ${all.length - counted.length} optional</span>` : ""}</div>
      ${live ? `<div class="hero-next"><span class="lbl">In progress</span> ${esc(live.title)}</div>`
        : next ? `<div class="hero-next"><span class="lbl">Next up</span> ${esc(next.i.title)} <span class="in">in ${esc(next.c.title)}</span></div>` : `<div class="hero-next">Path complete. Keep sitting the mocks.</div>`}</div>
      ${live ? `<button class="btn primary" data-start-${live.kind}="${esc(live.ref)}">Resume</button>`
        : next ? next.i.btn.replace('class="btn sm"', 'class="btn primary"').replace(">Start<", ">Continue<") : ""}</div>
    <div class="chapters">`;
  P.chapters.forEach((c, ci) => {
    const items = all.filter((x) => x.c === c), req = items.filter((x) => !x.st.optional);
    const cd = req.filter((x) => x.i.done).length;
    const complete = cd === req.length;
    // only the chapter you're working in starts open; the rest stay folded
    // until you open them yourself
    const open = S.pathOpen?.[c.id] ?? items.some((x) => x === next);
    html += `<details class="chapter${complete ? " complete" : ""}${items.some((x) => x === next) ? " current" : ""}" data-chapter="${esc(c.id)}" ${open ? "open" : ""}>
      <summary><span class="ch-num">${complete ? I.check : ci + 1}</span>
        <span class="ch-text"><span class="ch-title">${esc(c.title)}</span><span class="ch-blurb">${esc(c.blurb || "")}</span></span>
        <span class="ch-prog"><span class="track"><span class="fill ok" style="width:${(cd / req.length) * 100}%"></span></span>${cd}/${req.length}</span>
        <span class="ch-chev">${I.chev}</span></summary>
      <ol class="steps">`;
    for (const x of items) {
      const skipped = !x.i.done && !x.st.optional && all.indexOf(x) < all.indexOf(next);
      const cls = x.i.done ? "done" : x === next ? "next" : x.i.tried ? "tried" : skipped ? "skipped" : "";
      html += `<li class="step ${cls}${x.st.lesson ? " lesson-step" : ""}${x.st.optional ? " optional" : ""}"><span class="node">${x.i.done ? I.check : ""}</span>
        <div class="step-main"><div class="title">${esc(x.i.title)}${x === next ? `<span class="pill accent">next</span>` : ""}</div>
          <div class="sub">${levelBadge(x.st.level)}${x.st.lesson ? `<span class="pill lesson">Lesson</span>` : ""}${x.st.final ? `<span class="pill final" title="Pulls the lessons above together. No tips: do it from memory.">Put it together</span>` : ""}${x.st.optional ? `<span class="pill optional" title="Rarely tested. Doesn't count towards your progress.">Optional</span>` : ""}${skipped && !x.i.tried ? `<span class="pill optional" title="You moved past this one. It still counts; come back when you're ready.">Skipped</span>` : ""}<span class="note">${esc(x.i.note)}</span></div>
          ${x.i.lesson ? lessonOutline(x.i.lesson, stats) : ""}</div>
        ${x.i.btn}</li>`;
    }
    html += `</ol></details>`;
  });
  html += `</div>`;
  v.innerHTML = html;
  v.querySelectorAll("details.chapter").forEach((d) => d.addEventListener("toggle", () => {
    S.pathOpen = { ...(S.pathOpen || {}), [d.dataset.chapter]: d.open };
  }));
}

// lessonOutline draws a lesson on the path as one segmented progress track:
// a segment per section (as wide as its steps), a tick per step that fills in
// once solved, and the section names underneath. Step names are in tooltips.
function lessonOutline(l, stats) {
  const title = (id) => l.step_titles[l.steps.indexOf(id)] || id;
  return `<div class="ltrack">${lessonSections(l).map((sec) => {
    const n = sec.steps.filter((id) => stats[id]?.best >= 1).length;
    return `<div class="seg${n === sec.steps.length ? " done" : ""}" style="flex:${sec.steps.length}">
      <div class="ticks">${sec.steps.map((id) => `<i class="${stats[id]?.best >= 1 ? "on" : ""}" title="${l.steps.indexOf(id) + 1}. ${esc(title(id))}"></i>`).join("")}</div>
      ${sec.title ? `<div class="lbl" title="${esc(sec.steps.map(title).join(" → "))}">${esc(sec.title)}</div>` : ""}</div>`;
  }).join("")}</div>`;
}

function applyFilter() {
  const q = (S.filter || "").trim().toLowerCase();
  let any = false;
  document.querySelectorAll("#view .domain").forEach((sec) => {
    let n = 0;
    sec.querySelectorAll(".item").forEach((it) => {
      const show = !q || q.split(/\s+/).every((w) => it.dataset.hay.includes(w));
      it.hidden = !show; if (show) n++;
    });
    sec.hidden = n === 0; if (n) any = true;
  });
  const nm = $("#no-match"); if (nm) nm.style.display = any ? "none" : "block";
}

async function renderExams(v) {
  if (!S.library) await loadLibrary();
  const h = await api("GET", "/api/history").catch(() => ({}));
  const best = {};
  for (const a of h.attempts || []) {
    if (a.kind !== "exam" || !a.summary?.graded) continue;
    if (!best[a.ref] || a.summary.score > best[a.ref]) best[a.ref] = a.summary.score;
  }
  let html = `<div class="page-head"><div class="grow"><h1>Mock exams</h1>
    <p>Timed, graded with partial credit, and the questions aren't in Labs. The clock starts once every question is set up.</p></div></div>
    <div class="exam-grid">`;
  for (const e of S.library.exams) {
    const b = best[e.id];
    html += `<div class="exam"><h3>${esc(e.title)}</h3>
      ${e.description ? `<p class="desc">${esc(e.description)}</p>` : `<p class="desc"></p>`}
      <div class="stats"><div class="stat"><b>${e.questions}</b><span>questions</span></div>
        <div class="stat"><b>${esc(e.duration.replace(/0s$/, "").replace(/h0m$/, "h"))}</b><span>duration</span></div>
        <div class="stat"><b>${e.pass}%</b><span>to pass</span></div></div>
      <div class="foot"><span>${b == null ? "not taken yet" : `best <span class="pill ${b >= e.pass ? "ok" : "bad"}">${b.toFixed(1)}%</span>`}</span>
        <button class="btn primary" data-start-exam="${esc(e.id)}">${I.play}Start exam</button></div></div>`;
  }
  html += `</div>`;
  if (!S.library.exams.length) html = `<div class="empty"><div class="icon">${I.list}</div><h1>No exams yet</h1><p>Add a YAML file under content/exams/.</p></div>`;
  v.innerHTML = html;
}

async function renderHistory(v) {
  const h = await api("GET", "/api/history");
  if (!S.library) await loadLibrary();
  let html = `<div class="page-head"><div class="grow"><h1>History</h1><p>Your last grade on every question, by CKA domain. 66% passes.</p></div></div><div class="kpis">`;
  for (const d of S.library.domains) {
    const st = (h.domains || []).find((x) => x.domain === d.ID);
    const pct = st ? Math.round(st.score * 100) : null;
    html += `<div class="kpi"><div class="label">${esc(domainShort(d.ID))} · ${d.Weight}%</div>
      <div class="value ${meterClass(pct)}">${pct == null ? "–" : pct + "%"}${st ? `<small>${st.questions} graded</small>` : ""}</div>
      <div class="track"><div class="fill ${meterClass(pct)}" style="width:${pct ?? 0}%"></div></div></div>`;
  }
  html += `</div><div class="section-title">Attempts <span>most recent first</span></div>
    <table class="hist"><tr><th>When</th><th>Kind</th><th>Title</th><th>Status</th><th class="num">Score</th></tr>`;
  for (const a of h.attempts || []) {
    const graded = a.kind === "exam" && a.summary?.graded;
    const sc = graded ? `<span class="pill ${a.summary.passed ? "ok" : "bad"}">${a.summary.score.toFixed(1)}%</span>` : `<span style="color:var(--faint)">–</span>`;
    html += `<tr><td class="when">${new Date(a.created_at).toLocaleString([], { dateStyle: "medium", timeStyle: "short" })}</td>
      <td><span class="pill ${a.kind === "exam" ? "accent" : ""}">${esc(a.kind)}</span></td><td>${esc(a.title)}</td>
      <td style="color:var(--muted)">${esc(a.status)}</td><td class="num">${sc}</td></tr>`;
  }
  if (!(h.attempts || []).length) html += `<tr><td colspan="5" style="color:var(--muted);text-align:center;padding:24px">Nothing yet. Start a lab or an exam.</td></tr>`;
  html += `</table>`;
  v.innerHTML = html;
}

async function renderTips(v) {
  const t = await api("GET", "/api/tips");
  v.innerHTML = t.html
    ? `<div class="page-head"><div class="grow"><h1>Exam tips</h1><p>Click any command to copy it.</p></div></div>
       <div class="prose tips-page">${t.html}</div>`
    : `<div class="empty"><div class="icon">${I.bulb}</div><h1>No tips yet</h1><p>Add content/tips.md.</p></div>`;
}

// lessonSections returns a lesson's sections as [{title, steps: [task ids]}];
// a lesson without sections is one untitled section.
function lessonSections(l) {
  return l?.sections?.length ? l.sections : [{ title: "", steps: l?.steps || [] }];
}

// a lesson step is done once its last check passed, or it was done for you
function stepDone(q) { return q.assisted || (q.grade && q.grade.total > 0 && q.grade.passed === q.grade.total); }

function gradeClass(g) {
  if (!g || !g.total) return "";
  return g.passed === g.total ? "full" : g.passed === 0 ? "zero" : "part";
}

function renderAttempt() {
  const v = $("#view");
  const st = S.state;
  if (!st?.attempt) {
    v.innerHTML = `<div class="empty"><div class="icon">${I.term}</div><h1>Nothing running</h1>
      <p>Drill one topic with a lab, or sit a timed mock exam.</p>
      <div class="row"><a class="btn primary" href="#labs">Browse labs</a><a class="btn" href="#exams">Mock exams</a></div></div>`;
    return;
  }
  const a = st.attempt;
  if (a.status === "preparing" || a.status === "failed") {
    const lines = st.progress?.lines || [];
    const failed = a.status === "failed";
    v.innerHTML = `<div class="crumbs">${esc(a.kind)}</div>
      <div class="qhead"><h1>${esc(a.title)}</h1></div>
      <div class="qmeta">${failed ? `<span class="pill bad">setup failed</span>` : `<span class="pill warn"><span class="spinner"></span>preparing</span>`}
        <span class="pill">${a.kind === "exam" ? "the clock starts once every question is set up" : `setting up the ${a.kind}`}</span></div>
      <div class="prep"><div class="panel-head">${I.term} setup log</div>
      <div class="progress">${lines.map((l) => `<div>${esc(l)}</div>`).join("")}${st.progress?.error ? `<div class="err">${esc(st.progress.error)}</div>` : ""}</div></div>
      <div class="prep-actions"><button class="btn ghost danger" data-end>${I.stop}${failed ? "Discard" : "Cancel setup"}</button></div>`;
    const p = $(".progress", v); if (p) p.scrollTop = p.scrollHeight;
    return;
  }
  const qs = st.questions;
  if (S.q > qs.length) S.q = 1;
  const q = qs[S.q - 1];
  const exam = a.kind === "exam", lesson = a.kind === "lesson";
  const g = S.results[q.idx] || q.grade;
  let html = "";
  const secs = lesson ? lessonSections((S.library?.lessons || []).find((l) => l.id === a.ref)) : [];
  const secOf = (taskId) => secs.find((sec) => sec.steps.includes(taskId));
  if (lesson) {
    const doneCount = qs.filter(stepDone).length;
    const prev = qs.find((x) => x.idx === q.idx - 1), next = qs.find((x) => x.idx === q.idx + 1);
    html += `<div class="stepper"><div class="groups">${secs.map((sec) => {
      const steps = qs.filter((x) => sec.steps.includes(x.task_id));
      const secDone = steps.filter(stepDone).length, here = steps.includes(q);
      return `<div class="group${secDone === steps.length ? " done" : ""}${here ? " here" : ""}" style="flex:${steps.length}">
        <div class="glabel"><span class="gt">${esc(sec.title || "Steps")}</span><span class="c">${secDone === steps.length ? I.check : `${secDone}/${steps.length}`}</span></div>
        <div class="dots">${steps.map((x) => `<button class="dot${x === q ? " active" : ""}${stepDone(x) ? (x.assisted ? " assisted" : " full") : ""}" data-goto="${x.idx}" ${x.locked ? "disabled" : ""}
          title="Step ${x.idx}: ${esc(x.title)}${x.locked ? " (finish the steps before it first)" : ""}">${stepDone(x) ? I.check : x.idx}</button>`).join("")}</div></div>`;
    }).join("")}</div>
      <div class="arrows"><button class="btn ghost icon" data-goto="${prev?.idx ?? ""}" ${prev ? "" : "disabled"} title="Previous step">${I.chevL}</button>
        <button class="btn ghost icon" data-goto="${next?.idx ?? ""}" ${next && !next.locked ? "" : "disabled"} title="Next step">${I.chev}</button></div></div>`;
    if (doneCount === qs.length) {
      html += `<div class="summary"><span class="big ok">${I.check}</span><span class="txt"><b>Lesson complete.</b> ${qs.filter((x) => x.assisted).length
        ? `${qs.filter((x) => x.assisted).length} step(s) were done for you: try the lesson again when you're ready.` : "Every step solved by you."}<br>Next: the final lab on the path, from memory.</span></div>`;
    }
  }
  if (exam) {
    if (st.summary && qs.some((x) => x.grade)) {
      html += `<div class="summary"><span class="big ${st.summary.passed ? "ok" : "bad"}">${st.summary.score.toFixed(1)}%</span>
        <span class="txt"><b>${st.summary.passed ? "Passing" : "Below the pass mark"}</b> · pass mark ${st.summary.pass_mark}%<br>based on your last check of each question</span></div>`;
    }
    html += `<div class="qnav">${qs.map((x) => `<button class="${x.idx === S.q ? "active " : ""}${gradeClass(S.results[x.idx] || x.grade)}${x.flagged ? " flag" : ""}" data-goto="${x.idx}" title="${esc(x.title)} (${x.weight}%)">${x.idx}</button>`).join("")}</div>`;
  }
  html += `<div class="crumbs">${exam ? `${esc(a.title)}<span class="sep">/</span>Question ${q.idx} of ${qs.length}`
      : lesson ? `Lesson<span class="sep">/</span>${esc(a.title)}${secOf(q.task_id)?.title ? `<span class="sep">/</span>${esc(secOf(q.task_id).title)}` : ""}<span class="sep">/</span>Step ${q.idx} of ${qs.length}`
      : `Lab<span class="sep">/</span>${esc(domainShort(q.domain))}`}</div>
    <div class="qhead"><h1>${exam ? `Question ${q.idx}<span class="alt">${esc(q.title)}</span>` : lesson ? `Step ${q.idx}<span class="alt">${esc(q.title)}</span>` : esc(q.title)}</h1>
      ${q.flagged ? `<span class="pill warn">${I.flag}flagged</span>` : ""}${q.assisted ? `<span class="pill warn" title="The solution was run for you, so it doesn't count as solved">done for you</span>` : ""}</div>`;
  if (q.locked) {
    v.innerHTML = html + `<div class="empty"><div class="icon">${I.list}</div><h1>Not yet</h1><p>This step builds on the ones before it. Finish those first.</p></div>`;
    return;
  }
  if (q.warn) html += `<div class="qwarn">${I.warn.replace("<svg", '<svg style="width:15px;height:15px;flex:none;margin-top:2px"')}<span>${esc(q.warn)}</span></div>`;
  // like the real exam, exam questions start by setting the context (labs leave kubectl on cka)
  const solved = !exam && g && g.total > 0 && g.passed === g.total;
  const helpBtn = (kind, icon, label, on, tip) => `<button class="hbtn${on ? " on" : ""}" data-${kind}="${q.idx}" title="${tip}">${icon}${on ? "Hide" : "Show"} ${label.toLowerCase()}${I.chev}</button>`;
  html += `<div class="question"><div class="ctx-line">${exam ? `<span>Set the context</span><code class="click" data-copy="kubectl config use-context cka" title="click to copy">kubectl config use-context cka</code>` : ""}<span class="ctx-meta">${exam ? `<span>${esc(domainShort(q.domain))}</span><span>${q.weight}% weight</span>` : ""}
        <span class="mono click" data-copy="ssh ${esc(q.node)}" title="runs on ${esc(q.node)}: click to copy the ssh command">${I.term}${esc(q.node)}</span></span></div>
    <div class="qbody prose">${q.html}</div>
    <div class="help">
      ${q.tips_html ? helpBtn("tips", I.bulb, "Tips", S.tips[q.idx], "where to look") : ""}
      ${solved && q.fast_html ? helpBtn("fast", I.bolt, "Fast route", S.fast[q.idx], "the quick way") : ""}
      ${helpBtn("solution", I.code, "Solution", S.solutions[q.idx], exam ? "counts as peeking" : "the full answer")}</div></div>`;
  if (S.tips[q.idx] && q.tips_html) html += `<div class="panel tips"><div class="panel-head">${I.bulb} Where to look</div><div class="panel-body prose">${q.tips_html}</div></div>`;
  if (S.fast[q.idx] && q.fast_html) html += `<div class="panel fast"><div class="panel-head">${I.bolt} Fast route<span class="hint">click a command to copy it</span></div><div class="panel-body prose">${q.fast_html}</div></div>`;
  if (S.solutions[q.idx]) html += `<div class="panel solution"><div class="panel-head">${I.code} Reference solution</div><div class="panel-body">${esc(S.solutions[q.idx])}</div></div>`;
  const nextStep = lesson && (solved || q.assisted) ? qs.find((x) => x.idx === q.idx + 1) : null;
  if (g) {
    const pct = g.total ? (g.passed / g.total) * 100 : 0;
    html += `<div class="panel results-panel"><div class="panel-head results-head">
        <span class="score ${g.passed === g.total ? "ok" : "bad"}">${g.passed}/${g.total} checks passed</span>
        <span class="bar"><i style="width:${pct}%"></i></span><span class="when">${new Date(g.at).toLocaleTimeString()}</span></div>
      ${(() => {
        const fastBtn = solved && !q.assisted && q.fast_html && !S.fast[q.idx] ? `<button class="btn" data-fast="${q.idx}">${I.bolt}Fast route</button>` : "";
        const newSec = nextStep && secOf(nextStep.task_id) !== secOf(q.task_id) && secOf(nextStep.task_id)?.title;
        const msg = newSec ? `<b>Checkpoint: ${esc(secOf(q.task_id).title)} done.</b> Next up: ${esc(secOf(nextStep.task_id).title)}.`
          : nextStep ? `<b>${q.assisted ? "Done for you." : "Step solved."}</b> The next step builds on it.`
          : fastBtn ? `<b>Solved.</b> Now see how to do it in half the time.` : "";
        const nextBtn = nextStep ? `<button class="btn primary" data-goto="${nextStep.idx}">${newSec ? "Next section" : "Next step"}${I.chev}</button>` : "";
        return msg ? `<div class="solved-cta${newSec ? " checkpoint" : ""}"><span>${msg}</span>${fastBtn}${nextBtn}</div>` : "";
      })()}
      <ul class="results">${g.results.map((r) => `<li class="${r.pass ? "pass" : "fail"}"><span class="mark">${r.pass ? I.check : I.x}</span>
        <span><span class="name">${esc(r.name)}</span>${!r.pass && r.detail && !exam ? `<span class="detail">${esc(r.detail)}</span>` : ""}</span></li>`).join("")}</ul></div>`;
  }
  html += `<div class="notepad"><div class="notepad-head">${I.note}Notepad<span>${exam ? "for this question" : "saved with this lab, there next time you open it"}</span></div>
    <textarea class="notes" data-notes="${q.idx}" spellcheck="false" placeholder="${exam ? "Notes for this question…" : "Commands that worked, things to remember, docs pages worth bookmarking…"}">${esc(q.notes)}</textarea></div>`;
  const busy = S.busy[q.idx];
  html += `<div class="actionbar">
    ${nextStep ? `<button class="btn primary" data-goto="${nextStep.idx}">Next step${I.chev}</button>` : ""}
    <button class="btn${nextStep ? "" : " primary"}" data-check="${q.idx}" ${busy ? "disabled" : ""}>${busy ? `<span class="spinner"></span>${busy}` : `${I.check}${nextStep ? "Check again" : "Check"}`}</button>
    ${exam ? `<button class="btn ghost ${q.flagged ? "on" : ""}" data-flag="${q.idx}">${I.flag}${q.flagged ? "Flagged" : "Flag"}</button>
              <button class="btn ghost" data-grade>${I.grade}Grade exam</button>`
      : lesson ? (solved || q.assisted ? "" : `<button class="btn ghost" data-do="${q.idx}" title="Runs the solution so you can carry on. Doesn't count as solved.">${I.play}Do this step for me</button>`)
      : `<button class="btn ghost" data-reset="${q.idx}">${I.reset}Reset</button>`}
    <span class="spacer"></span>
    <button class="btn ghost danger" data-end>${I.stop}${exam ? "End exam" : lesson ? "End lesson" : "End lab"}</button></div>`;
  // keep notes focus while polling
  const focused = document.activeElement?.dataset?.notes;
  if (focused) return;
  v.innerHTML = html;
}

// ------------------------------------------------------------------ dialog

// ask() replaces window.confirm, which browsers can silently suppress.
function ask(message, { ok = "OK", danger = false, detail = "" } = {}) {
  return new Promise((resolve) => {
    const d = document.createElement("div");
    d.className = "modal-back";
    d.innerHTML = `<div class="modal" role="dialog" aria-modal="true"><h2>${esc(message)}</h2>${detail ? `<p>${esc(detail)}</p>` : ""}
      <div class="row"><button class="btn ghost" data-no>Cancel</button><button class="btn ${danger ? "danger-solid" : "primary"}" data-yes>${esc(ok)}</button></div></div>`;
    const done = (v) => { d.remove(); document.removeEventListener("keydown", key, true); resolve(v); };
    const key = (e) => { if (e.key === "Escape") { e.stopPropagation(); done(false); } if (e.key === "Enter") { e.stopPropagation(); e.preventDefault(); done(true); } };
    d.addEventListener("click", (e) => { if (e.target === d || e.target.closest("[data-no]")) done(false); else if (e.target.closest("[data-yes]")) done(true); });
    document.addEventListener("keydown", key, true);
    document.body.append(d);
    d.querySelector("[data-yes]").focus();
  });
}

// ------------------------------------------------------------------ power

$("#power").addEventListener("click", async () => {
  const a = S.state?.attempt;
  const ok = await ask("Shut down the cluster?", {
    ok: "Shut down", danger: true,
    detail: "Powers off cka-w1, cka-w2 and cka-cp. Nothing is lost. Start it again on your Mac with ./cka env start."
      + (a ? ` "${a.title}" stays open to resume${a.kind === "exam" ? ", but the exam clock keeps running" : ""}.` : ""),
  });
  if (!ok) return;
  try { await api("POST", "/api/cluster/shutdown"); } catch (e) { toast(e.message, true); return; }
  showOff();
});

function showOff() {
  const d = document.createElement("div");
  d.className = "off-screen";
  d.innerHTML = `<div class="card"><h2>The cluster is shutting down</h2>
    <p>All three VMs power off in a few seconds. To start it again, run this on your Mac:</p>
    <code class="click" data-copy="./cka env start" title="click to copy">./cka env start</code>
    <div class="wait"><span class="spinner"></span> This page reloads when the cluster is back.</div></div>`;
  d.addEventListener("click", (e) => { const c = e.target.closest("[data-copy]"); if (c) { navigator.clipboard.writeText(c.dataset.copy); toast("copied"); } });
  document.body.append(d);
  // wait until the engine has gone, then until it's back
  let down = false;
  const poll = async () => {
    const up = await fetch("/api/state", { cache: "no-store" }).then((r) => r.ok, () => false);
    if (!up) down = true;
    else if (down) return location.reload();
    setTimeout(poll, 3000);
  };
  setTimeout(poll, 3000);
}

async function endAttempt(el) {
  const a = S.state?.attempt;
  if (!a) return;
  const exam = a.kind === "exam", prep = a.status === "preparing";
  const what = exam ? "the exam" : `this ${a.kind}`;
  const ok = await ask(prep ? `Cancel ${what} setup?` : `End ${what}?`, {
    ok: prep ? "Cancel setup" : exam ? "End exam" : a.kind === "lesson" ? "End lesson" : "End lab", danger: true,
    detail: prep ? "Anything already set up is cleaned up in the background."
      : exam ? "Grade it first if you want a score; ending doesn't grade. Its Namespaces are cleaned up in the background."
      : "Its Namespaces are cleaned up in the background.",
  });
  if (!ok) return;
  if (el) { el.disabled = true; el.innerHTML = '<span class="spinner"></span>ending…'; }
  await api("POST", `/api/attempts/${a.id}/end`);
  S.results = {}; S.solutions = {};
  toast(`${exam ? "Exam" : a.kind === "lesson" ? "Lesson" : "Lab"} ended. Cleaning up in the background.`);
  // back to the page it was started from (Path, Labs or Exams)
  const from = localStorage.getItem("cka-from");
  location.hash = ["path", "labs", "exams"].includes(from) ? from : exam ? "exams" : "labs";
  await refresh();
}

// ------------------------------------------------------------------ actions

document.addEventListener("click", async (e) => {
  const el = e.target.closest("[data-start-lab],[data-start-lesson],[data-start-exam],[data-do],[data-goto],[data-check],[data-solution],[data-reset],[data-flag],[data-grade],[data-end],[data-copy],[data-tips],[data-fast],.prose code");
  if (!el) return;
  const st = S.state;
  try {
    if (el.matches(".prose code")) {
      await navigator.clipboard.writeText(el.textContent);
      el.classList.add("copied"); setTimeout(() => el.classList.remove("copied"), 700);
      return;
    }
    if (el.dataset.copy) { await navigator.clipboard.writeText(el.dataset.copy); toast("copied"); return; }
    if (el.dataset.startLab || el.dataset.startLesson || el.dataset.startExam) {
      const live = liveAttempt();
      const { kind, ref, url } = startTarget(el);
      if (live && live.kind === kind && live.ref === ref) { location.hash = `attempt/${S.q || 1}`; return; } // resume
      if (live && !(await ask(`Leave "${live.title}"?`, { ok: live.kind === "exam" ? "End exam and start" : "Leave and start", danger: true,
        detail: "Only one thing runs at a time. Its setup is cleaned up and your workspace files are cleared, so you can't come back to it." }))) return;
      if (el.dataset.startExam && !(await ask("Start the exam?", { ok: "Start exam", detail: "Setup takes a few minutes, then the clock starts. You can cancel during setup." }))) return;
      S.results = {}; S.solutions = {}; S.tips = {}; S.fast = {}; S.q = 1;
      if (S.view !== "attempt") localStorage.setItem("cka-from", S.view);
      // the last attempt may still be cleaning up: wait for it rather than fail
      for (let i = 0; ; i++) {
        try { await api("POST", url); break; }
        catch (err) {
          if (!/busy/.test(err.message) || i >= 90) throw err;
          if (i === 0) { toast("Waiting for the last attempt to finish cleaning up…"); el.disabled = true; }
          await new Promise((r) => setTimeout(r, 2000));
        }
      }
      await refresh();
      location.hash = "attempt/1";
      return;
    }
    if (el.dataset.goto !== undefined && !el.dataset.goto) return;
    if (el.dataset.goto) { location.hash = `attempt/${el.dataset.goto}`; return; }
    if (el.dataset.tips) { const i = +el.dataset.tips; S.tips[i] = !S.tips[i]; renderAttempt(); if (S.tips[i]) $(".panel.tips")?.scrollIntoView({ behavior: "smooth", block: "nearest" }); return; }
    if (el.dataset.fast) { const i = +el.dataset.fast; S.fast[i] = !S.fast[i]; renderAttempt(); if (S.fast[i]) $(".panel.fast")?.scrollIntoView({ behavior: "smooth", block: "nearest" }); return; }
    const id = st.attempt.id;
    if (el.dataset.check) {
      const idx = +el.dataset.check;
      S.busy[idx] = "checking…"; renderAttempt();
      try { S.results[idx] = await api("POST", `/api/attempts/${id}/questions/${idx}/check`); updatePathMeter(); }
      finally { delete S.busy[idx]; }
      await refresh();
      $(".results-panel")?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    } else if (el.dataset.do) {
      const idx = +el.dataset.do;
      if (!(await ask("Do this step for you?", { ok: "Do it", detail: "Runs the reference solution so you can go on to the next step. It won't count as solved: read the solution, then try the lesson again later." }))) return;
      S.busy[idx] = "doing it…"; renderAttempt();
      try { S.results[idx] = await api("POST", `/api/attempts/${id}/questions/${idx}/do`); updatePathMeter(); S.solutions[idx] = (await api("GET", `/api/attempts/${id}/questions/${idx}/solution`)).solution; }
      finally { delete S.busy[idx]; }
      await refresh();
    } else if (el.dataset.solution) {
      const idx = +el.dataset.solution;
      if (S.solutions[idx]) { delete S.solutions[idx]; renderAttempt(); return; }
      if (st.attempt.kind === "exam" && !(await ask("Show the solution?", { ok: "Show it", detail: "This counts as peeking." }))) return;
      S.solutions[idx] = (await api("GET", `/api/attempts/${id}/questions/${idx}/solution`)).solution;
      renderAttempt();
      $(".panel.solution")?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    } else if (el.dataset.reset) {
      const idx = +el.dataset.reset;
      if (!(await ask("Re-run this lab's setup?", { ok: "Reset", danger: true, detail: "Your changes for it are discarded." }))) return;
      S.busy[idx] = "resetting…"; renderAttempt();
      try { await api("POST", `/api/attempts/${id}/questions/${idx}/reset`); delete S.results[idx]; toast("lab reset"); }
      finally { delete S.busy[idx]; }
      await refresh();
    } else if (el.dataset.flag) {
      const idx = +el.dataset.flag;
      const q = st.questions.find((x) => x.idx === idx);
      await api("POST", `/api/attempts/${id}/questions/${idx}/flag`, { flagged: !q.flagged });
      await refresh();
    } else if (el.hasAttribute("data-grade")) {
      el.disabled = true; el.innerHTML = '<span class="spinner"></span>grading all…';
      const sum = await api("POST", `/api/attempts/${id}/grade`);
      S.results = {};
      toast(`score ${sum.score.toFixed(1)}% — ${sum.passed ? "pass" : "below pass"}`);
      await refresh();
    } else if (el.hasAttribute("data-end")) {
      await endAttempt(el.closest(".actionbar, .prep-actions") ? el : null);
    }
  } catch (err) { toast(err.message, true); }
});

let notesTimer = null;
document.addEventListener("input", (e) => {
  if (e.target.id === "lab-filter") { S.filter = e.target.value; applyFilter(); return; }
  const idx = e.target.dataset?.notes;
  if (!idx) return;
  // keep the local copy current so a re-render never shows stale text
  const q = S.state?.questions?.find((x) => x.idx === +idx);
  if (q) q.notes = e.target.value;
  clearTimeout(notesTimer);
  notesTimer = setTimeout(() => saveNotes(+idx, e.target.value), 600);
});
function saveNotes(idx, text) {
  clearTimeout(notesTimer); notesTimer = null;
  const id = S.state?.attempt?.id;
  if (id) return api("POST", `/api/attempts/${id}/questions/${idx}/notes`, { notes: text }).catch(() => {});
}
document.addEventListener("focusout", (e) => {
  if (!e.target.dataset?.notes) return;
  if (notesTimer) saveNotes(+e.target.dataset.notes, e.target.value);
  setTimeout(renderAttempt, 50);
});

// ------------------------------------------------------------------ divider

(() => {
  const div = $("#divider"), left = $("#left");
  let drag = false;
  div.addEventListener("mousedown", () => { drag = true; div.classList.add("drag"); document.body.style.userSelect = "none"; });
  window.addEventListener("mouseup", () => { if (!drag) return; drag = false; div.classList.remove("drag"); document.body.style.userSelect = ""; fitTerm(); });
  window.addEventListener("mousemove", (e) => {
    if (!drag) return;
    const pct = Math.min(75, Math.max(20, (e.clientX / window.innerWidth) * 100));
    left.style.width = pct + "%";
    localStorage.setItem("cka.split", pct);
  });
  const saved = localStorage.getItem("cka.split");
  if (saved) left.style.width = saved + "%";
})();

// ------------------------------------------------------------------ terminal

// Each tab is its own login shell on the server (shell 1 always exists), with
// its own xterm and websocket, so background tabs keep their output.
const TERM_OPTS = {
  fontFamily: 'ui-monospace, "SF Mono", "JetBrains Mono", Menlo, monospace',
  fontSize: 13, cursorBlink: true, scrollback: 20000, allowProposedApi: true,
  macOptionClickForcesSelection: true, rightClickSelectsWord: false, smoothScrollDuration: 0,
  lineHeight: 1.15,
  theme: {
    background: "#07080a", foreground: "#d9dde5", cursor: "#7b93ff", cursorAccent: "#07080a", selectionBackground: "#2c3557",
    black: "#1b1e24", red: "#f2716b", green: "#3ecf8e", yellow: "#f5b94a", blue: "#7b93ff", magenta: "#c08bff", cyan: "#5cc8e0", white: "#d9dde5",
    brightBlack: "#5a6170", brightRed: "#ff8c86", brightGreen: "#6ee0ab", brightYellow: "#ffcf73", brightBlue: "#9badff", brightMagenta: "#d3a8ff", brightCyan: "#82d9ec", brightWhite: "#ffffff",
  },
};
const enc = new TextEncoder();
// replies xterm.js sends on its own to terminal queries, not keys the user typed
const isReply = (d) => /^\x1b(\[[>?]?[\d;]*[cnR]|\[\?[\d;]*\$y|\][0-9]+;[^\x07\x1b]*(\x07|\x1b\\))+$/.test(d);
const T = { tabs: [], active: null };
const activeTab = () => T.tabs.find((t) => t.id === T.active);

function openTab(id) {
  const el = document.createElement("div");
  el.className = "tpane";
  el.hidden = true;
  $("#terminal").append(el);
  const t = { id, el, term: new Terminal(TERM_OPTS), fit: new FitAddon.FitAddon(), ws: null, title: "", busy: false, replaying: false, closed: false };
  t.term.loadAddon(t.fit);
  t.term.open(el);
  t.term.onTitleChange((x) => { t.title = x; renderTabs(); });
  t.term.onData((d) => {
    if (isReply(d) && (t.replaying || !document.hasFocus())) return; // another browser tab answers live queries
    if (t.ws?.readyState === 1) t.ws.send(enc.encode(d));
  });
  t.term.attachCustomKeyEventHandler((e) => {
    if (e.type !== "keydown" || !e.ctrlKey || !e.shiftKey) return true;
    if (e.code === "KeyC") { termCopy(); e.preventDefault(); return false; }
    if (e.code === "KeyV") { termPaste(); e.preventDefault(); return false; }
    return true;
  });
  T.tabs.push(t);
  connectTab(t);
  return t;
}

function connectTab(t) {
  if (t.closed) return;
  t.ws = new WebSocket(`${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/api/term?id=${t.id}`);
  t.ws.binaryType = "arraybuffer";
  let first = true;
  // the server replays recent output on connect, so start from a clean screen
  t.ws.onopen = () => { t.term.reset(); setStatus(); if (t.id === T.active) { fitTerm(); t.term.focus(); } };
  t.ws.onmessage = (ev) => {
    const data = typeof ev.data === "string" ? ev.data : new Uint8Array(ev.data);
    if (!first) {
      // a dot on background tabs that print lines (not a prompt redrawn on resize)
      if (t.id !== T.active && !t.busy && (typeof data === "string" ? data.includes("\n") : data.includes(10))) { t.busy = true; renderTabs(); }
      return t.term.write(data);
    }
    // the first message replays old output: any queries in it (colours,
    // cursor position, terminal id) were answered long ago
    first = false; t.replaying = true;
    t.term.write(data, () => { t.replaying = false; });
  };
  t.ws.onclose = (ev) => {
    if (t.closed) return;
    setStatus();
    // the shell exited, or the tab was closed elsewhere: shell 1 restarts, others go
    if (t.id !== "1" && (ev.code === 4404 || ev.reason === "shell exited")) return dropTab(t);
    setTimeout(() => connectTab(t), 2000);
  };
}

function dropTab(t) {
  if (t.closed) return;
  t.closed = true;
  t.ws?.close();
  t.term.dispose();
  t.el.remove();
  const i = T.tabs.indexOf(t);
  T.tabs.splice(i, 1);
  if (T.active === t.id) selectTab((T.tabs[i] || T.tabs[i - 1] || T.tabs[0]).id);
  else renderTabs();
}

function selectTab(id) {
  T.active = id;
  localStorage.setItem("cka.term", id);
  for (const t of T.tabs) t.el.hidden = t.id !== id;
  const t = activeTab();
  if (t) { t.busy = false; fitTerm(); t.term.focus(); }
  renderTabs(); setStatus();
}

function renderTabs() {
  $("#term-tabs").innerHTML = T.tabs.map((t, i) => `<button class="ttab${t.id === T.active ? " active" : ""}${t.busy ? " busy" : ""}" data-term="${t.id}" title="${esc(t.title || `Terminal ${i + 1}`)}">
      ${I.term}<span class="tl">${esc(tabLabel(t, i))}</span>${t.id === "1" ? "" : `<span class="tx" data-term-close="${t.id}" title="Close (ends its shell)">${I.x}</span>`}</button>`).join("")
    + (T.tabs.length < 8 ? `<button class="ttab-add" id="term-add" title="New terminal">${I.plus}</button>` : "");
}
// the shell sets its title to user@host: dir; the host is what matters here
function tabLabel(t, i) {
  const m = /@([\w.-]+)/.exec(t.title);
  const n = T.tabs.length > 1 ? ` · ${i + 1}` : "";
  return (m ? m[1] : "cka-cp") + n;
}

function setStatus() {
  const t = activeTab(), status = $("#term-status"), ok = t?.ws?.readyState === 1;
  status.textContent = ok ? "connected" : "reconnecting";
  status.className = "term-status " + (ok ? "ok" : "bad");
}

$("#term-tabs").addEventListener("click", async (e) => {
  const close = e.target.closest("[data-term-close]");
  if (close) {
    const t = T.tabs.find((x) => x.id === close.dataset.termClose);
    if (t) { dropTab(t); api("DELETE", `/api/terms/${t.id}`).catch(() => {}); }
    return;
  }
  if (e.target.closest("#term-add")) {
    try { const { id } = await api("POST", "/api/terms"); openTab(id); selectTab(id); }
    catch (err) { toast(err.message, true); }
    return;
  }
  const b = e.target.closest("[data-term]");
  if (b) selectTab(b.dataset.term);
});
// middle-click closes a tab, like a browser
$("#term-tabs").addEventListener("auxclick", (e) => { if (e.button === 1) e.target.closest(".ttab")?.querySelector("[data-term-close]")?.click(); });

// tabs opened or closed in another browser tab
async function syncTabs() {
  const { terms } = await api("GET", "/api/terms").catch(() => ({ terms: null }));
  if (!terms) return;
  for (const id of terms) if (!T.tabs.some((t) => t.id === id)) openTab(id);
  for (const t of [...T.tabs]) if (!terms.includes(t.id)) dropTab(t);
  if (!activeTab()) {
    const saved = localStorage.getItem("cka.term");
    selectTab(terms.includes(saved) ? saved : "1");
  } else renderTabs();
}

function fitTerm() {
  const t = activeTab();
  if (!t) return;
  try { t.fit.fit(); } catch { return; }
  if (t.ws?.readyState === 1) t.ws.send(JSON.stringify({ cols: t.term.cols, rows: t.term.rows }));
}

// copy/paste: Cmd+C / Cmd+V work natively on macOS. Ctrl+Shift+C / Ctrl+Shift+V
// match the exam's Linux terminal, and right-click pastes (or copies a selection).
async function termCopy() {
  const sel = activeTab()?.term.getSelection();
  if (!sel) return false;
  await navigator.clipboard.writeText(sel.replace(/[ \t]+$/gm, ""));
  toast("copied");
  return true;
}
async function termPaste() {
  try { const t = await navigator.clipboard.readText(); if (t) activeTab()?.term.paste(t); }
  catch { toast("clipboard blocked: use Cmd+V"); }
}
$("#terminal").addEventListener("contextmenu", async (e) => {
  e.preventDefault();
  if (!(await termCopy())) termPaste();
  activeTab()?.term.focus();
});
window.addEventListener("resize", fitTerm);
// cell size is measured at open; refit once web fonts are in, and when the tab
// regains focus (another tab may have resized the shared shell meanwhile)
document.fonts?.ready.then(fitTerm);
window.addEventListener("focus", () => { fitTerm(); syncTabs(); });
document.addEventListener("visibilitychange", () => { if (!document.hidden) fitTerm(); });
new ResizeObserver(fitTerm).observe($("#terminal"));
syncTabs();

// ------------------------------------------------------------------ boot

(async () => {
  try { await loadLibrary(); } catch (e) { toast(e.message, true); }
  await refresh();
  route();
  updatePathMeter();
})();
