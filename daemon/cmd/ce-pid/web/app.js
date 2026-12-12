"use strict";
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[c]));
let lang = localStorage.lang || (navigator.language || "en").slice(0, 2);
if (!I18N[lang]) lang = "en";
const t = k => (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k;
const mc = m => `--c: var(--${m || "muted"})`;
const flag = iso => iso && iso.length === 2 ? [...iso.toUpperCase()].map(c => String.fromCodePoint(c.charCodeAt(0) + 0x1F1A5)).join("") : "";
const uniq = a => { const s = {}; return a.filter(x => { const k = String(x || "").trim().toLowerCase(); if (!k || s[k]) return false; s[k] = 1; return true; }); };

function applyLang() {
  document.documentElement.lang = lang;
  $$("[data-t]").forEach(e => e.textContent = t(e.dataset.t));
  $$("[data-tp]").forEach(e => e.placeholder = t(e.dataset.tp));
}
const sel = $("#lang");
for (const [k, v] of Object.entries(I18N)) sel.add(new Option(v.name, k, false, k === lang));
sel.onchange = () => { lang = sel.value; localStorage.lang = lang; applyLang(); renderList(); renderLeds(); if (settings) buildModeCards(); };

function toast(msg, bad) {
  const el = $("#toast"); el.textContent = msg; el.className = "toast" + (bad ? " bad" : ""); el.hidden = false;
  clearTimeout(toast.h); toast.h = setTimeout(() => el.hidden = true, 4500);
}

// ---------- routing ----------
function route() {
  let id = (location.hash || "#radio").slice(1);
  if (id === "live") id = "radio";
  if (!$("#" + id + ".page")) id = "radio";
  $$(".page").forEach(p => p.hidden = p.id !== id);
  $$(".tabs a").forEach(a => a.classList.toggle("on", a.getAttribute("href") === "#" + id));
  if (id === "settings") loadSettings().catch(e => toast(e.message, true));
  if (id === "system") loadSystem().catch(e => toast(e.message, true));
  if (id === "history") loadHistory().catch(() => {});
  if (id === "radio") QRVMap.refit();
  logStream(id === "system");
}
addEventListener("hashchange", route);

// ---------- auth ----------
let auth = localStorage.qrvAuth || sessionStorage.auth || "";
let asking = null; // one login prompt at a time, shared by every request waiting for it
function askPassword() {
  if (asking) return asking;
  return asking = new Promise(res => {
    const d = $("#login"), f = $("#f-login");
    f.p.value = "";
    d.onclose = () => { asking = null; res(d.returnValue === "ok" ? f.p.value : null); };
    d.returnValue = ""; d.showModal();
  });
}
$("#login-cancel").onclick = () => $("#login").close("cancel");
$("#f-login").addEventListener("submit", () => { $("#login").returnValue = "ok"; });
const saveAuth = a => { auth = a; if (a) localStorage.qrvAuth = a; else localStorage.removeItem("qrvAuth"); };
async function authed(path, opts = {}) {
  const hdr = () => Object.assign({}, opts.headers, {"X-QRV": "1"}, auth ? {Authorization: "Basic " + auth} : {});
  let r = await fetch(path, {...opts, headers: hdr()});
  for (let tries = 0; r.status === 401 && tries < 3; tries++) {
    const before = auth;
    const p = await askPassword();
    if (p === null) throw new Error(t("login_needed"));
    if (auth === before) saveAuth(btoa("admin:" + p)); // another request may have logged in already
    r = await fetch(path, {...opts, headers: hdr()});
    if (r.status === 401) { saveAuth(""); toast(t("wrong_pw"), true); }
  }
  if (r.status === 401) throw new Error(t("wrong_pw"));
  return r;
}
async function api(path, opts = {}) {
  const r = await authed(path, opts);
  if (!r.ok) throw new Error((await r.text()).trim() || r.status);
  return r.headers.get("content-type")?.includes("json") ? r.json() : r.text();
}
const post = (path, body) => api(path, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
async function download(path) { // keeps the Basic auth header (a plain link would not)
  const r = await authed(path); if (!r.ok) throw new Error(await r.text());
  const cd = r.headers.get("content-disposition") || "", name = (cd.match(/filename="([^"]+)"/) || [])[1] || "qrv.txt";
  const a = document.createElement("a"); a.href = URL.createObjectURL(await r.blob()); a.download = name; a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 4000);
}

// ---------- formatting ----------
let snap = null, status = null, live = null;
const fmtTime = s => new Date(s).toLocaleTimeString([], {hour: "2-digit", minute: "2-digit", second: "2-digit"});
const fmtDate = s => new Date(s).toLocaleString([], {day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit"});
const fmtDur = s => s >= 3600 ? `${Math.floor(s / 3600)}h${String(Math.floor(s % 3600 / 60)).padStart(2, "0")}`
  : s >= 60 ? `${Math.floor(s / 60)}m${String(Math.round(s % 60)).padStart(2, "0")}` : `${Math.round(s)}s`;
const mmss = s => Math.floor(s / 60) + ":" + String(Math.floor(s % 60)).padStart(2, "0");
const dst = c => c.mode === "DMR" ? (c.group ? "TG " : t("private") + " ") + c.dst : c.mode === "P25" || c.mode === "NXDN" ? (c.group ? "TG " : "") + c.dst : c.dst;

function item(c, long, isNew) {
  const name = uniq([c.name, c.city || c.state, c.country]).join(" · ");
  const res = c.result === "lost" ? `<span class="tag bad">${t("lost")}</span>` : c.result === "rejected" ? `<span class="tag bad">${t("rejected")}</span>` : "";
  return `<div class="item${isNew ? " new" : ""}">
    <div class="tm">${long ? fmtDate(c.start) : fmtTime(c.start)}</div>
    <div class="who"><b${isFav(c.callsign) ? ' class="fav"' : ""}>${isFav(c.callsign) ? "★ " : ""}${esc(c.callsign || c.src_id)}</b><small>${esc(name)}</small></div>
    <div class="dst">${esc(dst(c))}${c.slot ? ` <small>TS${c.slot}</small>` : ""}</div>
    <div class="meta"><span class="tag m" style="${mc(c.mode)}">${esc(c.mode)}</span>
      ${c.source === "rf" ? `<span class="tag rf">RF</span>` : ""}${c.data ? `<span class="tag">${c.mode === "POCSAG" ? "PAGE" : "SMS"}</span>` : ""}${res}
      ${c.data ? "" : `<span class="tag">${fmtDur(c.duration)}${c.ber ? " · " + c.ber.toFixed(1) + "%" : ""}</span>`}</div>
  </div>`;
}

// ---------- LCD ----------
const BARS = 20;
$("#l-bars").innerHTML = "<i></i>".repeat(BARS);
let callStart = 0, callKey = "";
function lcd() {
  const c = live?.active && live.current, st = status?.station || {}, L = $("#lcd");
  const set = (id, v, html) => { const e = $("#" + id); if (html) { if (e.innerHTML !== v) e.innerHTML = v; } else if (e.textContent !== v) e.textContent = v; };
  set("l-freq", st.tx_freq ? (st.tx_freq / 1e6).toFixed(4) + " MHZ" + (st.duplex ? " DUP" : "") : "---.---- MHZ");
  const td = snap?.today || {};
  set("l-today", `${td.calls || 0} QSO · ${fmtDur(td.airtime_s || 0)}`);
  set("l-net", live?.net ? live.net.slice(0, 14) : "");
  if (c) {
    const key = c.id + "/" + c.tg + "/" + c.mode;
    if (key !== callKey) {
      callKey = key; callStart = Date.now() - (live.elapsed || 0) * 1000;
      L.classList.remove("rx"); void L.offsetWidth; L.classList.add("rx");
    }
    L.classList.toggle("tx", !!c.rf);
    set("l-mode", c.mode); set("l-slot", c.slot ? "TS" + c.slot : "");
    set("l-src", c.rf ? "RF" : "NET");
    set("l-flag", flag(c.iso)); set("l-call", c.callsign || c.id);
    set("l-name", uniq([c.name, c.city, c.state, c.country]).join(" · ") + (c.alias && c.alias !== c.callsign ? " · " + c.alias : ""));
    const tg = c.tg ? (c.group === false && c.mode === "DMR" ? "PRIV " + c.tg : (/^\d+$/.test(c.tg) ? "TG " : "") + c.tg) : "";
    set("l-tg", esc(tg) + (c.tgname ? ` <span class="dim">${esc(c.tgname)}</span>` : ""), true);
    set("l-ber", c.ber ? "BER " + c.ber.toFixed(1) + "%" : "");
    $("#scope-chip").textContent = (c.callsign || c.id) + " · " + c.mode;
    $("#o-flag").textContent = flag(c.iso); $("#o-call").textContent = c.callsign || c.id;
    $("#o-name").textContent = uniq([c.name, c.city, c.state, c.country]).join(" · ");
    $("#o-tg").textContent = tg + (c.tgname ? " " + c.tgname : "");
    $("#scope").classList.add("oncall");
  } else {
    callKey = ""; L.classList.remove("tx", "rx");
    const m = live?.mode && !["idle", "unknown", "lockout", "error"].includes(live.mode) ? live.mode.toUpperCase() : "STBY";
    set("l-mode", m); set("l-slot", ""); set("l-src", snap?.modem_ok === false ? "NO MODEM" : "IDLE");
    set("l-flag", ""); set("l-call", st.callsign || "QRV");
    const h = (live?.heard || [])[0];
    set("l-name", h ? `${t("last")}: ${h.callsign} · ${agoTxt(h.ago)}` : t("listening"));
    const cur = (status?.modes || []).find(x => x.mode === chMode()) || {};
    set("l-tg", cur.target ? esc(cur.target) + ` <span class="dim">${esc(chMode())}</span>` : `<span class="dim">${esc(live?.me?.grid || "")}</span>`, true);
    set("l-ber", ""); set("l-dur", "0:00");
    $("#scope-chip").textContent = live?.me?.grid ? "QTH " + live.me.grid : "—";
    $("#scope").classList.remove("oncall");
  }
}
function agoTxt(s) { return s < 60 ? s + "s" : s < 3600 ? Math.floor(s / 60) + "min" : Math.floor(s / 3600) + "h"; }
setInterval(() => { // clock, call timer and the S-meter animation
  if (document.hidden) return;
  const n = new Date();
  $("#l-clock").textContent = String(n.getHours()).padStart(2, "0") + (n.getSeconds() % 2 ? " " : ":") + String(n.getMinutes()).padStart(2, "0");
  const c = live?.active && live.current, bars = $$("#l-bars i");
  let lvl = 0;
  if (c) {
    $("#l-dur").textContent = mmss((Date.now() - callStart) / 1000);
    const base = c.rf ? 18 : Math.max(6, 18 - (c.ber || 0) * 2);
    lvl = Math.max(2, Math.min(BARS, Math.round(base + (Math.random() * 4 - 2))));
  }
  bars.forEach((b, i) => { b.className = i < lvl ? (i >= BARS - 3 ? "on hot" : "on") : ""; });
}, 250);

// ---------- mode LEDs ----------
function modeState(m) {
  if (!m.enabled) return ["off", t("disabled")];
  if (m.unit !== "active") return ["bad", t("gw_down")];
  if (m.mode === "POCSAG" || m.mode === "APRS") return ["ok", m.target || t("running")];
  if (m.link === "ok") return ["ok", m.target || t("connected")];
  if (m.link === "failed") return ["bad", t("failed")];
  if (m.link === "idle") return ["warn", t("not_linked")];
  return ["warn", t("connecting")];
}
function renderLeds() {
  if (!status?.modes) return;
  const act = live?.active && live.current?.mode;
  $("#leds").innerHTML = status.modes.map(m => {
    const [cls, st] = modeState(m);
    return `<a class="mled ${cls}${m.mode === act ? " active" : ""}${m.mode === chMode() ? " sel" : ""}" style="${mc(m.mode)}" data-m="${esc(m.mode)}" title="${esc(m.mode + ": " + st)}"><b></b>${esc(m.mode)}</a>`;
  }).join("");
  $$("#leds .mled").forEach(a => a.onclick = () => { const i = ctlModes().indexOf(a.dataset.m); if (i >= 0) { modeIdx = i; modeChanged(); } });
}

// ---------- knobs ----------
// A knob turns by drag (circular), mouse wheel or arrow keys and calls onStep(+1|-1) every detent.
function knob(el, detent, onStep) {
  let ang = 0, acc = 0, last = null;
  const turn = d => { ang += d; el.style.setProperty("--a", ang + "deg"); acc += d; while (Math.abs(acc) >= detent) { const s = Math.sign(acc); acc -= s * detent; onStep(s); } };
  const angleOf = e => { const r = el.getBoundingClientRect(); return Math.atan2(e.clientY - r.top - r.height / 2, e.clientX - r.left - r.width / 2) * 180 / Math.PI; };
  el.addEventListener("pointerdown", e => { el.setPointerCapture(e.pointerId); last = angleOf(e); });
  el.addEventListener("pointermove", e => {
    if (last === null) return;
    const a = angleOf(e); let d = a - last; if (d > 180) d -= 360; if (d < -180) d += 360; last = a; turn(d);
  });
  const end = () => last = null;
  el.addEventListener("pointerup", end); el.addEventListener("pointercancel", end);
  el.addEventListener("wheel", e => { e.preventDefault(); turn(Math.sign(e.deltaY || e.deltaX) * detent); }, {passive: false});
  el.addEventListener("keydown", e => {
    if (["ArrowRight", "ArrowUp"].includes(e.key)) { e.preventDefault(); turn(detent); }
    if (["ArrowLeft", "ArrowDown"].includes(e.key)) { e.preventDefault(); turn(-detent); }
    if (e.key === "Enter") doLink();
  });
}

// ---------- channel control ----------
let modeIdx = 0, chList = [], chIdx = -1, chTimer = 0, module = localStorage.qrvModule || "C";
function ctlModes() {
  const ms = (status?.modes || []).filter(m => m.enabled && !["POCSAG", "APRS"].includes(m.mode)).map(m => m.mode);
  if (ms.includes("DMR")) ms.splice(ms.indexOf("DMR") + 1, 0, "XLX");
  return ms.length ? ms : ["DMR"];
}
const chMode = () => ctlModes()[Math.min(modeIdx, ctlModes().length - 1)];
const CH_SRC = {DMR: "dmr", XLX: "xlx", "D-Star": "dstar", YSF: "ysf", P25: "p25", NXDN: "nxdn"};
async function modeChanged() {
  const m = chMode();
  localStorage.qrvMode = m;
  renderLeds();
  showCh(m, t("loading"), "");
  chList = [];
  try {
    let list = await api(`/api/reflectors/${CH_SRC[m]}?q=`);
    if (m === "DMR" && bm?.talkgroups) {
      const mine = bm.talkgroups.map(x => ({id: String(x.tg), name: (x.name || "") + " · " + x.kind}));
      list = mine.concat(list.filter(r => !mine.some(x => x.id === r.id)));
    }
    chList = list;
  } catch (e) { chList = []; }
  const cur = (status?.modes || []).find(x => x.mode === m)?.target || "";
  chIdx = Math.max(0, chList.findIndex(r => cur && (cur.toUpperCase().startsWith(String(r.id).toUpperCase()) || cur === r.name)));
  showCh(m, chList[chIdx] ? chLabel(chList[chIdx]) : t("no_list"), chList.length ? `${chIdx + 1}/${chList.length}` : "");
}
function chLabel(r) {
  const m = chMode(), id = String(r.id).trim();
  if (m === "DMR") return "TG " + id + (r.name && r.name !== id ? " " + r.name : "");
  if (m === "XLX" || m === "D-Star") return id + " " + module + (r.name && r.name !== id && !r.name.startsWith("XLX") ? " " + r.name : "");
  if (m === "YSF") return (r.name || id).trim();
  return "TG " + id + (r.name && r.name !== id ? " " + r.name : "");
}
function showCh(mode, txt, hint) {
  $("#l-ch").hidden = false;
  $("#l-chmode").textContent = mode;
  $("#l-chtxt").textContent = txt;
  $("#l-chhint").textContent = hint ? hint + " · PUSH LINK" : "";
  clearTimeout(chTimer); chTimer = setTimeout(() => $("#l-ch").hidden = true, 6000);
}
function chStep(s) {
  if (!chList.length) return modeChanged();
  chIdx = (chIdx + s + chList.length) % chList.length;
  showCh(chMode(), chLabel(chList[chIdx]), `${chIdx + 1}/${chList.length}`);
}
function target() {
  const m = chMode(), r = chList[chIdx]; if (!r) return "";
  const id = String(r.id).trim();
  if (m === "XLX" || m === "D-Star") return id + " " + module;
  return id;
}
async function doLink(tgt) {
  const m = chMode(); tgt = tgt || target();
  if (!tgt) return toast(t("pick_first"), true);
  press("#b-link");
  try {
    if (m === "DMR") {
      if (!bm?.has_key) return toast(t("bm_nokey"), true);
      await post("/api/bm", {action: "add", tg: +tgt});
      toast("TG " + tgt + " STATIC OK"); setTimeout(loadBM, 1500);
    } else {
      const r = await post("/api/control", {mode: m, action: "link", target: tgt});
      toast(m + " → " + tgt + (r.reply ? " · " + r.reply : ""));
      setTimeout(pollStatus, 2500); setTimeout(pollStatus, 6000);
    }
  } catch (e) { toast(e.message, true); }
}
async function doUnlink() {
  const m = chMode(); press("#b-unlink");
  try {
    if (m === "DMR") {
      if (!bm?.has_key) return toast(t("bm_nokey_drop"), true);
      await post("/api/bm", {action: "drop"}); toast("DROP DYNAMIC OK"); setTimeout(loadBM, 1500);
    } else {
      const cur = (status?.modes || []).find(x => x.mode === m)?.target || "";
      await post("/api/control", {mode: m, action: "unlink", target: cur});
      toast(m + " UNLINK"); setTimeout(pollStatus, 2500);
    }
  } catch (e) { toast(e.message, true); }
}
function press(s) { const b = $(s); if (!b) return; b.classList.add("press"); setTimeout(() => b.classList.remove("press"), 160); }

knob($("#k-ch"), 15, chStep);
knob($("#k-mode"), 40, s => { const n = ctlModes().length; modeIdx = (modeIdx + s + n) % n; modeChanged(); });
$("#b-link").onclick = () => doLink();
$("#b-unlink").onclick = doUnlink;
$("#b-mod").onclick = () => {
  module = String.fromCharCode((module.charCodeAt(0) - 64) % 26 + 65); localStorage.qrvModule = module;
  if (chList[chIdx]) showCh(chMode(), chLabel(chList[chIdx]), "MODULE " + module); else toast("MODULE " + module);
};
$("#b-direct").onclick = () => { const f = $("#f-direct"); f.hidden = !f.hidden; f.dataset.kind = "ch"; $("#direct-lbl").textContent = chMode(); if (!f.hidden) $("#direct-in").focus(); };
$("#f-direct").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, v = $("#direct-in").value.trim();
  if (!v) return;
  if (f.dataset.kind === "mem") { await saveProfile(v); } else { await doLink(v.toUpperCase()); }
  $("#direct-in").value = ""; f.hidden = true;
};
$("#b-cwid").onclick = async () => { try { await post("/api/command", {Command: "cw " + status.station.callsign}); toast("CW ID"); } catch (e) { toast(e.message, true); } };
const fullMap = () => { $("#scope").classList.toggle("full"); setTimeout(QRVMap.refit, 50); };
$("#b-fs").onclick = fullMap; $("#b-fs2").onclick = fullMap;
addEventListener("keydown", e => { if (e.key === "Escape" && $("#scope").classList.contains("full")) fullMap(); });

// ---------- BrandMeister ----------
let bm = null;
async function loadBM() {
  try { bm = await api("/api/bm"); } catch (e) { $("#bm-panel").hidden = true; return; }
  $("#bm-panel").hidden = false;
  $("#bm-dev").textContent = `${bm.device} · ${bm.status || ""}`;
  $("#bm-tgs").innerHTML = (bm.talkgroups || []).map(x => `<span class="tgc ${x.kind}">TG ${x.tg}${x.name ? ` <small>${esc(x.name)}</small>` : ""}<small>${x.kind === "static" ? "STATIC" : x.kind === "dynamic" ? "DYN" : "TIMED"}${x.slot ? " TS" + x.slot : ""}</small>
    ${x.kind === "static" && bm.has_key ? `<button data-tg="${x.tg}" data-slot="${x.slot}" title="remove">×</button>` : ""}</span>`).join("") || `<span class="mut">${t("bm_none")}</span>`;
  $("#bm-hint").textContent = bm.has_key ? "" : t("bm_hint");
  $("#f-bm").hidden = !bm.has_key;
}
$("#bm-tgs").onclick = async e => {
  const b = e.target.closest("button[data-tg]"); if (!b) return;
  try { await post("/api/bm", {action: "remove", tg: +b.dataset.tg, slot: +b.dataset.slot}); toast("TG " + b.dataset.tg + " REMOVED"); loadBM(); } catch (err) { toast(err.message, true); }
};
$("#f-bm").onsubmit = async e => { e.preventDefault(); const v = $("#bm-tg").value.trim(); if (!/^\d+$/.test(v)) return; try { await post("/api/bm", {action: "add", tg: +v}); $("#bm-tg").value = ""; toast("TG " + v + " STATIC OK"); setTimeout(loadBM, 1200); } catch (err) { toast(err.message, true); } };
$("#b-bmdrop").onclick = async () => { try { await post("/api/bm", {action: "drop"}); toast("DROP DYNAMIC OK"); setTimeout(loadBM, 1200); } catch (e) { toast(e.message, true); } };

// ---------- memories (profiles) ----------
let profs = [], armed = "";
async function loadProfiles() {
  try { profs = await api("/api/profiles"); } catch (e) { profs = []; }
  $("#mems").innerHTML = profs.map(p => `<button class="key mini${p.current ? " on" : ""}" data-p="${esc(p.name)}" title="${esc(p.modes.join(" ") + " · " + (p.network || ""))}"><i></i>${esc(p.name)}</button>`).join("")
    || `<span class="mut">${t("mem_none")}</span>`;
  const pl = $("#profiles");
  if (pl) pl.innerHTML = profs.map(p => `<div class="prow${p.current ? " cur" : ""}"><b>${esc(p.name)}</b><small>${esc(p.modes.join(" · "))}${p.network ? " · " + esc(p.network) : ""}</small>
    <button class="key mini go" data-apply="${esc(p.name)}"><i></i>RECALL</button><button class="key mini stop" data-del="${esc(p.name)}"><i></i>DEL</button></div>`).join("")
    || `<p class="mut">${t("mem_none")}</p>`;
}
async function applyProfile(n) {
  try { toast(t("applying")); const r = await post("/api/profiles", {name: n, action: "apply"}); toast(r.restart_error || "MEM " + n, !!r.restart_error); loadProfiles(); setTimeout(pollStatus, 3000); }
  catch (e) { toast(e.message, true); }
}
async function saveProfile(n) {
  try { await post("/api/profiles", {name: n, action: "save"}); toast("MEM " + n + " SAVED"); loadProfiles(); } catch (e) { toast(e.message, true); }
}
$("#mems").onclick = e => { // press twice to recall: a memory switches modes and restarts the gateways
  const b = e.target.closest("button[data-p]"); if (!b) return;
  if (armed === b.dataset.p) { armed = ""; applyProfile(b.dataset.p); return; }
  armed = b.dataset.p; $$("#mems .key").forEach(k => k.classList.toggle("press", k === b)); toast(t("press_again") + " " + armed);
  setTimeout(() => { armed = ""; $$("#mems .key").forEach(k => k.classList.remove("press")); }, 3000);
};
$("#b-memsave").onclick = () => { const f = $("#f-direct"); f.hidden = false; f.dataset.kind = "mem"; $("#direct-lbl").textContent = "MEM NAME"; $("#direct-in").focus(); };

// ---------- live data ----------
let lastHeardSig = "";
function renderList() {
  if (!snap) return;
  const heard = snap.heard || [], top = heard[0];
  const sig = top ? top.start + top.callsign : "";
  $("#heard").innerHTML = heard.map((c, i) => item(c, false, i === 0 && sig !== lastHeardSig && lastHeardSig !== "")).join("");
  lastHeardSig = sig;
  $("#heard-empty").hidden = heard.length > 0;
  const td = snap.today || {};
  $("#today").textContent = `${td.calls || 0} ${t("today_calls").toLowerCase()} · ${td.stations || 0} ${t("today_stations").toLowerCase()} · ${fmtDur(td.airtime_s || 0)}`;
}
let liveTimer = 0, liveBusy = false;
async function pollLive() {
  clearTimeout(liveTimer);
  if (!document.hidden && !liveBusy) {
    liveBusy = true;
    try { live = await fetch("/api/live", {cache: "no-store"}).then(r => r.json()); QRVMap.update(live); lcd(); renderLeds(); } catch (e) {}
    liveBusy = false;
  }
  liveTimer = setTimeout(pollLive, live?.active ? 1500 : 4000);
}
function events() {
  const es = new EventSource("/api/events");
  es.onmessage = e => { snap = JSON.parse(e.data); renderList(); pollLive(); alertCalls(snap.active); };
  es.onerror = () => { es.close(); setTimeout(events, 3000); };
}
async function pollStatus() {
  try {
    status = await fetch("/api/status").then(r => r.json());
    if (!snap) { snap = status.snapshot; renderList(); }
    const st = status.station;
    $("#ver").textContent = "QRV Hotspot " + status.version;
    document.title = st.callsign + " · QRV";
    renderLeds(); lcd();
  } catch (e) {}
}
document.addEventListener("visibilitychange", () => { if (!document.hidden) pollLive(); });

// ---------- history ----------
async function loadHistory() {
  const q = $("#h-q").value, d = $("#h-days").value;
  const rows = await api(`/api/history?days=${d}&q=${encodeURIComponent(q)}`);
  $("#h-count").textContent = rows.length + " " + t("results");
  $("#h-rows").innerHTML = rows.slice(0, 500).map(c => item(c, true)).join("");
}
$("#h-go").onclick = loadHistory;
$("#h-q").onkeydown = e => { if (e.key === "Enter") loadHistory(); };

// ---------- pickers ----------
function picker(input, fetchFn, onPick) {
  const wrap = document.createElement("div"); wrap.className = "pick";
  input.replaceWith(wrap); wrap.append(input);
  const box = document.createElement("div"); box.className = "opts"; box.hidden = true; wrap.append(box);
  let items = [], idx = -1, timer;
  const show = async () => {
    items = await fetchFn(input.value.trim()).catch(() => []);
    idx = -1;
    box.innerHTML = items.slice(0, 80).map((r, i) => `<div data-i="${i}"><b>${esc(r.id)}</b><span>${esc(r.name !== r.id ? r.name : r.desc || "")}</span><small>${esc(r.country || "")}</small></div>`).join("")
      || `<div class="mut">${t("no_match")}</div>`;
    box.hidden = false;
  };
  input.addEventListener("focus", show);
  input.addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(show, 180); });
  input.addEventListener("keydown", e => {
    const n = box.children.length;
    if (e.key === "ArrowDown") { idx = Math.min(n - 1, idx + 1); e.preventDefault(); }
    else if (e.key === "ArrowUp") { idx = Math.max(0, idx - 1); e.preventDefault(); }
    else if (e.key === "Enter" && idx >= 0 && items[idx]) { e.preventDefault(); onPick(items[idx]); box.hidden = true; return; }
    else if (e.key === "Escape") { box.hidden = true; return; }
    else return;
    $$("div", box).forEach((d, i) => d.classList.toggle("on", i === idx));
  });
  box.addEventListener("mousedown", e => {
    const d = e.target.closest("[data-i]"); if (!d) return;
    e.preventDefault(); onPick(items[+d.dataset.i]); box.hidden = true;
  });
  input.addEventListener("blur", () => setTimeout(() => box.hidden = true, 120));
}
const reflectors = mode => q => api(`/api/reflectors/${mode}?q=${encodeURIComponent(q)}`);

function tgList(el, mode, values) {
  let list = String(values || "").split(/[,\s;]+/).filter(Boolean);
  const draw = () => {
    el.dataset.v = list.join(",");
    $(".tglist", el).innerHTML = list.map(v => `<span>TG ${esc(v)}<button type="button" data-v="${esc(v)}">×</button></span>`).join("");
  };
  el.innerHTML = `<input placeholder="${esc(t("add_tg"))}" inputmode="numeric"><div class="tglist"></div>`;
  const inp = $("input", el);
  const add = v => { v = String(v).replace(/\D/g, ""); if (v && !list.includes(v)) list.push(v); inp.value = ""; draw(); };
  picker(inp, reflectors(mode), r => add(r.id));
  inp.addEventListener("keydown", e => { if (e.key === "Enter" && /^\d+$/.test(inp.value)) { e.preventDefault(); add(inp.value); } });
  el.addEventListener("click", e => { const b = e.target.closest("button[data-v]"); if (b) { list = list.filter(x => x !== b.dataset.v); draw(); } });
  draw();
}

// ---------- settings ----------
let settings = null, hosts = [], openMode = "";
const onoff = (name, inv) => `<select name="${name}"><option value="${inv ? "true" : "false"}">${t("off")}</option><option value="${inv ? "false" : "true"}">${t("on")}</option></select>`;
const MODE_CARDS = [
  {m: "DMR", body: () => `
    <div class="grid">
      <label class="wide"><span>${t("network")}</span><input name="netpick" placeholder="${esc(t("pick_net"))}"></label>
      <label><span>${t("address")}</span><input name="net_address"></label>
      <label><span>${t("port")}</span><input name="net_port" inputmode="numeric"></label>
      <label><span>${t("password")}</span><input name="net_password" type="password" placeholder="${esc(t("unchanged"))}" autocomplete="new-password"></label>
      <label><span>${t("net_id")}</span><input name="net_id" inputmode="numeric"></label>
      <label><span>${t("cc")}</span><input name="color_code" inputmode="numeric"></label>
      <label class="wide"><span>${t("options")}</span><input name="net_options" placeholder="TS2=91;DIAL=0"></label>
      <label class="wide"><span>${t("bm_key")}</span><input name="bm_api_key" type="password" placeholder="${esc(t("bm_key_ph"))}" autocomplete="new-password"></label>
    </div><p class="hint">${t("dmr_hint")}</p>
    <div class="sub"><div class="grid">
      <label><span>XLX</span>${onoff("xlx_enabled")}</label>
      <label><span>${t("reflector_start")}</span><input name="xlx_startup" inputmode="numeric" placeholder="493"></label>
      <label><span>${t("module")}</span><input name="xlx_module" maxlength="1" class="upper" placeholder="E"></label>
      <label><span>TG</span><input name="xlx_tg" inputmode="numeric" placeholder="6"></label>
    </div><p class="hint">${t("xlx_hint")}</p></div>`},
  {m: "D-Star", body: () => `
    <div class="grid">
      <label><span>${t("module")}</span><select name="ds_module"><option>A</option><option>B</option><option>C</option><option>D</option></select></label>
      <label class="wide"><span>${t("reflector_start")}</span><input name="ds_reflector" placeholder="REF001 C · XLX307 B · DCS002 S"></label>
      <label><span>ircDDB</span><select name="ds_ircddb"><option value="true">${t("on")}</option><option value="false">${t("off")}</option></select></label>
    </div><p class="hint">${t("dstar_hint")}</p>`},
  {m: "YSF", body: () => `
    <div class="grid">
      <label class="wide"><span>${t("reflector_start")}</span><input name="ysf_startup" placeholder="Brazil · FCS00290"></label>
      <label><span>${t("revert")}</span><select name="ysf_revert"><option value="false">${t("off")}</option><option value="true">${t("on")}</option></select></label>
      <label><span>${t("inactivity")}</span><input name="ysf_inactive" inputmode="numeric"></label>
      <label><span>Wires-X passthrough</span><select name="ysf_wiresx"><option value="false">${t("off")}</option><option value="true">${t("on")}</option></select></label>
    </div><p class="hint">${t("ysf_hint")}</p>`},
  {m: "P25", body: () => `
    <div class="grid">
      <label><span>NAC</span><input name="p25_nac" inputmode="numeric"></label>
      <label class="wide"><span>${t("static_tgs")}</span><div class="tg" id="p25-tgs"></div></label>
    </div><p class="hint">${t("p25_hint")}</p>`},
  {m: "NXDN", body: () => `
    <div class="grid">
      <label><span>RAN</span><input name="nxdn_ran" inputmode="numeric"></label>
      <label class="wide"><span>${t("static_tgs")}</span><div class="tg" id="nxdn-tgs"></div></label>
    </div><p class="hint">${t("nxdn_hint")}</p>`},
  {m: "POCSAG", body: () => `
    <div class="grid">
      <label><span>${t("pocsag_freq")}</span><input name="pg_freq" inputmode="decimal"></label>
      <label><span>${t("server")}</span><input name="pg_server"></label>
      <label><span>DAPNET AuthKey</span><input name="pg_key" type="password" placeholder="${esc(t("unchanged"))}" autocomplete="new-password"></label>
    </div><p class="hint">${t("pocsag_hint")}</p>`},
  {m: "APRS", body: () => `
    <div class="grid">
      <label><span>${t("server")}</span><input name="aprs_server"></label>
      <label><span>SSID</span><input name="aprs_suffix" placeholder="10"></label>
    </div><p class="hint">${t("aprs_hint")}</p>`},
];

function modeEnabled(s, m) {
  return m === "DMR" ? s.dmr : ({"D-Star": s.modes.dstar, YSF: s.modes.ysf, P25: s.modes.p25, NXDN: s.modes.nxdn, POCSAG: s.modes.pocsag, APRS: s.modes.aprs})[m].enabled;
}

function buildModeCards() {
  const s = settings, f = $("#f-set");
  $("#modecards").innerHTML = MODE_CARDS.map(c => {
    const on = modeEnabled(s, c.m);
    return `<div class="panel mcard ${on ? "" : "off"} ${on && (openMode === c.m || !openMode) ? "" : "closed"}" style="${mc(c.m)}" data-m="${c.m}">
      <div class="mh"><div><h3>${c.m}</h3><p>${t("desc_" + c.m)}</p></div>
        <label class="sw" onclick="event.stopPropagation()"><input type="checkbox" name="en_${c.m}" ${on ? "checked" : ""}><i></i></label></div>
      <div class="mb">${c.body()}</div></div>`;
  }).join("");
  $$(".mcard").forEach(card => {
    $(".mh", card).onclick = () => card.classList.toggle("closed");
    $(".sw input", card).onchange = e => { card.classList.toggle("off", !e.target.checked); card.classList.toggle("closed", !e.target.checked); };
  });
  const n = (s.networks || []).find(x => x.enabled) || (s.networks || [])[0] || {}, m = s.modes, x = s.xlx || {};
  f.netpick.value = n.name || ""; f.net_address.value = n.address || ""; f.net_port.value = n.port || 62031;
  f.net_password.value = ""; f.net_id.value = n.id || ""; f.net_options.value = n.options || ""; f.color_code.value = s.color_code;
  f.bm_api_key.value = ""; f.bm_api_key.placeholder = s.bm_api_key ? t("unchanged") : t("bm_key_ph");
  f.xlx_enabled.value = String(!!x.enabled); f.xlx_startup.value = x.startup || ""; f.xlx_module.value = x.module || ""; f.xlx_tg.value = x.tg || "";
  f.ds_module.value = m.dstar.module || "B"; f.ds_reflector.value = m.dstar.reflector || ""; f.ds_ircddb.value = String(m.dstar.ircddb);
  f.ysf_startup.value = m.ysf.startup || ""; f.ysf_revert.value = String(m.ysf.revert); f.ysf_inactive.value = m.ysf.inactivity_min || 10;
  f.ysf_wiresx.value = String(m.ysf.wiresx_passthrough);
  f.p25_nac.value = m.p25.nac; f.nxdn_ran.value = m.nxdn.ran;
  f.pg_freq.value = (m.pocsag.frequency / 1e6).toFixed(4); f.pg_server.value = m.pocsag.server || ""; f.pg_key.value = "";
  f.pg_key.placeholder = m.pocsag.auth_key ? t("unchanged") : "hampager.de";
  f.aprs_server.value = m.aprs.server || ""; f.aprs_suffix.value = m.aprs.suffix || "";
  tgList($("#p25-tgs"), "p25", m.p25.static);
  tgList($("#nxdn-tgs"), "nxdn", m.nxdn.static);
  picker(f.netpick, async q => hosts.filter(h => (h.name + " " + h.address).toLowerCase().includes(q.toLowerCase()))
    .map(h => ({id: h.name, name: h.address, country: h.kind})), r => {
    const h = hosts.find(x => x.name === r.id); f.netpick.value = h.name; f.net_address.value = h.address; f.net_port.value = h.port;
    f.net_password.value = h.password || ""; f.net_password.placeholder = h.password ? "" : t("your_password");
  });
  picker(f.ds_reflector, reflectors("dstar"), r => { f.ds_reflector.value = r.id.trim() + " " + (r.id.startsWith("DCS") ? "S" : "C"); f.ds_reflector.focus(); });
  picker(f.ysf_startup, reflectors("ysf"), r => f.ysf_startup.value = r.name.trim());
  if (openMode) $(`.mcard[data-m="${openMode}"]`)?.scrollIntoView({behavior: "smooth", block: "start"});
}

async function loadSettings() {
  settings = await api("/api/settings");
  if (!hosts.length) hosts = await api("/api/networks").catch(() => []);
  const f = $("#f-set"), s = settings;
  f.callsign.value = s.callsign; f.dmr_id.value = s.dmr_id || ""; f.location.value = s.location || "";
  f.latitude.value = s.latitude; f.longitude.value = s.longitude; f.description.value = s.description || ""; f.url.value = s.url || "";
  f.rx.value = (s.rx_freq / 1e6).toFixed(4); f.tx.value = (s.tx_freq / 1e6).toFixed(4);
  f.duplex.value = String(s.duplex); f.cw_id.value = String(s.cw_id);
  f.rx_offset.value = s.modem.rx_offset; f.tx_offset.value = s.modem.tx_offset;
  f.open_access.value = String(!!s.open_access); f.timeout_s.value = s.timeout_s || 240;
  f.rf_mode_hang.value = s.rf_mode_hang || ""; f.net_mode_hang.value = s.net_mode_hang || "";
  f.display_type.value = s.display.type; f.display_rotate.value = String(s.display.rotate);
  const n = s.notify || {}, pl = s.tg_plan || {};
  f.tg_on.value = String(!!n.telegram); f.tg_at_start.value = String(!!n.at_start); f.tg_token.value = "";
  f.tg_token.placeholder = n.bot_token ? t("unchanged") : "123456:ABC…"; f.tg_chat.value = n.chat_id || "";
  f.tg_min.value = n.min_sec || ""; f.tg_tgs.value = n.tgs || ""; f.tg_quiet.value = n.quiet || "";
  f.favorites.value = n.favorites || ""; localStorage.qrvFavs = n.favorites || ""; f.tg_own.value = String(!!n.own); f.browser_alert.value = localStorage.qrvAlert || "off";
  f.follow_rf.value = String(!!pl.follow_rf); f.idle_min.value = pl.idle_min || ""; f.metrics.value = String(!!s.metrics);
  f.schedule.value = (pl.schedule || []).map(i => `${i.days ? i.days + " " : ""}${i.from}-${i.to} ${i.tg}`).join("\n");
  const an = s.announce || {}, xm = s.cross_mode || {};
  f.ann_on.value = String(!!an.enabled); f.ann_lang.value = an.lang || "pt_PT"; f.ann_min.value = an.min_sec || ""; f.ann_fav.value = String(!!an.fav_only);
  f.xm_on.value = String(!!xm.enabled); f.xm_tg.value = xm.tg || ""; f.xm_suffix.value = xm.suffix || "";
  loadPlan(); loadXM();
  buildModeCards();
  openMode = "";
}

$("#f-set").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, s = structuredClone(settings), m = s.modes;
  s.callsign = f.callsign.value.trim().toUpperCase(); s.dmr_id = +f.dmr_id.value || 0;
  s.location = f.location.value; s.latitude = +f.latitude.value || 0; s.longitude = +f.longitude.value || 0;
  s.description = f.description.value; s.url = f.url.value.trim();
  s.rx_freq = Math.round(+f.rx.value * 1e6); s.tx_freq = Math.round(+f.tx.value * 1e6);
  s.duplex = f.duplex.value === "true"; s.cw_id = f.cw_id.value === "true";
  s.modem.rx_offset = +f.rx_offset.value || 0; s.modem.tx_offset = +f.tx_offset.value || 0;
  s.open_access = f.open_access.value === "true"; s.timeout_s = +f.timeout_s.value || 240;
  s.rf_mode_hang = +f.rf_mode_hang.value || 0; s.net_mode_hang = +f.net_mode_hang.value || 0;
  s.display.type = f.display_type.value; s.display.rotate = f.display_rotate.value === "true";
  s.notify = {telegram: f.tg_on.value === "true", at_start: f.tg_at_start.value === "true",
    bot_token: f.tg_token.value.trim() || (settings.notify?.bot_token ? "********" : ""), chat_id: f.tg_chat.value.trim(),
    min_sec: +f.tg_min.value || 0, tgs: f.tg_tgs.value.trim(), quiet: f.tg_quiet.value.trim(),
    favorites: f.favorites.value.trim().toUpperCase(), own: f.tg_own.value === "true"};
  localStorage.qrvAlert = f.browser_alert.value; localStorage.qrvFavs = s.notify.favorites;
  if (f.browser_alert.value !== "off" && "Notification" in window && Notification.permission === "default") Notification.requestPermission();
  const sched = [];
  for (const line of f.schedule.value.split("\n").map(l => l.trim()).filter(Boolean)) {
    const m2 = line.match(/^(?:([0-6][0-6,\-]*)\s+)?(\d{1,2}:\d{2})\s*-\s*(\d{1,2}:\d{2})\s+(\d+)$/);
    if (!m2) return toast(t("bad_sched") + " " + line, true);
    sched.push({days: m2[1] || "", from: m2[2].padStart(5, "0"), to: m2[3].padStart(5, "0"), tg: +m2[4]});
  }
  s.tg_plan = {schedule: sched, follow_rf: f.follow_rf.value === "true", idle_min: +f.idle_min.value || 0};
  s.metrics = f.metrics.value === "true";
  s.announce = {enabled: f.ann_on.value === "true", lang: f.ann_lang.value, min_sec: +f.ann_min.value || 0, fav_only: f.ann_fav.value === "true"};
  s.cross_mode = {enabled: f.xm_on.value === "true", tg: +f.xm_tg.value || 0, suffix: +f.xm_suffix.value || 0};
  if (s.cross_mode.enabled && !s.cross_mode.tg) return toast(t("xm_need_tg"), true);
  if ((sched.length || s.tg_plan.follow_rf || s.tg_plan.idle_min) && !settings.bm_api_key && !f.bm_api_key.value.trim()) toast(t("bm_nokey"), true);
  s.dmr = f["en_DMR"].checked; s.color_code = +f.color_code.value || 1;
  s.bm_api_key = f.bm_api_key.value.trim() || (settings.bm_api_key ? "********" : "");
  s.xlx = {enabled: f.xlx_enabled.value === "true", startup: +f.xlx_startup.value || 0, module: f.xlx_module.value.trim().toUpperCase(), tg: +f.xlx_tg.value || 0};
  const old = (s.networks || []).find(x => x.enabled) || (s.networks || [])[0] || {};
  const name = f.netpick.value.trim() || old.name || "DMR";
  const prev = (s.networks || []).find(x => x.name === name);
  const net = {name, kind: (hosts.find(h => h.name === name) || {}).kind || prev?.kind || old.kind || "custom",
    address: f.net_address.value.trim(), port: +f.net_port.value || 62031,
    password: f.net_password.value || (prev ? "********" : ""), id: +f.net_id.value || 0,
    options: f.net_options.value.trim(), enabled: true};
  s.networks = [net, ...(s.networks || []).filter(x => x.name !== name).map(x => ({...x, enabled: false}))];
  m.dstar = {enabled: f["en_D-Star"].checked, module: f.ds_module.value, reflector: f.ds_reflector.value.trim().toUpperCase(), ircddb: f.ds_ircddb.value === "true"};
  m.ysf = {enabled: f.en_YSF.checked, startup: f.ysf_startup.value.trim(), revert: f.ysf_revert.value === "true",
    inactivity_min: +f.ysf_inactive.value || 10, wiresx_passthrough: f.ysf_wiresx.value === "true"};
  m.p25 = {enabled: f.en_P25.checked, nac: +f.p25_nac.value || 293, static: $("#p25-tgs").dataset.v || ""};
  m.nxdn = {enabled: f.en_NXDN.checked, ran: +f.nxdn_ran.value || 1, static: $("#nxdn-tgs").dataset.v || ""};
  m.pocsag = {enabled: f.en_POCSAG.checked, frequency: Math.round(+f.pg_freq.value * 1e6), server: f.pg_server.value.trim(),
    auth_key: f.pg_key.value || (settings.modes.pocsag.auth_key ? "********" : "")};
  m.aprs = {...m.aprs, enabled: f.en_APRS.checked, server: f.aprs_server.value.trim(), suffix: f.aprs_suffix.value.trim()};
  if (m.pocsag.enabled && !m.pocsag.auth_key) return toast(t("need_authkey"), true);
  const msg = $("#set-msg"), btn = $("button[type=submit]", f);
  msg.textContent = t("applying"); btn.disabled = true;
  try {
    const r = await post("/api/settings", s);
    msg.textContent = "";
    if (r.restart_error) toast(r.restart_error, true); else toast(r.changed?.length ? t("saved") : t("saved_same"));
    settings = await api("/api/settings");
    setTimeout(pollStatus, 2500); setTimeout(loadBM, 2000);
  } catch (err) { msg.textContent = ""; toast(err.message, true); }
  btn.disabled = false;
};

$("#f-pass").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, m = $("#pass-msg");
  try {
    await post("/api/password", {Current: f.current.value, New: f.new.value});
    saveAuth(btoa("admin:" + f.new.value)); m.textContent = t("pw_ok"); f.reset(); checkSetup();
  } catch (err) { m.textContent = err.message; }
};

// ---------- system ----------
async function loadSystem() {
  await pollStatus();
  const h = status.host, health = await fetch("/api/health").then(r => r.json());
  const up = h.uptime_s > 86400 ? Math.floor(h.uptime_s / 86400) + "d " + Math.floor(h.uptime_s % 86400 / 3600) + "h" : Math.floor(h.uptime_s / 3600) + "h" + Math.floor(h.uptime_s % 3600 / 60) + "m";
  const kv = [[t("model"), h.model], [t("hostname"), h.hostname], [t("ip"), (h.ips || []).join(", ")], ["Modem", status.modem || "—"],
    [t("temp"), h.temp_c ? h.temp_c.toFixed(1) + " °C" : "—"], [t("load"), h.load], [t("mem"), h.mem_available_mb + " MB"],
    [t("uptime"), up], [t("ids"), (health.ids || 0).toLocaleString()]];
  $("#hostinfo").innerHTML = kv.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join("");
  $("#services").innerHTML = Object.entries(h.units || {}).map(([k, v]) =>
    `<div class="${esc(v)}"><i></i>${esc(k.replace(/^ce-/, ""))}<small style="margin-left:auto">${esc(v)}</small></div>`).join("");
  loadProfiles();
}
const sysAct = async (action, ask) => { if (ask && !confirm(ask)) return; try { await post("/api/system", {action}); toast(t("done")); } catch (e) { toast(e.message, true); } };
$("#b-restart").onclick = async () => { try { await api("/api/restart", {method: "POST"}); toast(t("done")); setTimeout(loadSystem, 3000); } catch (e) { toast(e.message, true); } };
$("#b-lists").onclick = () => sysAct("update_lists");
$("#b-reboot").onclick = () => sysAct("reboot", t("ask_reboot"));
$("#b-off").onclick = () => sysAct("poweroff", t("ask_off"));
$("#b-diag").onclick = async () => {
  $("#diag").innerHTML = `<div><b class="blink">…</b><small>${t("testing")}</small></div>`;
  try {
    const r = await api("/api/diag");
    $("#diag").innerHTML = r.map(d => `<div class="${d.ok ? "ok" : "bad"}"><small>${esc(d.name)}</small><b>${d.ok ? (d.rtt_ms ? d.rtt_ms.toFixed(0) + " ms" : "OK") : "FAIL"}</b><small>${esc(d.target)} · ${esc(d.detail || "")}</small></div>`).join("");
  } catch (e) { $("#diag").textContent = e.message; }
};
$("#b-profsave").onclick = () => { const n = $("#prof-name").value.trim(); if (n) { saveProfile(n); $("#prof-name").value = ""; } };
$("#profiles").onclick = async e => {
  const a = e.target.closest("[data-apply]"), d = e.target.closest("[data-del]");
  if (a) applyProfile(a.dataset.apply);
  if (d && confirm(t("ask_del") + " " + d.dataset.del)) { await post("/api/profiles", {name: d.dataset.del, action: "delete"}).catch(err => toast(err.message, true)); loadProfiles(); }
};
$("#b-backup").onclick = e => { e.preventDefault(); download("/api/backup").catch(err => toast(err.message, true)); };
$("#b-logdl").onclick = e => { e.preventDefault(); download("/api/logs/download").catch(err => toast(err.message, true)); };
$("#restore").onchange = async e => {
  const file = e.target.files[0]; if (!file) return;
  try { const j = JSON.parse(await file.text()); const r = await post("/api/restore", j); toast(r.restart_error || t("restored"), !!r.restart_error); loadSystem(); }
  catch (err) { toast(err.message, true); }
  e.target.value = "";
};
$("#b-wifi").onclick = async () => {
  $("#wifi").innerHTML = `<p class="mut blink">${t("testing")}</p>`;
  try {
    const r = await api("/api/wifi");
    $("#wifi").innerHTML = (r.networks || []).sort((a, b) => b.signal - a.signal).map(n => `<div class="wrow${n.active ? " act" : ""}"><span class="sig">${n.signal}%</span><span style="flex:1">${esc(n.ssid)}</span><small>${esc(n.security || "open")} · ch ${esc(n.channel)}${(r.saved || []).includes(n.ssid) ? " · ✓" : ""}</small></div>`).join("")
      || `<p class="mut">${esc(r.error || t("no_match"))}</p>`;
  } catch (e) { $("#wifi").textContent = e.message; }
};
$("#f-wifi").onsubmit = async e => {
  e.preventDefault(); const f = e.target;
  try { await post("/api/wifi", {ssid: f.ssid.value, password: f.password.value}); toast("Wi-Fi " + f.ssid.value + " OK"); f.reset(); } catch (err) { toast(err.message, true); }
};

// live log stream (fetch keeps the auth header, EventSource could not)
let logAbort = null, logLines = [], logPaused = false, logSrc = "";
function drawLogs() {
  const q = $("#log-q").value.toLowerCase(), el = $("#logs"), atEnd = el.scrollTop + el.clientHeight >= el.scrollHeight - 30;
  const srcs = [...new Set(logLines.map(l => (l.slice(9).match(/^([\w.-]+):/) || [])[1]).filter(Boolean))].sort();
  const chips = ["", ...srcs].map(s => `<button class="${s === logSrc ? "on" : ""}" data-s="${esc(s)}">${esc(s || "ALL")}</button>`).join("");
  if ($("#log-src").innerHTML !== chips) $("#log-src").innerHTML = chips;
  el.innerHTML = logLines.filter(l => (!logSrc || l.slice(9).startsWith(logSrc + ":")) && (!q || l.toLowerCase().includes(q))).slice(-1500).map(l => {
    const c = /\b(E:|error|failed|fail|refused)\b/i.test(l) ? "e" : /\b(W:|warn|timeout|lost)\b/i.test(l) ? "w" : l.slice(9).startsWith("qrv:") ? "q" : "";
    return c ? `<span class="${c}">${esc(l)}</span>` : esc(l);
  }).join("\n");
  if (atEnd) el.scrollTop = el.scrollHeight;
}
$("#log-src").onclick = e => { const b = e.target.closest("button"); if (b) { logSrc = b.dataset.s; drawLogs(); } };
$("#log-q").oninput = drawLogs;
$("#b-logpause").onclick = e => { logPaused = !logPaused; e.currentTarget.classList.toggle("on", logPaused); if (!logPaused) drawLogs(); };
async function logStream(on) {
  if (!on) { logAbort?.abort(); logAbort = null; $("#log-live").classList.remove("on"); return; }
  if (logAbort) return;
  logAbort = new AbortController(); logLines = [];
  try {
    const r = await authed("/api/logs/stream", {signal: logAbort.signal});
    if (!r.ok) throw new Error(await r.text());
    $("#log-live").classList.add("on");
    const rd = r.body.getReader(), dec = new TextDecoder(); let buf = "", pending = 0;
    for (;;) {
      const {value, done} = await rd.read(); if (done) break;
      buf += dec.decode(value, {stream: true});
      let i;
      while ((i = buf.indexOf("\n\n")) >= 0) {
        const ev = buf.slice(0, i); buf = buf.slice(i + 2);
        if (ev.startsWith("data: ")) { logLines.push(ev.slice(6)); if (logLines.length > 3000) logLines.splice(0, 500); }
      }
      if (!logPaused && !pending) pending = requestAnimationFrame(() => { pending = 0; drawLogs(); });
    }
  } catch (e) { if (e.name !== "AbortError") toast(e.message, true); }
  $("#log-live").classList.remove("on"); logAbort = null;
  if (!$("#system").hidden) setTimeout(() => logStream(true), 3000);
}

// ---------- first use ----------
let health = null;
async function checkSetup() {
  health = await fetch("/api/health").then(r => r.json()).catch(() => null);
  if (!health) return;
  const needPw = !health.has_password, needCall = status?.station?.callsign === "N0CALL";
  const b = $("#banner");
  if (needPw || needCall) {
    b.innerHTML = `<span>${esc(needPw ? t("banner_pw") : t("banner_call"))}</span> <button class="key mini go" id="b-wiz"><i></i>${esc(t("setup_now"))}</button>`;
    b.hidden = false; $("#b-wiz").onclick = openWizard;
    if (!sessionStorage.wizSkipped && needCall) openWizard();
  } else b.hidden = true;
}
function openWizard() {
  const d = $("#wizard"), f = $("#f-wiz"), st = status?.station || {};
  f.callsign.value = st.callsign && st.callsign !== "N0CALL" ? st.callsign : "";
  f.dmr_id.value = st.dmr_id || ""; f.freq.value = st.tx_freq ? (st.tx_freq / 1e6).toFixed(4) : "433.0650";
  const pwRow = f.pw.closest("label"); pwRow.hidden = !!health?.has_password; f.pw.required = !health?.has_password;
  d.showModal();
}
$("#wiz-skip").onclick = () => { sessionStorage.wizSkipped = 1; $("#wizard").close(); };
$("#f-wiz").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, msg = $("#wiz-msg");
  msg.textContent = t("applying");
  try {
    if (!health.has_password) {
      await post("/api/password", {Current: "", New: f.pw.value});
      saveAuth(btoa("admin:" + f.pw.value));
    }
    const s = await api("/api/settings");
    s.callsign = f.callsign.value.trim().toUpperCase(); s.dmr_id = +f.dmr_id.value;
    s.rx_freq = s.tx_freq = Math.round(+f.freq.value.replace(",", ".") * 1e6);
    s.language = lang;
    const r = await post("/api/settings", s);
    $("#wizard").close(); toast(r.restart_error || t("saved"), !!r.restart_error);
    await pollStatus(); checkSetup();
  } catch (err) { msg.textContent = err.message; }
};

// ---------- start ----------
QRVMap.init($("#map"), $("#scope"));
applyLang();
pollStatus().then(() => {
  const i = ctlModes().indexOf(localStorage.qrvMode || "DMR"); modeIdx = Math.max(0, i);
  renderLeds(); checkSetup(); $("#l-ch").hidden = true;
});
route(); events(); pollLive(); loadBM(); loadProfiles();
setInterval(pollStatus, 10000);
setInterval(loadBM, 60000);
if ("serviceWorker" in navigator) navigator.serviceWorker.register("sw.js").catch(() => {});

// ---------- alerts and talkgroup plan ----------
async function loadPlan() {
  try {
    const p = await api("/api/plan"), tg = p.telegram;
    $("#tg-st").textContent = tg.configured ? (tg.error ? "⚠ " + tg.error : `${tg.sent} ${t("sent")}`) : "";
    const lines = [];
    if (p.now_tg) lines.push(`${t("sched_now")}: TG ${p.now_tg}`);
    if (p.plan.follow_tg) lines.push(`${t("follow_rf")}: TG ${p.plan.follow_tg}`);
    $("#plan-log").textContent = lines.concat(p.plan.events || []).slice(0, 12).join("\n");
  } catch (e) {}
}
$("#b-tgtest").onclick = async () => {
  const st = $("#tg-st"); st.textContent = t("testing");
  try { await post("/api/notify/test", {}); st.textContent = "✓ " + t("tg_ok"); } catch (e) { st.textContent = "⚠ " + e.message; }
};

// Browser alert: favorites (or every call) raise a notification and a short beep, once per call.
const alerted = new Set();
function favs() { return (localStorage.qrvFavs || "").toUpperCase().split(/[\s,;]+/).filter(Boolean); }
function isFav(call) { const b = (call || "").toUpperCase().split(/[-\/ ]/)[0]; return favs().includes(b); }
function beep() {
  try {
    const ac = new (window.AudioContext || window.webkitAudioContext)(), o = ac.createOscillator(), g = ac.createGain();
    o.frequency.value = 880; g.gain.value = 0.08; o.connect(g); g.connect(ac.destination); o.start();
    o.frequency.setValueAtTime(1320, ac.currentTime + 0.09); o.stop(ac.currentTime + 0.18);
  } catch (e) {}
}
function alertCalls(active) {
  const mode = localStorage.qrvAlert || "off";
  if (mode === "off") return;
  for (const c of active || []) {
    const key = c.mode + c.src_id + c.start;
    if (alerted.has(key) || (mode === "fav" && !isFav(c.callsign))) continue;
    alerted.add(key);
    if (alerted.size > 300) alerted.clear();
    beep();
    const where = [c.city, c.state || c.country].filter(Boolean).join(", ");
    const dst = c.mode === "DMR" ? (c.group ? "TG " + c.dst : "PC " + c.dst) : c.dst;
    if ("Notification" in window && Notification.permission === "granted" && document.hidden)
      new Notification(`${isFav(c.callsign) ? "⭐ " : ""}${c.callsign} ${c.name || ""}`, {body: `${dst} · ${where}`, tag: key, silent: true});
  }
}

async function loadXM() {
  try {
    const x = await api("/api/crossmode"), el = $("#xm-st");
    el.textContent = !x.enabled ? "" : [`BrandMeister ${x.device}: ${x.bm}${x.bm_error ? " (" + x.bm_error + ")" : ""}`,
      `YSFGateway: ${x.ysf_linked ? t("xm_linked") : t("xm_waiting")}`, `C4FM→DMR ${x.c4fm_to_dmr} · DMR→C4FM ${x.dmr_to_c4fm}`, x.last || ""].join("\n");
  } catch (e) {}
}
