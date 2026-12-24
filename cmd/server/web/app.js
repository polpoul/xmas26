"use strict";
const $app = document.getElementById("app");
let FP = "", state = null, me = null, pending = null, draw = null, shownState = "";

// ---------- noms : « Prénom N » (identique au serveur) ----------
const capWords = s => s.toLowerCase().replace(/(^|[\s\-'’])(\p{L})/gu, (m, a, b) => a + b.toUpperCase());
function stdName(first, last) {
  first = first.trim().replace(/\s+/g, " "); const m = last.match(/\p{L}/u);
  return first && m ? capWords(first) + " " + m[0].toUpperCase() : "";
}
function nameFields(idF, idL, idP, f, l) {
  return `<div class="row"><div><label for="${idF}">Prénom</label><input id="${idF}" maxlength="40" autocomplete="off" value="${esc(f)}"></div>
    <div><label for="${idL}">Nom</label><input id="${idL}" maxlength="40" autocomplete="off" value="${esc(l)}"></div></div>
    <p class="preview">Affiché : <b class="me ${stdName(f, l) ? "" : "ghosted"}" id="${idP}">${esc(stdName(f, l)) || "Prénom N"}</b></p>`;
}
function bindPreview(idF, idL, idP) {
  const f = $app.querySelector("#" + idF), l = $app.querySelector("#" + idL), p = $app.querySelector("#" + idP);
  const upd = () => { const v = stdName(f.value, l.value); p.textContent = v || "Prénom N"; p.classList.toggle("ghosted", !v); };
  f.oninput = l.oninput = upd;
}

// ---------- empreinte (signaux navigateur, hachés) ----------
async function sha256(str) {
  if (crypto.subtle) {
    const buf = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(str));
    return [...new Uint8Array(buf)].map(b => b.toString(16).padStart(2, "0")).join("");
  }
  let h = 5381; for (const c of str) h = ((h << 5) + h + c.charCodeAt(0)) | 0;
  return "weak" + (h >>> 0).toString(16).padStart(12, "0");
}
function canvasSig() {
  try {
    const c = document.createElement("canvas"); c.width = 220; c.height = 40;
    const x = c.getContext("2d");
    x.textBaseline = "top"; x.font = "16px Arial"; x.fillStyle = "#f60"; x.fillRect(10, 5, 80, 25);
    x.fillStyle = "#069"; x.fillText("Noël 🎄 é", 4, 8);
    return c.toDataURL();
  } catch { return ""; }
}
async function computeFP() {
  const n = navigator, s = screen;
  const sig = [n.userAgent, n.language, (n.languages || []).join(","), n.platform, n.hardwareConcurrency,
    n.maxTouchPoints, s.width, s.height, s.colorDepth, devicePixelRatio,
    Intl.DateTimeFormat().resolvedOptions().timeZone, canvasSig()].join("|");
  return sha256(sig);
}

// ---------- API ----------
async function api(method, path, body) {
  const h = {"X-Fingerprint": FP, "Content-Type": "application/json"};
  if (me) h["X-Person"] = me.id;
  const r = await fetch(path, {method, headers: h, body: body ? JSON.stringify(body) : undefined});
  const data = await r.json().catch(() => ({}));
  if (!r.ok) {
    if (r.status === 401) { me = null; localStorage.removeItem("person"); }
    throw new Error(data.error || "Erreur");
  }
  return data;
}

async function load() {
  state = await api("GET", "/api/state");
  const saved = Number(localStorage.getItem("person"));
  me = state.candidates.find(p => p.id === saved) || null;
  render();
}

function render() {
  if (!me) return renderIdentity();
  renderMain();
}

function renderIdentity() {
  const cand = state.candidates;
  document.getElementById("user").innerHTML = "";
  let html = `<div class="narrow"><div class="hero"><h1>Joyeux <em>Noël</em></h1>${divider}
    <p>Un tirage au sort vous attend sous le sapin. Dites-nous d'abord qui vous êtes.</p></div><div id="wheel"></div>`;
  if (pending) {
    html += `<div class="card"><h2>Attendez…</h2>
      <p>Une personne s'appelle déjà <b>${esc(pending.name)}</b>. Vous n'êtes pas en train de vous tromper, ou de faire une farce&nbsp;?</p>
      <div class="actions"><button class="btn primary" id="yes">C'est bien moi (autre appareil)</button>
      <button class="btn" id="no">Non, je me corrige</button></div></div>`;
  } else {
    if (cand.length) {
      html += `<div class="card"><h2>On se connaît ?</h2><p class="muted">Cet appareil vous rappelle quelqu'un.</p><div class="pick">`;
      for (const c of cand) html += `<button class="btn primary" data-pick="${c.id}">Oui, je suis ${esc(c.name)}</button>`;
      html += `</div></div>`;
    }
    html += `<div class="card"><h2>${cand.length ? "Ou quelqu'un d'autre" : "Qui êtes-vous ?"}</h2>
      ${nameFields("first", "last", "prev", "", "")}
      <div class="actions"><button class="btn primary" id="go">Entrer dans la veillée</button></div></div>`;
  }
  $app.innerHTML = html + `</div>`;
  $app.querySelector("#wheel").replaceWith(wheel);
  $app.querySelectorAll("[data-pick]").forEach(b => b.onclick = () => identify({name: cand.find(c => c.id == b.dataset.pick).name}, false));
  const go = $app.querySelector("#go");
  if (go) {
    bindPreview("first", "last", "prev");
    go.onclick = () => {
      const f = $app.querySelector("#first").value, l = $app.querySelector("#last").value;
      if (!stdName(f, l)) return toast("Indiquez votre prénom et votre nom");
      identify({first: f, last: l}, false);
    };
    $app.querySelector("#last").onkeydown = e => { if (e.key === "Enter") go.click(); };
  }
  if (pending) {
    $app.querySelector("#yes").onclick = () => identify({name: pending.name}, true);
    $app.querySelector("#no").onclick = () => { pending = null; render(); };
  }
}

async function identify(who, confirm) {
  try {
    const r = await api("POST", "/api/identify", {...who, confirm});
    if (r.status === "claimed") { pending = {name: r.name}; return render(); }
    pending = null; localStorage.setItem("person", r.person.id);
    await load();
  } catch (e) { toast(e.message); }
}

// Page une fois connecté : tirage, révélation, bourse d'échange.
async function renderMain() {
  document.getElementById("user").innerHTML = `${avatar(me.name)}<span class="nav-name">${esc(me.name)}</span>
    <button class="btn small" id="forget" type="button">Ce n'est pas moi</button>`;
  document.getElementById("forget").onclick = async () => {
    try { await api("POST", "/api/forget"); me = null; localStorage.removeItem("person"); await load(); }
    catch (e) { toast(e.message); }
  };
  shownState = "";
  try { show(await api("GET", "/api/draw")); }
  catch (e) {
    if (!me) return load();
    $app.innerHTML = `<div class="narrow"><div class="panel alert">${ico("alert")}<p>Le tirage n'a pas pu être chargé : ${esc(e.message)}. Rechargez la page.</p></div></div>`;
  }
}

// La suite du jeu, expliquée une fois le numéro tiré.
const stepReveal = `<section><h2>La révélation</h2><p>Quand l'organisateur la déclenche, un paquet apparaît ici. Touchez-le pour découvrir la figurine de votre numéro.</p></section>`;
const stepSwap = `<section><h2>Les échanges</h2><p>Une autre figurine vous plaît ? Touchez « J'aimerais bien », pour autant de figurines que vous voulez. La personne qui l'a décide : si elle accepte, vous échangez. Vos autres demandes restent valables, avec votre nouvelle figurine.</p></section>`;

// une nouvelle révélation change « round » : le paquet est à rouvrir
const openedKey = () => `opened-${me.id}-${draw.round}`;

// Réponses reçues à mes demandes, jusqu'à ce qu'elles soient lues.
const noticeText = n => n.kind === "accepted"
  ? `<b>${esc(n.other)}</b> a accepté : «&nbsp;${esc(figName(n.figurine))}&nbsp;» est à vous. Vos autres demandes restent valables avec cette figurine : retirez celles qui ne vous intéressent plus.`
  : `<b>${esc(n.other)}</b> préfère garder «&nbsp;${esc(figName(n.figurine))}&nbsp;».`;
const noticesHtml = list => list.length ? `<div class="notices narrow" role="status">${list.map(n =>
  `<div class="panel">${ico(n.kind === "accepted" ? "gift" : "info")}<p>${noticeText(n)}</p></div>`).join("")}
  <button class="btn small" id="seen" type="button">Compris</button></div>` : "";

// Quand une demande passe en tête, les cartes glissent vers leur nouvelle place.
function othersPlaces() {
  const grid = $app.querySelector(".others"), places = new Map();
  if (!grid) return places;
  const o = grid.getBoundingClientRect();
  grid.querySelectorAll("[data-wish]").forEach(b => {
    const r = b.closest(".fig").getBoundingClientRect();
    places.set(b.dataset.wish, [r.left - o.left, r.top - o.top]);
  });
  return places;
}
function slideOthers(before) {
  othersPlaces().forEach(([x, y], id) => {
    const was = before.get(id);
    if (!was || (was[0] === x && was[1] === y)) return;
    $app.querySelector(`[data-wish="${id}"]`).closest(".fig").animate(
      [{transform: `translate(${was[0] - x}px,${was[1] - y}px)`}, {transform: "none"}], {duration: 500, easing: "cubic-bezier(.16,1,.3,1)"});
  });
}

// Un demandeur a échangé entre-temps : sa proposition n'est plus la même.
function offerChanged(old, d) {
  for (const id of d.requests) {
    const was = old?.requests.includes(id) && old.tickets.find(t => t.id === id), t = d.tickets.find(t => t.id === id);
    if (was && t && was.figurine !== t.figurine) toast(`${t.name} vous propose maintenant « ${figName(t.figurine)} »`);
  }
}

function show(d) {
  if (d.mine && d.mine.figurine === draw?.mine?.figurine) offerChanged(draw, d);
  draw = d;
  const next = JSON.stringify(d);
  if (next === shownState) return;
  shownState = next;
  const mine = d.mine, first = esc(me.name.split(" ")[0]);
  const opened = mine && mine.figurine && localStorage.getItem(openedKey()) === "1";
  let h = `<div class="hero"><h1>Pour <em>${first}</em></h1>`;
  if (!mine) {
    h += `<p>Tentez votre chance : un numéro vous attend. La figurine qu'il cache sera dévoilée plus tard.</p>
      <div class="draw"><button class="present-btn" id="gift" type="button" aria-label="Toucher le paquet pour tirer mon numéro">${present(0)}</button>
      <button class="btn primary" id="draw" type="button">Tirer mon numéro</button></div></div>`;
  } else if (!d.revealed) {
    h += `<p>Votre numéro est tiré. Patience, la révélation approche !</p>${numberTag(mine.number)}</div>
      <div class="steps">${stepReveal}${stepSwap}</div>`;
  } else if (!opened) {
    h += `<p>C'est l'heure : découvrez la figurine du numéro ${mine.number}.</p>
      <div class="draw">${present(mine.number)}<button class="btn primary" id="open" type="button">Ouvrir mon paquet</button></div></div>${d.closed ? "" : `<div class="steps">${stepSwap}</div>`}${d.swaps.length ? feedHtml(d) : ""}`;
  } else {
    h += `${divider}</div>${noticesHtml(d.notices)}<div class="narrow mine">${figCard(mine, `<p class="back">Numéro au dos ${numberTag(mine.number)}</p>`)}</div>`;
  }
  if (!d.revealed) {
    h += `<div id="wheel"></div><div class="narrow">${progress(d.tickets.length, d.total)}<ul class="roll">${d.tickets.map(t =>
      `<li>${avatar(t.name)}<span>${esc(t.name)}</span></li>`).join("")}</ul></div>`;
  } else if (opened && d.closed) {
    h += `<div class="panel narrow closed">${ico("info")}<p>Les échanges sont clos : cette figurine est la vôtre.</p></div>${feedHtml(d)}`;
  } else if (opened) {
    // mes demandes en tête, le reste dans l'ordre des numéros
    const asked = t => d.wishes.includes(t.figurine) ? 0 : 1;
    const others = d.tickets.filter(t => t.id !== mine.id).sort((a, b) => asked(a) - asked(b));
    const asking = others.filter(t => d.requests.includes(t.id));
    h += `<h2 class="section">Ils aimeraient votre figurine</h2>` + (asking.length
      ? `<p class="hint">Voici ce que chacun vous propose en échange.</p><div class="figs">${asking.map(t => figCard(t, `<button class="btn primary small" type="button" data-accept="${t.id}">Échanger</button>
          <button class="btn small" type="button" data-decline="${t.id}">Non merci</button>`)).join("")}</div>`
      : `<div class="panel narrow">${ico("info")}<p>Personne ne vous l'a demandée pour l'instant.</p></div>`);
    h += feedHtml(d);
    if (others.length) h += `<h2 class="section">Les figurines des autres</h2><p class="hint">Cochez toutes celles que vous aimeriez bien avoir. Si vous échangez, vos autres demandes proposeront votre nouvelle figurine.</p>
      <div class="figs others">${others.map(t => {
        const on = d.wishes.includes(t.figurine);
        return figCard(t, `<button class="btn small ${on ? "primary" : ""}" type="button" aria-pressed="${on}" data-wish="${t.id}">${on ? "✓ Envie notée" : "J'aimerais bien"}</button>`);
      }).join("")}</div>`;
  }
  const before = othersPlaces();
  $app.innerHTML = h;
  slideOthers(before);
  $app.querySelector("#wheel")?.replaceWith(wheel);
  bindFeed($app, () => { shownState = ""; show(draw); });

  const on = (sel, fn) => $app.querySelectorAll(sel).forEach(b => b.onclick = () => fn(b));
  const send = async (method, path, body) => {
    try { show(await api(method, path, body)); }
    catch (e) { toast(e.message); shownState = ""; refresh(); }
  };
  on("#draw, #gift", async () => {
    const stage = drawScene();
    try {
      // le paquet s'agite au moins 1,4 s avant de s'ouvrir
      const [next] = await Promise.all([api("POST", "/api/draw"), new Promise(r => setTimeout(r, 1400))]);
      stage.open(next.mine.number);
      show(next);
    } catch (e) { stage.close(); toast(e.message); shownState = ""; refresh(); }
  });
  on("#open", () => revealGift(mine, () => { localStorage.setItem(openedKey(), "1"); shownState = ""; show(draw); }));
  const by = id => d.tickets.find(x => x.id === Number(id));
  on("[data-wish]", b => {
    const t = by(b.dataset.wish);
    send("PUT", "/api/wish", {figurine: t.figurine, wanted: !d.wishes.includes(t.figurine)});
  });
  on("[data-accept]", b => {
    const t = by(b.dataset.accept);
    if (!confirm(`Donner « ${figName(mine.figurine)} » à ${t.name} et recevoir « ${figName(t.figurine)} » ?`)) return;
    send("POST", "/api/swap", {with: t.id, mine: mine.figurine, theirs: t.figurine});
  });
  on("#seen", () => send("POST", "/api/seen", {upTo: Math.max(...d.notices.map(n => n.id))}));
  on("[data-decline]", b => send("POST", "/api/decline", {with: by(b.dataset.decline).id}));
}

// Suit la révélation et les échanges des autres sans recharger la page.
async function refresh() {
  if (!me || !draw || document.hidden || document.getElementById("reveal").open) return;
  try { show(await api("GET", "/api/draw")); } catch {}
}
setInterval(refresh, 4000);
document.addEventListener("visibilitychange", refresh);

(async () => {
  try { FP = await computeFP(); await load(); }
  catch (e) { $app.innerHTML = `<div class="card narrow"><h2>Impossible de charger la page</h2><p>${esc(e.message)}</p></div>`; }
})();
