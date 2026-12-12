"use strict";
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[c]));
let lang = localStorage.lang || (navigator.language || "en").slice(0, 2);
if (!I18N[lang]) lang = "en";
const t = k => (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k;
const MODE_ORDER = ["DMR", "D-Star", "YSF", "P25", "NXDN", "POCSAG", "APRS"];
const mc = m => `--c: var(--${m || "muted"})`;

function applyLang() {
  document.documentElement.lang = lang;
  $$("[data-t]").forEach(e => e.textContent = t(e.dataset.t));
  $$("[data-tp]").forEach(e => e.placeholder = t(e.dataset.tp));
}
const sel = $("#lang");
for (const [k, v] of Object.entries(I18N)) sel.add(new Option(v.name, k, false, k === lang));
sel.onchange = () => { lang = sel.value; localStorage.lang = lang; applyLang(); render(); renderStatus(); if (settings) buildModeCards(); };

function toast(msg, bad) {
  const el = $("#toast"); el.textContent = msg; el.className = "toast" + (bad ? " bad" : ""); el.hidden = false;
  clearTimeout(toast.h); toast.h = setTimeout(() => el.hidden = true, 4500);
}

// ---------- routing ----------
function route() {
  const id = (location.hash || "#live").slice(1);
  $$(".page").forEach(p => p.hidden = p.id !== id);
  $$(".tabs a").forEach(a => a.classList.toggle("on", a.getAttribute("href") === "#" + id));
  if (id === "settings") loadSettings().catch(e => toast(e.message, true));
  if (id === "system") loadSystem().catch(e => toast(e.message, true));
  if (id === "history") loadHistory().catch(() => {});
}
addEventListener("hashchange", route);

// ---------- auth ----------
let auth = sessionStorage.auth || "";
function askPassword() {
  return new Promise(res => {
    const d = $("#login"), f = $("#f-login");
    f.p.value = "";
    d.onclose = () => res(d.returnValue === "ok" ? f.p.value : null);
    d.showModal();
  });
}
async function api(path, opts = {}) {
  opts.headers = Object.assign({}, opts.headers, auth ? {Authorization: "Basic " + auth} : {});
  let r = await fetch(path, opts);
  if (r.status === 401) {
    const p = await askPassword();
    if (p === null) throw new Error(t("login_needed"));
    auth = btoa("admin:" + p); sessionStorage.auth = auth;
    opts.headers.Authorization = "Basic " + auth;
    r = await fetch(path, opts);
    if (r.status === 401) { auth = ""; sessionStorage.removeItem("auth"); throw new Error(t("wrong_pw")); }
  }
  if (!r.ok) throw new Error((await r.text()) || r.status);
  return r.headers.get("content-type")?.includes("json") ? r.json() : r.text();
}
const post = (path, body) => api(path, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});

// ---------- live ----------
let snap = null, status = null;
const fmtTime = s => new Date(s).toLocaleTimeString([], {hour: "2-digit", minute: "2-digit", second: "2-digit"});
const fmtDate = s => new Date(s).toLocaleString([], {day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit"});
const fmtDur = s => s >= 3600 ? `${Math.floor(s / 3600)}h${String(Math.floor(s % 3600 / 60)).padStart(2, "0")}`
  : s >= 60 ? `${Math.floor(s / 60)}m${String(Math.round(s % 60)).padStart(2, "0")}` : `${Math.round(s)}s`;
const dst = c => c.mode === "DMR" ? (c.group ? "TG " : t("private") + " ") + c.dst : c.mode === "P25" || c.mode === "NXDN" ? (c.group ? "TG " : "") + c.dst : c.dst;

function item(c, long) {
  const name = [c.name, c.country].filter(Boolean).join(" · ");
  const res = c.result === "lost" ? `<span class="tag bad">${t("lost")}</span>` : c.result === "rejected" ? `<span class="tag bad">${t("rejected")}</span>` : "";
  return `<div class="item">
    <div class="tm">${long ? fmtDate(c.start) : fmtTime(c.start)}</div>
    <div class="who"><b>${esc(c.callsign || c.src_id)}</b><small>${esc(name)}</small></div>
    <div class="dst">${esc(dst(c))}${c.slot ? `<small>TS${c.slot}</small>` : ""}</div>
    <div class="meta"><span class="tag m" style="${mc(c.mode)}">${esc(c.mode)}</span>
      ${c.source === "rf" ? `<span class="tag rf">${t("rf")}</span>` : ""}${c.data ? `<span class="tag">${c.mode === "POCSAG" ? "PAGE" : "SMS"}</span>` : ""}${res}
      ${c.data ? "" : `<span class="tag">${fmtDur(c.duration)}${c.ber ? " · " + c.ber.toFixed(1) + "%" : ""}</span>`}</div>
  </div>`;
}

function render() {
  if (!snap) return;
  const a = (snap.active || [])[0], box = $("#oncall");
  box.className = "hero " + (a ? "" : "idle");
  box.style.cssText = a ? mc(a.mode) : "";
  if (a) {
    $("#call-mode").textContent = a.mode + (a.slot ? " · TS" + a.slot : "");
    $("#call-src").textContent = a.source === "rf" ? t("from_radio") : t("from_net");
    $("#call-cs").textContent = a.callsign || a.src_id;
    $("#call-name").textContent = [a.name, a.country].filter(Boolean).join(" · ");
    $("#call-dst").textContent = dst(a) || "—";
    $("#call-dur").textContent = fmtDur(a.duration);
    $("#call-ber").textContent = a.ber ? a.ber.toFixed(1) + "%" : "—";
  } else {
    $("#call-mode").textContent = snap.mode && !["idle", "unknown", "lockout", "error"].includes(snap.mode) ? snap.mode : t("standby");
    $("#call-src").textContent = snap.modem_ok === false ? t("modem_down") : "";
    $("#call-cs").textContent = t("listening");
    const last = (snap.heard || [])[0];
    $("#call-name").textContent = last ? `${t("last")}: ${last.callsign || last.src_id} · ${fmtTime(last.start)}` : "";
    $("#call-dst").textContent = $("#call-dur").textContent = $("#call-ber").textContent = "—";
  }
  const td = snap.today || {};
  $("#t-calls").textContent = td.calls || 0;
  $("#t-st").textContent = td.stations || 0;
  $("#t-air").textContent = fmtDur(td.airtime_s || 0);
  $("#t-rf").textContent = td.rf_calls || 0;
  const heard = snap.heard || [];
  $("#heard").innerHTML = heard.map(c => item(c)).join("");
  $("#heard-empty").hidden = heard.length > 0;
  $("#top").innerHTML = (td.top_dst || []).slice(0, 5).map(x => `<span>${esc(x.key)} · ${x.n}</span>`).join("");
  renderModes();
}

function renderModes() {
  if (!status?.modes) return;
  const activeMode = (snap?.active || [])[0]?.mode;
  $("#modes").innerHTML = status.modes.map(m => {
    let cls = "off", st = t("disabled");
    if (m.enabled) {
      const unitOk = m.unit === "active";
      if (!unitOk) { cls = "bad"; st = t("gw_down"); }
      else if (m.link === "ok") { cls = "ok"; st = m.target || t("connected"); }
      else if (m.link === "failed") { cls = "bad"; st = t("failed"); }
      else if (m.link === "idle") { cls = "warn"; st = t("not_linked"); }
      else { cls = "warn"; st = m.mode === "POCSAG" || m.mode === "APRS" ? (m.target || t("running")) : t("connecting"); if (m.mode === "POCSAG" || m.mode === "APRS") cls = "ok"; }
    }
    if (m.mode === activeMode) cls += " active";
    return `<a class="mode ${cls}" style="${mc(m.mode)}" href="#settings" data-m="${esc(m.mode)}" title="${esc(m.detail || "")}">
      <div class="mn"><span class="dot"></span>${esc(m.mode)}</div><div class="st">${esc(st)}</div></a>`;
  }).join("");
  $$("#modes a").forEach(a => a.onclick = () => { openMode = a.dataset.m; });
}

function renderStatus() {
  if (!status) return;
  const st = status.station;
  $("#hdr-call").textContent = st.callsign;
  $("#hdr-sub").textContent = (st.tx_freq / 1e6).toFixed(4) + " MHz" + (st.duplex ? " · duplex" : "");
  $("#ver").textContent = "QRV Hotspot " + status.version;
  document.title = st.callsign + " · QRV";
  renderModes();
}

async function pollStatus() {
  try { status = await api("/api/status"); if (!snap) snap = status.snapshot; renderStatus(); render(); } catch (e) {}
}
function live() {
  const es = new EventSource("/api/events");
  es.onmessage = e => { snap = JSON.parse(e.data); render(); };
  es.onerror = () => { es.close(); setTimeout(live, 3000); };
}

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
// A text input with a dropdown fed by fetchFn(q) -> [{id, name, country}]. onPick(ref) fills the value.
function picker(input, fetchFn, onPick) {
  const wrap = document.createElement("div"); wrap.className = "pick";
  input.replaceWith(wrap); wrap.append(input);
  const box = document.createElement("div"); box.className = "opts"; box.hidden = true; wrap.append(box);
  let items = [], idx = -1, timer;
  const show = async () => {
    items = await fetchFn(input.value.trim()).catch(() => []);
    idx = -1;
    box.innerHTML = items.slice(0, 80).map((r, i) => `<div data-i="${i}"><b>${esc(r.id)}</b><span>${esc(r.name !== r.id ? r.name : r.desc || "")}</span><small>${esc(r.country || "")}</small></div>`).join("")
      || `<div class="muted">${t("no_match")}</div>`;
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
    </div><p class="hint">${t("dmr_hint")}</p>`},
  {m: "D-Star", body: () => `
    <div class="grid">
      <label><span>${t("module")}</span><select name="ds_module"><option>A</option><option>B</option><option>C</option><option>D</option></select></label>
      <label class="wide"><span>${t("reflector_start")}</span><input name="ds_reflector" placeholder="REF001 C · XLX307 B · DCS002 S"></label>
      <label><span>ircDDB</span><select name="ds_ircddb"><option value="true">${t("on")}</option><option value="false">${t("off")}</option></select></label>
    </div><p class="hint">${t("dstar_hint")}</p>`},
  {m: "YSF", body: () => `
    <div class="grid">
      <label class="wide"><span>${t("reflector_start")}</span><input name="ysf_startup" placeholder="Brazil · FCS00490"></label>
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
    return `<div class="card mcard ${on ? "" : "off"} ${on && (openMode === c.m || !openMode) ? "" : "closed"}" style="${mc(c.m)}" data-m="${c.m}">
      <div class="mh"><div><h3>${c.m}</h3><p>${t("desc_" + c.m)}</p></div>
        <label class="sw" onclick="event.stopPropagation()"><input type="checkbox" name="en_${c.m}" ${on ? "checked" : ""}><i></i></label></div>
      <div class="mb">${c.body()}</div></div>`;
  }).join("");
  $$(".mcard").forEach(card => {
    $(".mh", card).onclick = () => card.classList.toggle("closed");
    $(".sw input", card).onchange = e => { card.classList.toggle("off", !e.target.checked); card.classList.toggle("closed", !e.target.checked); };
  });
  const n = (s.networks || []).find(x => x.enabled) || (s.networks || [])[0] || {}, m = s.modes;
  f.netpick.value = n.name || ""; f.net_address.value = n.address || ""; f.net_port.value = n.port || 62031;
  f.net_password.value = ""; f.net_id.value = n.id || ""; f.net_options.value = n.options || ""; f.color_code.value = s.color_code;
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
  f.latitude.value = s.latitude; f.longitude.value = s.longitude;
  f.rx.value = (s.rx_freq / 1e6).toFixed(4); f.tx.value = (s.tx_freq / 1e6).toFixed(4);
  f.duplex.value = String(s.duplex); f.cw_id.value = String(s.cw_id);
  f.rx_offset.value = s.modem.rx_offset; f.tx_offset.value = s.modem.tx_offset;
  f.display_type.value = s.display.type; f.display_rotate.value = String(s.display.rotate);
  buildModeCards();
  openMode = "";
}

$("#f-set").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, s = structuredClone(settings), m = s.modes;
  s.callsign = f.callsign.value.trim().toUpperCase(); s.dmr_id = +f.dmr_id.value || 0;
  s.location = f.location.value; s.latitude = +f.latitude.value || 0; s.longitude = +f.longitude.value || 0;
  s.rx_freq = Math.round(+f.rx.value * 1e6); s.tx_freq = Math.round(+f.tx.value * 1e6);
  s.duplex = f.duplex.value === "true"; s.cw_id = f.cw_id.value === "true";
  s.modem.rx_offset = +f.rx_offset.value || 0; s.modem.tx_offset = +f.tx_offset.value || 0;
  s.display.type = f.display_type.value; s.display.rotate = f.display_rotate.value === "true";
  // DMR
  s.dmr = f["en_DMR"].checked; s.color_code = +f.color_code.value || 1;
  const old = (s.networks || []).find(x => x.enabled) || (s.networks || [])[0] || {};
  const name = f.netpick.value.trim() || old.name || "DMR";
  const net = {name, kind: (hosts.find(h => h.name === name) || {}).kind || old.kind || "custom",
    address: f.net_address.value.trim(), port: +f.net_port.value || 62031,
    password: f.net_password.value || (old.name === name ? "********" : ""), id: +f.net_id.value || 0,
    options: f.net_options.value.trim(), enabled: true};
  s.networks = [net, ...(s.networks || []).filter(x => x.name !== name).map(x => ({...x, enabled: false}))];
  // other modes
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
    setTimeout(pollStatus, 2500);
  } catch (err) { msg.textContent = ""; toast(err.message, true); }
  btn.disabled = false;
};

$("#f-pass").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, m = $("#pass-msg");
  try {
    await post("/api/password", {Current: f.current.value, New: f.new.value});
    auth = btoa("admin:" + f.new.value); sessionStorage.auth = auth; m.textContent = t("pw_ok"); f.reset(); checkSetup();
  } catch (err) { m.textContent = err.message; }
};

// ---------- system ----------
let logLines = [];
async function loadSystem() {
  await pollStatus();
  const h = status.host, health = await api("/api/health");
  const up = h.uptime_s > 86400 ? Math.floor(h.uptime_s / 86400) + "d " + Math.floor(h.uptime_s % 86400 / 3600) + "h" : Math.floor(h.uptime_s / 3600) + "h" + Math.floor(h.uptime_s % 3600 / 60) + "m";
  const kv = [[t("model"), h.model], [t("hostname"), h.hostname], [t("ip"), (h.ips || []).join(", ")],
    [t("temp"), h.temp_c ? h.temp_c.toFixed(1) + " °C" : "—"], [t("load"), h.load], [t("mem"), h.mem_available_mb + " MB"],
    [t("uptime"), up], [t("ids"), (health.ids || 0).toLocaleString()]];
  $("#hostinfo").innerHTML = kv.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join("");
  $("#services").innerHTML = Object.entries(h.units || {}).map(([k, v]) =>
    `<div class="${esc(v)}"><i></i>${esc(k.replace(/^ce-/, ""))}<small style="margin-left:auto">${esc(v)}</small></div>`).join("");
  loadLogs();
}
function drawLogs() {
  const q = $("#log-q").value.toLowerCase();
  const el = $("#logs"), atEnd = el.scrollTop + el.clientHeight >= el.scrollHeight - 20;
  el.textContent = logLines.filter(l => !q || l.toLowerCase().includes(q)).join("\n");
  if (atEnd) el.scrollTop = el.scrollHeight;
}
async function loadLogs() { try { logLines = await api("/api/logs"); drawLogs(); } catch (e) {} }
$("#log-q").oninput = drawLogs;
$("#b-logs").onclick = loadLogs;
$("#b-restart").onclick = async () => { try { await api("/api/restart", {method: "POST"}); toast(t("done")); setTimeout(loadSystem, 3000); } catch (e) { toast(e.message, true); } };
$("#b-cw").onclick = async () => { try { await post("/api/command", {Command: "cw " + status.station.callsign}); toast(t("done")); } catch (e) { toast(e.message, true); } };

// ---------- first use ----------
let health = null;
async function checkSetup() {
  health = await fetch("/api/health").then(r => r.json()).catch(() => null);
  if (!health) return;
  const needPw = !health.has_password, needCall = status?.station?.callsign === "N0CALL";
  const b = $("#banner");
  if (needPw || needCall) {
    b.innerHTML = `${esc(needPw ? t("banner_pw") : t("banner_call"))} <button class="btn" id="b-wiz">${esc(t("setup_now"))}</button>`;
    b.hidden = false; $("#b-wiz").onclick = openWizard;
    if (!sessionStorage.wizSkipped) openWizard();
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
      auth = btoa("admin:" + f.pw.value); sessionStorage.auth = auth;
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

applyLang(); route(); live();
pollStatus().then(checkSetup);
setInterval(pollStatus, 10000);
setInterval(() => { if (!$("#system").hidden) loadLogs(); }, 5000);
if ("serviceWorker" in navigator) navigator.serviceWorker.register("sw.js").catch(() => {});
