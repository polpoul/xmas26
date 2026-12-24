"use strict";
const $code = document.getElementById("code"), $board = document.getElementById("board");

async function orga(action, id) {
  try {
    const r = await fetch("api/orga", {method: "POST", headers: {"Content-Type": "application/json"},
      body: JSON.stringify({code: $code.value, action, id})});
    const d = await r.json();
    if (!r.ok) throw new Error(d.error || "Erreur");
    draw(d);
    document.getElementById("gate").hidden = true;
    $code.blur();
    scrollTo(0, 0);
  } catch (e) {
    const box = document.getElementById("error");
    if (document.getElementById("gate").hidden) return toast(e.message);
    box.innerHTML = `${ico("alert")}<p>${esc(e.message)}</p>`;
    box.hidden = false;
  }
}

function draw(d) {
  $board.innerHTML = `<div class="actions"><a class="btn" href="distribution.html">Figurines et distribution</a></div><div class="panel">${ico("info")}<p>${d.tickets.length} numéro(s) tiré(s), ${d.photos} photo(s) sur le serveur.
    ${d.revealed ? (d.closed ? "Les figurines sont révélées, les échanges sont clos." : "Les figurines sont révélées, les échanges sont ouverts.") : "Les figurines sont encore cachées."}</p></div>
    <div class="actions">${d.revealed ? `<button class="btn primary" id="closing" type="button">${d.closed ? "Rouvrir les échanges" : "Clore les échanges"}</button>` : ""}<button class="btn ${d.revealed ? "" : "primary"}" id="toggle" type="button">${d.revealed ? "Annuler la révélation" : "Révéler les figurines"}</button></div>
    <ul class="roll">${d.tickets.map(t => `<li>${numberTag(t.number)}<span>${esc(t.name)}</span>
      <button class="btn small" type="button" data-remove="${t.id}">Retirer</button></li>`).join("")}</ul>`;
  document.getElementById("toggle").onclick = () => {
    const msg = d.revealed ? "Annuler la révélation ? Tous les échanges seront perdus." : "Révéler les figurines à tout le monde ?";
    if (confirm(msg)) orga(d.revealed ? "hide" : "reveal");
  };
  const closing = document.getElementById("closing");
  if (closing) closing.onclick = () => {
    if (d.closed || confirm("Clore les échanges ? Plus personne ne pourra demander ni échanger. Vous pourrez les rouvrir.")) orga(d.closed ? "reopen" : "close");
  };
  $board.querySelectorAll("[data-remove]").forEach(b => b.onclick = () => {
    if (confirm("Retirer cette inscription et libérer son numéro ?")) orga("remove", +b.dataset.remove);
  });
}
document.getElementById("enter").onclick = () => orga("state");
$code.onkeydown = e => { if (e.key === "Enter") orga("state"); };
