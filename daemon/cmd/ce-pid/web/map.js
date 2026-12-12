// Live world map: who is talking, where from, an arc to the hotspot and a packet running along it.
// Ported from the ESP32 CE firmware /live page (same author) and extended with the Maidenhead grid.
// The map is drawn once; a call only moves the camera (viewBox animation) and swaps a few attributes.
"use strict";
const QRVMap = (() => {
  const NS = "http://www.w3.org/2000/svg", W = window.WORLD_MAP, S = W.s;
  const calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let svg, host, land, landP, hl, hlP, seenG, gridF, gridS, gridL, arcGlow, arcLine, pkt, meM, callerM, distT, labelT;
  let cur = [-900, -420, 1800, 710], from = null, to = null, t0 = 0, raf = 0;
  let me = null, lastKey = "", lastBox = null, HD = null, lit = "";

  const el = (tag, attrs, parent) => {
    const e = document.createElementNS(NS, tag);
    for (const k in attrs) e.setAttribute(k, attrs[k]);
    if (parent) parent.appendChild(e);
    return e;
  };
  const xy = (lat, lon) => [lon * S, -lat * S];

  function grid() {
    // fields: 20° x 10°, letters AA..RR; squares: 2° x 1°, digits 00..99 (shown when zoomed in)
    let f = "", s = "";
    for (let lo = -180; lo <= 180; lo += 20) f += `M${lo * S} ${-90 * S}V${90 * S}`;
    for (let la = -90; la <= 90; la += 10) f += `M${-180 * S} ${-la * S}H${180 * S}`;
    for (let lo = -180; lo <= 180; lo += 2) if (lo % 20) s += `M${lo * S} ${-90 * S}V${90 * S}`;
    for (let la = -90; la <= 90; la += 1) if (la % 10) s += `M${-180 * S} ${-la * S}H${180 * S}`;
    el("path", {d: f}, gridF);
    el("path", {d: s}, gridS);
    for (let A = 0; A < 18; A++) for (let B = 0; B < 18; B++) {
      const t = el("text", {x: (A * 20 - 180 + 10) * S, y: -(B * 10 - 90 + 5) * S, "text-anchor": "middle", "dominant-baseline": "central"}, gridL);
      t.textContent = String.fromCharCode(65 + A) + String.fromCharCode(65 + B);
    }
  }

  function countryBox(iso, x) {
    const d = W.c[iso]; if (!d) return null;
    const polys = [], re = /M(-?\d+) ?(-?\d+)l([^z]*)z/g; let m, big = 0, box = null;
    while ((m = re.exec(d))) {
      let px = +m[1], py = +m[2], a = 0; const n = m[3].match(/-?\d+/g) || [], b = [px, py, px, py];
      for (let i = 0; i + 1 < n.length; i += 2) {
        const nx = px + +n[i], ny = py + +n[i + 1];
        a += px * ny - nx * py; px = nx; py = ny;
        b[0] = Math.min(b[0], px); b[1] = Math.min(b[1], py); b[2] = Math.max(b[2], px); b[3] = Math.max(b[3], py);
      }
      a = Math.abs(a) / 2; big = Math.max(big, a); polys.push([a, b]);
    }
    for (const [a, b] of polys) {
      if (a < big * 0.2) continue;
      const k = Math.round((x - (b[0] + b[2]) / 2) / 1800) * 1800;
      box = box ? [Math.min(box[0], b[0] + k), Math.min(box[1], b[1]), Math.max(box[2], b[2] + k), Math.max(box[3], b[3])]
        : [b[0] + k, b[1], b[2] + k, b[3]];
    }
    return box;
  }

  function light(iso) {
    lit = iso || "";
    const hd = HD && iso && HD.c[iso], d = hd || (iso && W.c[iso]);
    if (!d) { hl.classList.remove("on"); return; }
    hlP.setAttribute("d", d);
    if (hd) hlP.setAttribute("transform", `scale(${1 / HD.f})`); else hlP.removeAttribute("transform");
    hl.classList.remove("on"); void hl.getBoundingClientRect(); hl.classList.add("on");
  }

  // Sharper Natural Earth 50m outlines, served by the hotspot itself; the embedded 110m map stays if it fails.
  function loadHd() {
    if (!window.DecompressionStream) return;
    fetch("worldmap_hd.json.gz").then(r => { if (!r.ok) throw r.status; return r.arrayBuffer(); }).then(buf => {
      const b = new Uint8Array(buf);
      if (b[0] !== 0x1f || b[1] !== 0x8b) return JSON.parse(new TextDecoder().decode(b));
      return new Response(new Blob([buf]).stream().pipeThrough(new DecompressionStream("gzip"))).json();
    }).then(h => {
      if (!h || !h.c || !h.f) return;
      let a = ""; for (const k in h.c) a += h.c[k];
      HD = h; landP.setAttribute("d", a); landP.setAttribute("transform", `scale(${1 / h.f})`);
      if (lit) light(lit);
    }).catch(() => {});
  }

  function marker(id) {
    const m = el("g", {id, style: "display:none"}, svg);
    return {g: m, parts: [el("circle", {class: "ring"}, m), el("circle", {class: "ring b"}, m), el("circle", {class: "dot"}, m)]};
  }

  // ---------- camera ----------
  function size() { const r = svg.getBoundingClientRect(); return [r.width || 800, r.height || 400]; }
  function fit(box) {
    const [w, h] = size(), bw = Math.max((box[2] - box[0]) * 1.25, 46 * S), bh = Math.max((box[3] - box[1]) * 1.35, 24 * S);
    const k = Math.min(w / bw, h / bh), cx = (box[0] + box[2]) / 2, cy = (box[1] + box[3]) / 2;
    return [cx - w / 2 / k, cy - h / 2 / k, w / k, h / k];
  }
  function world() { // the inhabited band, 80N..58S, filling the panel; longitudes crop around our station
    const [w0, h0] = size(), a = Math.max(.3, w0 / Math.max(1, h0)), top = -80 * S, bot = 58 * S;
    let h = bot - top, w = h * a;
    if (w > 360 * S) { w = 360 * S; h = w / a; }
    const cx = me ? me.lon * S : -200, cy = (top + bot) / 2 + (me && h < bot - top ? Math.max(-1, Math.min(1, -me.lat / 40)) * (bot - top - h) / 2 : 0);
    return [cx - w / 2, cy - h / 2, w, h];
  }
  function goTo(vb) {
    if (!vb.every(isFinite)) return;
    from = cur.slice(); to = vb; t0 = performance.now();
    if (calm) { cur = to; apply(); return; }
    if (!raf) raf = requestAnimationFrame(step);
  }
  function step(now) {
    const k = Math.min(1, (now - t0) / 1300), e = k < .5 ? 4 * k * k * k : 1 - Math.pow(-2 * k + 2, 3) / 2;
    for (let i = 0; i < 4; i++) cur[i] = from[i] + (to[i] - from[i]) * e;
    apply();
    raf = k < 1 ? requestAnimationFrame(step) : 0;
  }
  function apply() {
    svg.setAttribute("viewBox", cur.join(" "));
    const r = cur[2] / 240;
    for (const p of meM.parts) p.setAttribute("r", r);
    callerM.parts[0].setAttribute("r", r); callerM.parts[1].setAttribute("r", r); callerM.parts[2].setAttribute("r", r * 1.15);
    pkt.setAttribute("r", arcLine.getAttribute("d") ? r * .8 : 0);
    arcLine.style.strokeWidth = r * .38; arcGlow.style.strokeWidth = r * 1.6;
    distT.style.fontSize = r * 3 + "px"; distT.setAttribute("dy", -r * 1.8);
    labelT.style.fontSize = r * 2.6 + "px"; labelT.setAttribute("dy", -r * 2);
    gridL.style.fontSize = cur[2] / 70 + "px";
    host.classList.toggle("zoomed", cur[2] < 420);
    host.classList.toggle("far", cur[2] > 1100);
    for (const d of seenG.childNodes) d.setAttribute("r", r * .55);
  }

  function arcPoints(a, b) {
    const R = Math.PI / 180, p1 = [a.lat * R, a.lon * R], p2 = [b.lat * R, b.lon * R];
    const d = 2 * Math.asin(Math.sqrt(Math.sin((p2[0] - p1[0]) / 2) ** 2 + Math.cos(p1[0]) * Math.cos(p2[0]) * Math.sin((p2[1] - p1[1]) / 2) ** 2));
    const pts = []; let prev = null;
    for (let i = 0; i <= 48; i++) {
      const f = i / 48; let lat, lon;
      if (d < 1e-4) { lat = a.lat; lon = a.lon; } else {
        const A = Math.sin((1 - f) * d) / Math.sin(d), B = Math.sin(f * d) / Math.sin(d);
        const x = A * Math.cos(p1[0]) * Math.cos(p1[1]) + B * Math.cos(p2[0]) * Math.cos(p2[1]);
        const y = A * Math.cos(p1[0]) * Math.sin(p1[1]) + B * Math.cos(p2[0]) * Math.sin(p2[1]);
        const z = A * Math.sin(p1[0]) + B * Math.sin(p2[0]);
        lat = Math.atan2(z, Math.sqrt(x * x + y * y)) / R; lon = Math.atan2(y, x) / R;
      }
      if (prev !== null) { while (lon - prev > 180) lon -= 360; while (prev - lon > 180) lon += 360; }
      prev = lon; pts.push(xy(lat, lon));
    }
    return pts;
  }
  const km = (a, b) => {
    const R = Math.PI / 180, x = Math.sin((b.lat - a.lat) * R / 2), y = Math.sin((b.lon - a.lon) * R / 2);
    return 12742 * Math.asin(Math.sqrt(x * x + Math.cos(a.lat * R) * Math.cos(b.lat * R) * y * y));
  };
  const kmTxt = d => "~" + (d >= 100 ? Math.round(d / 100) * 100 : Math.round(d)).toLocaleString() + " km";
  function placeAt(m, c) {
    if (!c) { m.g.style.display = "none"; return; }
    m.g.style.display = "";
    for (const p of m.parts) { p.setAttribute("cx", c[0]); p.setAttribute("cy", c[1]); }
  }

  function clearCall() {
    arcGlow.removeAttribute("d"); arcLine.removeAttribute("d"); pkt.style.display = "none";
    distT.style.display = "none"; labelT.style.display = "none";
    placeAt(callerM, null); placeAt(meM, me ? xy(me.lat, me.lon) : null);
  }

  function showCall(c) {
    const key = c.id + "/" + c.tg + "/" + c.mode;
    if (key === lastKey) return;
    lastKey = key; host.classList.add("oncall"); host.classList.toggle("rf", !!c.rf);
    const p = c.lat != null ? {lat: c.lat, lon: c.lon} : null;
    light(c.rf ? "" : c.iso);
    let pts = null;
    if (p && me && !c.rf) {
      pts = arcPoints(p, me);
      const dd = "M" + pts.map(v => v[0].toFixed(1) + " " + v[1].toFixed(1)).join("L");
      arcGlow.setAttribute("d", dd); arcLine.setAttribute("d", dd);
      placeAt(callerM, pts[0]); placeAt(meM, pts[pts.length - 1]);
      const d0 = km(p, me), mid = pts[24];
      if (d0 >= 50) { distT.textContent = kmTxt(d0); distT.setAttribute("x", mid[0]); distT.setAttribute("y", mid[1]); distT.style.display = ""; }
      else distT.style.display = "none";
      labelT.textContent = c.callsign || c.id; labelT.setAttribute("x", pts[0][0]); labelT.setAttribute("y", pts[0][1]); labelT.style.display = "";
      const len = arcLine.getTotalLength();
      arcLine.style.transition = "none"; arcLine.style.strokeDasharray = len; arcLine.style.strokeDashoffset = len;
      void arcLine.getBoundingClientRect(); arcLine.style.transition = ""; arcLine.style.strokeDashoffset = 0;
      const xs = pts.map(v => v[0]), ys = pts.map(v => v[1]);
      lastBox = [Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)];
      pkt.style.display = "";
    } else {
      clearCall();
      const at = c.rf ? me : p;
      if (at) { placeAt(callerM, xy(at.lat, at.lon)); labelT.textContent = c.callsign || c.id; labelT.setAttribute("x", at.lon * S); labelT.setAttribute("y", -at.lat * S); labelT.style.display = ""; }
      lastBox = at ? [at.lon * S - 14 * S, -at.lat * S - 8 * S, at.lon * S + 14 * S, -at.lat * S + 8 * S] : null;
    }
    const cb = p && !c.rf && countryBox(c.iso, pts ? pts[0][0] : p.lon * S);
    if (cb && lastBox) lastBox = [Math.min(lastBox[0], cb[0]), Math.min(lastBox[1], cb[1]), Math.max(lastBox[2], cb[2]), Math.max(lastBox[3], cb[3])];
    goTo(lastBox ? fit(lastBox) : world());
  }

  function showIdle() {
    if (!lastKey) return;
    lastKey = ""; lastBox = null; host.classList.remove("oncall", "rf");
    clearCall(); light(""); goTo(world());
  }

  function seen(heard) {
    const have = {};
    while (seenG.firstChild) seenG.removeChild(seenG.firstChild);
    (heard || []).forEach((x, k) => {
      if (x.lat == null || x.rf || have[x.lat + "," + x.lon]) return;
      have[x.lat + "," + x.lon] = 1; const c = xy(x.lat, x.lon);
      const d = el("circle", {class: "seen", cx: c[0], cy: c[1], r: cur[2] / 440, style: `opacity:${Math.max(.15, .8 - k * .05)}`}, seenG);
      el("title", {}, d).textContent = x.callsign;
    });
  }

  return {
    init(svgEl, hostEl) {
      svg = svgEl; host = hostEl;
      land = el("g", {}, svg);
      gridS = el("g", {class: "grid-s"}, land);
      gridF = el("g", {class: "grid-f"}, land);
      let all = ""; for (const iso in W.c) all += W.c[iso];
      landP = el("path", {id: "land", d: all}, land);
      el("use", {href: "#land", x: -1800}, land); el("use", {href: "#land", x: 1800}, land);
      hl = el("g", {id: "hl"}, land); hlP = el("path", {id: "hlp"}, hl);
      el("use", {href: "#hlp", x: -1800}, hl); el("use", {href: "#hlp", x: 1800}, hl);
      gridL = el("g", {class: "grid-l"}, land);
      grid();
      seenG = el("g", {}, svg);
      arcGlow = el("path", {id: "arcGlow", class: "arc"}, svg);
      arcLine = el("path", {id: "arcLine", class: "arc"}, svg);
      pkt = el("circle", {id: "pkt", r: 0}, svg);
      const mo = el("animateMotion", {dur: "1.6s", repeatCount: "indefinite", rotate: "auto"}, pkt);
      el("mpath", {href: "#arcLine"}, mo);
      meM = marker("me"); callerM = marker("caller");
      distT = el("text", {id: "distT", "text-anchor": "middle", style: "display:none"}, svg);
      labelT = el("text", {id: "labelT", "text-anchor": "middle", style: "display:none"}, svg);
      new ResizeObserver(() => goTo(lastBox ? fit(lastBox) : world())).observe(svg);
      goTo(world());
      setTimeout(loadHd, 800);
    },
    update(d) {
      const m = d.me ? {lat: d.me.lat, lon: d.me.lon} : null;
      if (JSON.stringify(m) !== JSON.stringify(me)) { const first = !me; me = m; if (!lastKey) placeAt(meM, me ? xy(me.lat, me.lon) : null); if (first && !lastKey) goTo(world()); }
      if (d.active && d.current) showCall(d.current); else showIdle();
      seen(d.heard);
    },
    refit() { goTo(lastBox ? fit(lastBox) : world()); },
    watch() { let tm = 0; new ResizeObserver(() => { clearTimeout(tm); tm = setTimeout(() => goTo(lastBox ? fit(lastBox) : world()), 150); }).observe(svg); },
  };
})();
