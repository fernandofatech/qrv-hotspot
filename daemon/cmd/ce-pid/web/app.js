"use strict";
const $ = (s, r = document) => r.querySelector(s);
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
let lang = localStorage.lang || (navigator.language || "en").slice(0, 2);
if (!I18N[lang]) lang = "en";
const t = k => (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k;

function applyLang() {
  document.documentElement.lang = lang;
  document.querySelectorAll("[data-t]").forEach(e => e.textContent = t(e.dataset.t));
  document.querySelectorAll("[data-tp]").forEach(e => e.placeholder = t(e.dataset.tp));
}
const sel = $("#lang");
for (const [k, v] of Object.entries(I18N)) sel.add(new Option(v.name, k, false, k === lang));
sel.onchange = () => { lang = sel.value; localStorage.lang = lang; applyLang(); render(); };

// ---- tabs ----
function route() {
  const id = (location.hash || "#live").slice(1);
  document.querySelectorAll(".page").forEach(p => p.hidden = p.id !== id);
  document.querySelectorAll(".tabs a").forEach(a => a.classList.toggle("on", a.getAttribute("href") === "#" + id));
  if (id === "settings") loadSettings();
  if (id === "system") loadSystem();
  if (id === "history") loadHistory();
}
addEventListener("hashchange", route);

// ---- auth: basic auth header kept for the session ----
let auth = sessionStorage.auth || "";
async function api(path, opts = {}) {
  opts.headers = Object.assign({}, opts.headers, auth ? {Authorization: "Basic " + auth} : {});
  let r = await fetch(path, opts);
  if (r.status === 401) {
    const p = prompt(t("login_needed"));
    if (p === null) throw new Error("401");
    auth = btoa("admin:" + p); sessionStorage.auth = auth;
    opts.headers.Authorization = "Basic " + auth;
    r = await fetch(path, opts);
  }
  if (!r.ok) throw new Error((await r.text()) || r.status);
  return r.headers.get("content-type")?.includes("json") ? r.json() : r.text();
}

// ---- live ----
let snap = null, status = null;
const fmtTime = s => new Date(s).toLocaleTimeString([], {hour: "2-digit", minute: "2-digit", second: "2-digit"});
const fmtDur = s => s >= 60 ? `${Math.floor(s / 60)}m${String(Math.round(s % 60)).padStart(2, "0")}` : `${Math.round(s)}s`;
const dst = c => c.mode === "DMR" ? (c.group ? "TG " : "PC ") + c.dst : c.dst;

function row(c) {
  const name = [c.name, c.country].filter(Boolean).join(" · ");
  return `<tr><td>${fmtTime(c.start)}</td><td class="cs"><b>${esc(c.callsign)}</b><small>${esc(name)}</small></td>
  <td>${esc(dst(c))}${c.slot ? ` <small class="muted">TS${c.slot}</small>` : ""}${c.data ? ' <span class="tag">SMS</span>' : ""}</td>
  <td><span class="tag ${c.source === "rf" ? "rf" : "net"}">${c.source === "rf" ? t("rf") : t("net")}</span></td>
  <td>${fmtDur(c.duration)}</td><td>${c.ber ? c.ber.toFixed(1) + "%" : ""}</td></tr>`;
}

function render() {
  if (!snap) return;
  const a = (snap.active || [])[0], box = $("#oncall");
  box.className = "card call " + (a ? (a.source === "rf" ? "rf" : "net") : "idle");
  if (a) {
    $("#call-mode").textContent = a.mode + (a.slot ? " · TS" + a.slot : "");
    $("#call-src").textContent = a.source === "rf" ? t("rf") : t("net");
    $("#call-cs").textContent = a.callsign;
    $("#call-name").textContent = [a.name, a.country].filter(Boolean).join(" · ");
    $("#call-dst").textContent = dst(a);
    $("#call-dur").textContent = fmtDur(a.duration);
    $("#call-ber").textContent = a.ber ? "BER " + a.ber.toFixed(1) + "%" : "";
  } else {
    $("#call-mode").textContent = snap.mode || "—"; $("#call-src").textContent = "";
    $("#call-cs").textContent = t("listening"); $("#call-name").textContent = "";
    $("#call-dst").textContent = $("#call-dur").textContent = $("#call-ber").textContent = "";
  }
  const td = snap.today || {};
  $("#t-calls").textContent = td.calls || 0;
  $("#t-st").textContent = td.stations || 0;
  $("#t-air").textContent = fmtDur(td.airtime_s || 0);
  $("#heard").innerHTML = (snap.heard || []).map(row).join("");
  $("#top").innerHTML = (td.top_dst || []).map(x => `<span>${esc(x.key)} · ${x.n}</span>`).join("");
  $("#pill-mode").textContent = snap.mode || "—";
}

function renderStatus() {
  if (!status) return;
  const st = status.station, n = status.network;
  $("#hdr-call").textContent = st.callsign;
  $("#hdr-sub").textContent = (st.tx_freq / 1e6).toFixed(3) + " MHz · CC" + st.color_code;
  const p = $("#pill-net");
  p.textContent = (n.name || "DMR") + " · " + t(n.state === "ok" ? "connected" : n.state);
  p.className = "pill " + (n.state === "ok" ? "ok" : n.state === "failed" ? "bad" : "warn");
  $("#ver").textContent = "QRV Hotspot " + status.version;
}

async function pollStatus() {
  try { status = await api("/api/status"); snap = snap || status.snapshot; renderStatus(); render(); } catch (e) {}
}

function live() {
  const es = new EventSource("/api/events");
  es.onmessage = e => { snap = JSON.parse(e.data); render(); };
  es.onerror = () => { es.close(); setTimeout(live, 3000); };
}

// ---- history ----
async function loadHistory() {
  const q = $("#h-q").value, d = $("#h-days").value;
  const rows = await api(`/api/history?days=${d}&q=${encodeURIComponent(q)}`);
  $("#h-count").textContent = rows.length + " " + t("results");
  $("#h-rows").innerHTML = rows.slice(0, 500).map(c => row(c).replace(fmtTime(c.start),
    new Date(c.start).toLocaleString([], {day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit"}))).join("");
}
$("#h-go").onclick = loadHistory;
$("#h-q").onkeydown = e => { if (e.key === "Enter") loadHistory(); };

// ---- settings ----
let settings = null, hosts = [];
async function loadSettings() {
  settings = await api("/api/settings");
  if (!hosts.length) {
    hosts = await api("/api/networks");
    $("#netlist").innerHTML = hosts.map(h => `<option value="${esc(h.name)}">`).join("");
  }
  const f = $("#f-set"), s = settings, n = (s.networks || [])[0] || {};
  f.callsign.value = s.callsign; f.dmr_id.value = s.dmr_id || ""; f.location.value = s.location || "";
  f.latitude.value = s.latitude; f.longitude.value = s.longitude;
  f.rx.value = (s.rx_freq / 1e6).toFixed(4); f.tx.value = (s.tx_freq / 1e6).toFixed(4);
  f.color_code.value = s.color_code; f.duplex.value = String(s.duplex); f.cw_id.value = String(s.cw_id);
  f.rx_offset.value = s.modem.rx_offset; f.tx_offset.value = s.modem.tx_offset;
  f.netpick.value = n.name || ""; f.net_address.value = n.address || ""; f.net_port.value = n.port || 62031;
  f.net_password.value = ""; f.net_id.value = n.id || ""; f.net_options.value = n.options || "";
  f.display_type.value = s.display.type; f.display_rotate.value = String(s.display.rotate);
}
$("#f-set").netpick.addEventListener("change", e => {
  const h = hosts.find(x => x.name === e.target.value); if (!h) return;
  const f = $("#f-set"); f.net_address.value = h.address; f.net_port.value = h.port;
  if (h.password) f.net_password.value = h.password;
});
$("#f-set").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, s = structuredClone(settings);
  s.callsign = f.callsign.value.trim().toUpperCase(); s.dmr_id = +f.dmr_id.value || 0;
  s.location = f.location.value; s.latitude = +f.latitude.value; s.longitude = +f.longitude.value;
  s.rx_freq = Math.round(+f.rx.value * 1e6); s.tx_freq = Math.round(+f.tx.value * 1e6);
  s.color_code = +f.color_code.value; s.duplex = f.duplex.value === "true"; s.cw_id = f.cw_id.value === "true";
  s.modem.rx_offset = +f.rx_offset.value; s.modem.tx_offset = +f.tx_offset.value;
  const old = (s.networks || [])[0] || {};
  const name = f.netpick.value.trim() || "DMR";
  s.networks = [{name, kind: (hosts.find(h => h.name === name) || {}).kind || old.kind || "custom",
    address: f.net_address.value.trim(), port: +f.net_port.value || 62031,
    password: f.net_password.value || (old.name === name ? "********" : ""), id: +f.net_id.value || 0,
    options: f.net_options.value.trim(), enabled: true}, ...(s.networks || []).slice(1)];
  s.display.type = f.display_type.value; s.display.rotate = f.display_rotate.value === "true";
  const msg = $("#set-msg"); msg.textContent = "…";
  try {
    const r = await api("/api/settings", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(s)});
    msg.textContent = r.restart_error ? r.restart_error : (r.changed?.length ? t("saved") : t("saved_same"));
    pollStatus();
  } catch (err) { msg.textContent = err.message; }
};
$("#f-pass").onsubmit = async e => {
  e.preventDefault();
  const f = e.target, m = $("#pass-msg");
  try {
    await api("/api/password", {method: "POST", body: JSON.stringify({Current: f.current.value, New: f.new.value})});
    auth = btoa("admin:" + f.new.value); sessionStorage.auth = auth; m.textContent = t("pw_ok"); f.reset();
  } catch (err) { m.textContent = err.message; }
};

// ---- system ----
async function loadSystem() {
  await pollStatus();
  const h = status.host, health = await api("/api/health");
  const up = h.uptime_s > 86400 ? Math.floor(h.uptime_s / 86400) + "d" : Math.floor(h.uptime_s / 3600) + "h";
  const kv = [[t("model"), h.model], [t("ip"), (h.ips || []).join(", ")], [t("temp"), h.temp_c.toFixed(1) + " °C"],
    [t("load"), h.load], [t("mem"), h.mem_available_mb + " MB"], [t("uptime"), up],
    [t("services"), Object.entries(h.units).map(([k, v]) => `${k}: ${v}`).join(" · ")], [t("ids"), health.ids]];
  $("#hostinfo").innerHTML = kv.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join("");
  $("#netdetail").textContent = status.network.detail || t(status.network.state);
  loadLogs();
}
async function loadLogs() { try { $("#logs").textContent = (await api("/api/logs")).join("\n"); } catch (e) {} }
$("#b-logs").onclick = loadLogs;
$("#b-restart").onclick = async () => { try { await api("/api/restart", {method: "POST"}); alert(t("done")); } catch (e) { alert(e.message); } };
$("#b-cw").onclick = async () => { try { await api("/api/command", {method: "POST", body: JSON.stringify({Command: "cw " + status.station.callsign})}); } catch (e) { alert(e.message); } };

applyLang(); route(); pollStatus(); live(); setInterval(pollStatus, 15000);
if ("serviceWorker" in navigator) navigator.serviceWorker.register("sw.js").catch(() => {});
