"use strict";
// Le fil des échanges : chaque échange conclu devient une petite conversation.
// {o} : figurine proposée par le demandeur, {v} : figurine voulue. Réplique choisie selon l'échange.
const CHATS = [
  ["{v} me fait de l'œil depuis tout à l'heure. Contre {o} ?", "Allez, tope là !"],
  ["J'ai rêvé de {v} cette nuit. Je te laisse {o}.", "On ne contrarie pas un rêve. Marché conclu !"],
  ["{o} s'ennuie chez moi. {v} viendrait à sa place ?", "Ça tombe bien, les valises sont prêtes."],
  ["Je t'échange {o} contre {v}, et je reprends de la bûche.", "D'accord, mais la bûche, on partage."],
  ["Mon frigo réclame {v}. Il est très têtu.", "Le mien dit oui à {o}. Affaire réglée !"],
  ["Psst… {o} contre {v}, ni vu ni connu ?", "Raté, tout le monde nous lit. Mais c'est oui !"],
  ["Tu dirais quoi de {o} ? Regarde cette bouille.", "J'ai craqué. {v} est à toi."],
  ["Le Père Noël s'est trompé de paquet : {v}, c'était pour moi.", "Et {o} pour moi, évidemment. On corrige ça !"],
];
const FEED_SHORT = 3;
let feedAll = false;

const feedKey = () => `feed-${me.id}-${draw.round}`;
const feedSeen = () => Number(localStorage.getItem(feedKey())) || 0;

function chat(s, fresh) {
  const say = t => esc(t).replace(/ ([?!:])/g, "&nbsp;$1")
    .replace("{o}", `<b>${esc(figName(s.offered))}</b>`).replace("{v}", `<b>${esc(figName(s.wanted))}</b>`);
  const [ask, answer] = CHATS[s.id % CHATS.length];
  const bubble = (side, id, name, fig, text) => `<div class="say ${side}">${photo(fig)}
    <div class="bubble"><span class="who">${id === me.id ? "Vous" : esc(name)}</span><p>${say(text)}</p>
    <span class="dots" aria-hidden="true"><i></i><i></i><i></i></span></div></div>`;
  const time = new Date(s.at).toLocaleTimeString("fr-FR", {hour: "2-digit", minute: "2-digit"});
  return `<li class="chat ${fresh ? "fresh" : ""}" data-swap="${s.id}">
    ${bubble("ask", s.askerId, s.asker, s.offered, ask)}${bubble("answer", s.ownerId, s.owner, s.wanted, answer)}
    <time datetime="${esc(s.at)}">Échangé à ${time}</time></li>`;
}

function feedHtml(d) {
  const list = feedAll ? d.swaps : d.swaps.slice(0, FEED_SHORT), seen = feedSeen();
  return `<section class="feed"><h2 class="section">Le fil des échanges</h2>` + (list.length
    ? `<ul>${list.map(s => chat(s, s.id > seen)).join("")}</ul>` + (d.swaps.length > FEED_SHORT
      ? `<div class="more"><button class="btn small" id="feed-more" type="button">${feedAll ? "Réduire le fil" : `Voir les ${d.swaps.length} échanges`}</button></div>` : "")
    : `<p class="hint">${d.closed ? "Aucun échange cette année : tout le monde était comblé." : "Pas encore d'échange. Qui osera se lancer ?"}</p>`) + `</section>`;
}

// Un nouvel échange se joue une fois, quand il arrive à l'écran.
const feedWatch = new IntersectionObserver(entries => entries.forEach(e => {
  if (!e.isIntersecting) return;
  feedWatch.unobserve(e.target);
  e.target.classList.add("play");
  localStorage.setItem(feedKey(), Math.max(feedSeen(), Number(e.target.dataset.swap)));
}), {threshold: .4});

function bindFeed(root, redraw) {
  feedWatch.disconnect();
  root.querySelectorAll(".chat.fresh").forEach(el => feedWatch.observe(el));
  const more = root.querySelector("#feed-more");
  if (more) more.onclick = () => { feedAll = !feedAll; redraw(); };
}

// Annonce les échanges des autres survenus depuis le dernier état.
function announceSwaps(old, d) {
  if (!old || old.round !== d.round) return;
  const last = old.swaps[0]?.id || 0;
  const s = d.swaps.find(x => x.id > last && x.askerId !== me.id && x.ownerId !== me.id);
  if (s) toast(`${s.asker} et ${s.owner} viennent d'échanger !`);
}
