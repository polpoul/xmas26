"use strict";
const $app = document.getElementById("app");
let FP = "", state = null, me = null, pending = null;

const esc = s => String(s).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));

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

let toastTimer;
function toast(msg) {
  const t = document.getElementById("toast");
  t.textContent = msg; t.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove("show"), 2200);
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
  let html = `<div class="id-wrap">`;
  if (pending) {
    html += `<div class="notice rise"><h2>Attendez…</h2>
      <p>Une personne s'appelle déjà <b>${esc(pending.name)}</b>. Vous n'êtes pas en train de vous tromper, ou de faire une farce&nbsp;?</p>
      <div class="actions"><button class="btn primary" id="yes">C'est bien moi (autre appareil)</button>
      <button class="btn ghost" id="no">Non, je me corrige</button></div></div>`;
  } else {
    if (cand.length) {
      html += `<div class="card rise"><h2>On se connaît ?</h2><p class="muted">Cet appareil vous rappelle quelqu'un.</p><div class="pick">`;
      for (const c of cand) html += `<button class="btn" data-pick="${c.id}">Oui, je suis ${esc(c.name)}</button>`;
      html += `</div></div>`;
    }
    html += `<div class="card rise"><h2>${cand.length ? "Ou quelqu'un d'autre" : "Qui êtes-vous ?"}</h2>
      <p class="muted">Pas de compte à créer : dites-nous simplement qui vous êtes.</p>
      ${nameFields("first", "last", "prev", "", "")}
      <div class="actions"><button class="btn primary" id="go">Continuer</button></div></div>`;
  }
  $app.innerHTML = html + `</div>`;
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

// Page une fois connecté : le service se construit ici.
function renderMain() {
  $app.innerHTML = `<div class="card"><h2>Bonjour ${esc(me.name)}</h2>
    <p class="muted">Vous êtes reconnu sur cet appareil.</p>
    <div class="actions"><button class="btn" id="forget" type="button">Ce n'est pas moi</button></div></div>`;
  $app.querySelector("#forget").onclick = async () => {
    try { await api("POST", "/api/forget"); me = null; localStorage.removeItem("person"); await load(); }
    catch (e) { toast(e.message); }
  };
}

(async () => {
  try { FP = await computeFP(); await load(); }
  catch (e) { $app.innerHTML = `<div class="card"><h2>Impossible de charger la page</h2><p>${esc(e.message)}</p></div>`; }
})();
