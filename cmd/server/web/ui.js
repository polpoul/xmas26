"use strict";
// Composants « Veillée », partagés par l'application et design.html.
const esc = s => String(s).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const ICONS = {
  star: '<path d="M12 3l2.4 5.6 6.1.5-4.6 4 1.4 5.9L12 15.8 6.7 19l1.4-5.9-4.6-4 6.1-.5z"/>',
  gift: '<path d="M4 11h16v9H4zM3 7h18v4H3zM12 7v13M12 7C9 7 7 6 7 4.5S10 3 12 7c2-4 5-4 5-2.5S15 7 12 7"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
  alert: '<path d="M12 4l9 16H3zM12 10v4M12 17h.01"/>',
  x: '<path d="M6 6l12 12M18 6L6 18"/>',
};
const ico = n => `<svg class="ico" viewBox="0 0 24 24" aria-hidden="true">${ICONS[n]}</svg>`;
const initials = n => n.split(" ").map(w => w[0] || "").join("").slice(0, 2).toUpperCase();
const avatar = (n, cls = "") => `<span class="avatar ${cls}" aria-hidden="true">${esc(initials(n))}</span>`;
const PAPERS = ["", "green", "ivory"];
const present = (i = 0) => `<span class="present ${PAPERS[i % 3]}" aria-hidden="true"><i class="box"></i><i class="lid"></i>
  <svg class="bow" viewBox="0 0 72 34"><path d="M36 28C24 6 6 2 8 16s18 14 28 12C46 30 62 30 64 16S48 6 36 28z"/></svg></span>`;
const branch = '<path d="M0 16Q55 16 108 13M8 15.8l8.5 -8.5M8 15.8l8.5 6.8M14 15.7l8.2 -8.2M14 15.7l8.2 6.6M20 15.6l7.8 -7.8M20 15.6l7.8 6.2M26 15.5l7.4 -7.4M26 15.5l7.4 5.9M32 15.4l7.1 -7.1M32 15.4l7.1 5.7M38 15.2l6.7 -6.7M38 15.2l6.7 5.4M44 15.1l6.4 -6.4M44 15.1l6.4 5.1M50 15.0l6.0 -6.0M50 15.0l6.0 4.8M56 14.9l5.6 -5.6M56 14.9l5.6 4.5M62 14.8l5.3 -5.3M62 14.8l5.3 4.2M68 14.6l4.9 -4.9M68 14.6l4.9 3.9M74 14.5l4.6 -4.6M74 14.5l4.6 3.7M80 14.4l4.2 -4.2M80 14.4l4.2 3.4M86 14.3l3.8 -3.8M86 14.3l3.8 3.0M92 14.2l3.5 -3.5M92 14.2l3.5 2.8M98 14.0l3.1 -3.1M98 14.0l3.1 2.5"/>';
const divider = `<div class="divider" aria-hidden="true"><svg viewBox="0 0 260 28">${branch}<g transform="translate(260) scale(-1 1)">${branch}</g>
  <path d="M130 4l2.7 6.8 7.3.5-5.6 4.700 1.800 7-6.200-3.900-6.200 3.900 1.800-7-5.600-4.700 7.300-.5z"/></svg></div>`;
const progress = (done, total) => `<div class="progress"><p>${done} numéro${done > 1 ? "s" : ""} tiré${done > 1 ? "s" : ""} sur ${total}</p>
  <div class="progress-track" role="progressbar" aria-valuemin="0" aria-valuemax="${total}" aria-valuenow="${done}">
  <div class="progress-fill" style="transform:scaleX(${total ? done / total : 0})"></div></div></div>`;
// « Le renne.jpg » → « Le renne ». RENAMED corrige un nom affiché sans renommer la photo :
// l'ordre des fichiers fixe le numéro de chaque figurine.
const RENAMED = {"Ourson lilas": "Panda lilas"};
const baseName = f => f.replace(/\.[^.]+$/, "").replace(/[_]+/g, " ");
const figName = f => RENAMED[baseName(f)] || baseName(f);
const photo = f => `<img src="figurines/${encodeURIComponent(f)}" alt="${esc(figName(f))}">`;
// Carte figurine : photo, nom, détenteur et action éventuelle.
const figCard = (t, action = "") => `<article class="fig">${photo(t.figurine)}
  <h3>${esc(figName(t.figurine))}</h3><p>${esc(t.name)}</p>${action}</article>`;
const numberTag = n => `<span class="tag"><span class="sr">Numéro </span>${n}</span>`;

let toastTimer;
function toast(msg) {
  const t = document.getElementById("toast");
  t.textContent = msg; t.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove("show"), 2800);
}

function sparkles(stage) {
  for (let i = 0; i < 16; i++) {
    const a = i / 16 * Math.PI * 2, r = 70 + (i % 3) * 30, el = document.createElement("i");
    el.className = "spark";
    el.style.setProperty("--x", `${Math.cos(a) * r}px`);
    el.style.setProperty("--y", `${Math.sin(a) * r}px`);
    el.style.animationDelay = `${120 + (i % 4) * 60}ms`;
    stage.append(el);
  }
}

function confetti(box) {
  const colors = ["#D8B66A", "#F1DDAA", "#A7473D", "#F8F3E9", "#2c6b50"];
  for (let i = 0; i < 90; i++) {
    const el = document.createElement("i");
    el.className = "confetti";
    el.style.left = `${Math.random() * 100}vw`;
    el.style.background = colors[i % colors.length];
    el.style.setProperty("--drift", `${Math.random() * 160 - 80}px`);
    el.style.setProperty("--spin", `${Math.random() * 1080 - 540}deg`);
    el.style.animationDuration = `${1.8 + Math.random() * 1.6}s`;
    el.style.animationDelay = `${Math.random() * .7}s`;
    el.onanimationend = () => el.remove();
    box.append(el);
  }
}

// Modale du tirage : le paquet s'agite, puis le numéro en jaillit.
function drawScene() {
  const d = document.getElementById("reveal");
  d.innerHTML = `<button class="close" type="button" aria-label="Fermer">${ico("x")}</button>
    <div class="stage loading">${present(0)}</div>
    <div class="after" aria-live="polite"><h2>Le paquet s'agite…</h2></div>`;
  d.querySelector(".close").onclick = () => d.close();
  d.onclick = e => { if (e.target === d) d.close(); };
  d.showModal();
  return {
    close: () => d.close(),
    open(number) {
      const stage = d.querySelector(".stage");
      stage.className = "stage open";
      sparkles(stage);
      setTimeout(() => sparkles(stage), 450);
      confetti(d);
      d.querySelector(".after").innerHTML = `<div class="burst">${numberTag(number)}<h2>C'est votre numéro !</h2>
        <button class="btn primary" type="button">Continuer</button></div>`;
      d.querySelector(".burst .btn").onclick = () => d.close();
    },
  };
}

// Modale de révélation : emballé → ouverture → figurine.
function revealGift(ticket, onOpen) {
  const d = document.getElementById("reveal");
  d.innerHTML = `<button class="close" type="button" aria-label="Fermer">${ico("x")}</button>
    <div class="stage waiting"><button type="button" class="present-btn" aria-label="Ouvrir le paquet">${present(ticket.number)}</button></div>
    <div class="after" aria-live="polite"><h2>Le numéro ${ticket.number} cache…</h2><p class="muted">Touchez le paquet.</p></div>`;
  d.querySelector(".close").onclick = () => d.close();
  d.onclick = e => { if (e.target === d) d.close(); };
  d.showModal();
  const btn = d.querySelector(".present-btn");
  btn.onclick = () => {
    const stage = d.querySelector(".stage");
    btn.disabled = true;
    stage.className = "stage open";
    sparkles(stage);
    confetti(d);
    d.querySelector(".after").innerHTML = `<div class="reveal">${photo(ticket.figurine)}<h2>${esc(figName(ticket.figurine))}</h2></div>`;
    if (onOpen) onOpen();
  };
}
