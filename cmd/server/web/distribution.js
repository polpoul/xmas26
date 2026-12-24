"use strict";
const $code = document.getElementById("code"), $board = document.getElementById("board");
const urls = new Map(); // photo déjà chargée → URL locale
let code = "", timer;

// Avant la révélation, les photos ne sont servies qu'avec le code organisateur.
async function src(f) {
  if (!urls.has(f)) {
    const r = await fetch(`figurines/${encodeURIComponent(f)}`, {headers: {"X-Orga-Code": code}});
    if (!r.ok) throw new Error("Photo introuvable : " + figName(f));
    urls.set(f, URL.createObjectURL(await r.blob()));
  }
  return urls.get(f);
}

async function load() {
  try {
    const r = await fetch("api/orga", {method: "POST", headers: {"Content-Type": "application/json"},
      body: JSON.stringify({code, action: "state"})});
    const d = await r.json();
    if (!r.ok) throw new Error(d.error || "Erreur");
    await Promise.all(d.figurines.map(src));
    render(d);
    document.getElementById("gate").hidden = true;
    clearTimeout(timer);
    timer = setTimeout(load, 15000);
  } catch (e) { toast(e.message); }
}

function render(d) {
  const owner = new Map(d.tickets.filter(t => t.figurine).map(t => [t.figurine, t]));
  const held = t => `<p>${esc(t.name)}</p>${t.offered ? "<p>Proposée à l'échange</p>" : ""}`;
  const cards = d.figurines.map((f, i) => {
    const t = owner.get(f);
    return `<article class="fig ${t && t.offered ? "offered" : ""}"><img src="${urls.get(f)}" alt="">
      <h3>${esc(figName(f))}</h3>${numberTag(d.numbers[i])}${t ? held(t) : d.revealed ? "<p>Libre</p>" : ""}</article>`;
  }).join("");
  const numbers = d.revealed || !d.tickets.length ? "" : `<h2 class="section">Numéros tirés</h2>
    <ul class="roll narrow">${d.tickets.map(t => `<li>${numberTag(t.number)}<span>${esc(t.name)}</span></li>`).join("")}</ul>`;
  $board.innerHTML = `<div class="panel narrow">${ico("info")}<p>${d.figurines.length} figurine(s), ${d.tickets.length} numéro(s) tiré(s).
    ${d.revealed ? "La distribution est à jour, échanges compris." : "Chaque figurine a son numéro ; les noms s'y inscriront à la révélation."}</p></div>
    <div class="actions narrow"><a class="btn" href="orga.html">Retour à l'organisation</a></div>
    ${numbers}<h2 class="section">Les figurines</h2><div class="figs">${cards}</div>`;
}

const enter = () => { code = $code.value; load(); };
document.getElementById("enter").onclick = enter;
$code.onkeydown = e => { if (e.key === "Enter") enter(); };
