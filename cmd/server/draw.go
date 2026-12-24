package main

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/polpoul/xmas26/internal/store"
)

const defaultTotal = 20 // tant qu'aucune photo n'est déposée

// figurines liste les photos (une par figurine), dans l'ordre alphabétique.
// Elles restent sur le serveur : le dépôt est public.
func (a *app) figurines() []string {
	entries, _ := os.ReadDir(a.photos)
	out := []string{}
	for _, e := range entries {
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".jpg", ".jpeg", ".png", ".webp":
			out = append(out, e.Name())
		}
	}
	return out
}

func total(figs []string) int {
	if len(figs) == 0 {
		return defaultTotal
	}
	return len(figs)
}

// primes rend les n premiers nombres premiers à partir de 11 : un par photo, dans l'ordre.
func primes(n int) []int {
	out := []int{}
next:
	for c := 11; len(out) < n; c += 2 {
		for d := 3; d*d <= c; d += 2 {
			if c%d == 0 {
				continue next
			}
		}
		out = append(out, c)
	}
	return out
}

// orgaCode lit le code organisateur, ou le crée au premier démarrage.
func orgaCode(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err == nil && len(strings.TrimSpace(string(raw))) >= 8 {
		return strings.TrimSpace(string(raw)), nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	code := strings.ToLower(rand.Text()[:10])
	return code, os.WriteFile(path, []byte(code+"\n"), 0o600)
}

func (a *app) drawState(w http.ResponseWriter, p store.Person) {
	tickets, err := a.st.Tickets()
	if err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	shown, err := a.st.Revealed()
	if err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	var mine *store.Ticket
	for i := range tickets {
		if tickets[i].PersonID == p.ID {
			mine = &tickets[i]
		}
	}
	writeJSON(w, 200, map[string]any{"revealed": shown, "total": total(a.figurines()), "mine": mine, "tickets": tickets})
}

func (a *app) handleDrawState(w http.ResponseWriter, r *http.Request, p store.Person) {
	a.drawState(w, p)
}

func (a *app) handleDraw(w http.ResponseWriter, r *http.Request, p store.Person) {
	figs := a.figurines()
	a.after(w, p, a.st.Draw(p.ID, figs, primes(total(figs))))
}

func (a *app) handleOffer(w http.ResponseWriter, r *http.Request, p store.Person) {
	var in struct {
		Offered bool `json:"offered"`
	}
	if !decode(w, r, &in) {
		return
	}
	a.after(w, p, a.st.Offer(p.ID, in.Offered))
}

func (a *app) handleSwap(w http.ResponseWriter, r *http.Request, p store.Person) {
	var in struct {
		With     int64  `json:"with"`
		Figurine string `json:"figurine"`
	}
	if !decode(w, r, &in) {
		return
	}
	a.after(w, p, a.st.Swap(p.ID, in.With, in.Figurine))
}

// after répond avec l'état à jour, ou l'erreur métier.
func (a *app) after(w http.ResponseWriter, p store.Person, err error) {
	switch {
	case errors.Is(err, store.ErrFull), errors.Is(err, store.ErrGone):
		fail(w, 409, err.Error())
	case err != nil:
		fail(w, 500, "erreur serveur")
	default:
		a.drawState(w, p)
	}
}

func (a *app) isOrga(code string) bool {
	return subtle.ConstantTimeCompare([]byte(strings.TrimSpace(code)), []byte(a.code)) == 1
}

// handlePhoto ne sert les photos qu'après la révélation, sauf à l'organisateur.
func (a *app) handlePhoto(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	shown, err := a.st.Revealed()
	if err != nil || !(shown || a.isOrga(r.Header.Get("X-Orga-Code"))) || !slices.Contains(a.figurines(), name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, filepath.Join(a.photos, name))
}

func (a *app) handleOrga(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code   string `json:"code"`
		Action string `json:"action"`
		ID     int64  `json:"id"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !a.isOrga(in.Code) {
		fail(w, 403, "code organisateur incorrect")
		return
	}
	var err error
	switch in.Action {
	case "state":
	case "reveal":
		figs := a.figurines()
		err = a.st.Reveal(figs, primes(total(figs)))
	case "hide":
		err = a.st.Hide()
	case "remove":
		err = a.st.DeletePerson(in.ID)
	default:
		fail(w, 400, "action inconnue")
		return
	}
	if errors.Is(err, store.ErrTooFew) {
		fail(w, 409, err.Error())
		return
	}
	var tickets []store.Ticket
	var shown bool
	if err == nil {
		tickets, err = a.st.Tickets()
	}
	if err == nil {
		shown, err = a.st.Revealed()
	}
	if err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	writeJSON(w, 200, map[string]any{"revealed": shown, "tickets": tickets, "photos": len(a.figurines()), "figurines": a.figurines(), "numbers": primes(total(a.figurines()))})
}
