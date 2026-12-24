"use strict";
// La ronde des figurines de la page d'accueil : les photos tournent, droites, sans numéro.
// Un seul élément, réinséré à chaque rendu pour que la rotation ne reparte pas de zéro.
const wheel = document.createElement("div");
wheel.className = "wheel";
wheel.setAttribute("aria-hidden", "true");

async function startWheel() {
  const figs = await fetch("api/figurines").then(r => r.json()).catch(() => []);
  if (!figs.length) return;
  wheel.innerHTML = figs.map(f => `<img class="orbit" src="figurines/${encodeURIComponent(f)}" alt="">`).join("")
    + `<figure><img alt=""><figcaption></figcaption></figure>`;
  const items = [...wheel.querySelectorAll(".orbit")], big = wheel.querySelector("figure img"), name = wheel.querySelector("figcaption");
  const step = 2 * Math.PI / figs.length, still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let top = -1;
  const frame = ms => {
    const turn = still ? 0 : ms / 72000 * 2 * Math.PI; // un tour en 72 s
    items.forEach((el, i) => {
      el.style.left = `${50 + 43 * Math.sin(i * step + turn)}%`;
      el.style.top = `${50 - 43 * Math.cos(i * step + turn)}%`;
    });
    const k = (figs.length - Math.round(turn / step) % figs.length) % figs.length; // celle qui passe en haut
    if (k !== top) {
      items[top]?.classList.remove("top");
      items[k].classList.add("top");
      big.src = items[k].src;
      name.textContent = figName(figs[k]);
      top = k;
    }
    if (!still) requestAnimationFrame(frame);
  };
  frame(0);
}
startWheel();
