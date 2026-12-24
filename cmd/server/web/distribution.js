"use strict";
const $code = document.getElementById("code"), $board = document.getElementById("board");
let code = "", timer;

async function load() {
  try {
    const r = await fetch("api/orga", {method: "POST", headers: {"Content-Type": "application/json"},
      body: JSON.stringify({code, action: "state"})});
    const d = await r.json();
    if (!r.ok) throw new Error(d.error || "Erreur");
    render(d);
    document.getElementById("gate").hidden = true;
    clearTimeout(timer);
    timer = setTimeout(load, 4000);
  } catch (e) { toast(e.message); }
}

function render(d) {
  // avant la révélation, le numéro désigne la figurine ; après, les échanges comptent
  const owner = new Map(d.tickets.map(t => [d.revealed ? t.figurine : d.figurines[d.numbers.indexOf(t.number)], t]));
  const held = t => `<p class="holder"><strong>${esc(t.name)}</strong></p>`;
  const cards = d.figurines.map((f, i) => {
    const t = owner.get(f);
    return `<article class="fig"><img src="figurines/${encodeURIComponent(f)}" alt="">
      <h3>${esc(figName(f))}</h3>${numberTag(d.numbers[i])}${t ? held(t) : ""}</article>`;
  }).join("");
  $board.innerHTML = `<div class="panel narrow">${ico("info")}<p>${d.figurines.length} figurine(s), ${d.tickets.length} numéro(s) tiré(s).
    ${d.revealed ? (d.closed ? "Les échanges sont clos : distribution définitive." : "Échanges compris, mais encore ouverts : cette liste peut changer.") : "Les noms s'inscrivent au fil du tirage."}</p></div>
    <div class="actions narrow"><a class="btn" href="orga.html">Retour à l'organisation</a></div>
    <h2 class="section">Les figurines</h2><div class="figs">${cards}</div>`;
}

const enter = () => { code = $code.value; load(); };
document.getElementById("enter").onclick = enter;
$code.onkeydown = e => { if (e.key === "Enter") enter(); };
