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
	"golang.org/x/text/unicode/norm"
)

const defaultTotal = 20 // tant qu'aucune photo n'est déposée

// figurines liste les photos (une par figurine), dans l'ordre alphabétique.
// Elles restent hors du dépôt, qui est public.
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

// fixed : les numéros inscrits au dos des figurines. Ils ne changent plus, quelles que
// soient les photos ajoutées ou retirées. La clé est le nom du fichier sans extension.
var fixed = map[string]int{
	"Caméléon vert": 11, "Chat caramel": 13, "Chat lilas": 17, "Chouette dorée": 19,
	"Chouette noire": 23, "Dragon lilas": 29, "Dragon rouge": 31, "Dragon turquoise": 37,
	"Hérisson caramel": 41, "Hérisson vert": 43, "Lapin lilas": 47,
	"Ourson lilas": 53, // affiché « Panda lilas »
	"Panda gris": 59, "Panda noir et blanc": 61, "Panda roux": 67,
	"Raton caramel": 71, "Raton gris": 73, "Âne gris": 79,
}

// numbers rend le numéro de chaque photo, dans le même ordre. Une nouvelle photo prend
// le nombre premier suivant, après le dernier inscrit. Sans photo : 20 numéros d'attente.
func numbers(figs []string) []int {
	if len(figs) == 0 {
		return primes(defaultTotal)
	}
	spare := primes(len(fixed) + len(figs))[len(fixed):]
	out := make([]int, len(figs))
	for i, f := range figs {
		n, ok := fixed[norm.NFC.String(strings.TrimSuffix(f, filepath.Ext(f)))]
		if !ok {
			n, spare = spare[0], spare[1:]
		}
		out[i] = n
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

// tickets rend les tickets avec le numéro à utiliser : une fois la figurine connue, c'est
// celui inscrit à son dos (il change donc après un échange), sinon celui tiré.
func (a *app) tickets() ([]store.Ticket, error) {
	tickets, err := a.st.Tickets()
	figs := a.figurines()
	nums := numbers(figs)
	for i, t := range tickets {
		if j := slices.Index(figs, t.Figurine); j >= 0 {
			tickets[i].Number = nums[j]
		}
	}
	slices.SortFunc(tickets, func(x, y store.Ticket) int { return x.Number - y.Number })
	return tickets, err
}

func (a *app) drawState(w http.ResponseWriter, p store.Person) {
	tickets, err := a.tickets()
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
	wishes, requests, err := a.st.Wishes(p.ID)
	if err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	closed, err1 := a.st.Closed()
	round, err2 := a.st.Round()
	notices, err3 := a.st.Notices(p.ID)
	swaps, err4 := a.st.Swaps()
	if errors.Join(err1, err2, err3, err4) != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	writeJSON(w, 200, map[string]any{"revealed": shown, "total": total(a.figurines()), "mine": mine, "tickets": tickets,
		"wishes": wishes, "requests": requests, "closed": closed, "round": round, "notices": notices, "swaps": swaps})
}

func (a *app) handleDrawState(w http.ResponseWriter, r *http.Request, p store.Person) {
	a.drawState(w, p)
}

func (a *app) handleDraw(w http.ResponseWriter, r *http.Request, p store.Person) {
	figs := a.figurines()
	a.after(w, p, a.st.Draw(p.ID, figs, numbers(figs)))
}

func (a *app) handleWish(w http.ResponseWriter, r *http.Request, p store.Person) {
	var in struct {
		Figurine string `json:"figurine"`
		Wanted   bool   `json:"wanted"`
	}
	if !decode(w, r, &in) {
		return
	}
	a.after(w, p, a.st.Wish(p.ID, in.Figurine, in.Wanted))
}

func (a *app) handleSwap(w http.ResponseWriter, r *http.Request, p store.Person) {
	var in struct {
		With   int64  `json:"with"`
		Mine   string `json:"mine"`
		Theirs string `json:"theirs"`
	}
	if !decode(w, r, &in) {
		return
	}
	a.after(w, p, a.st.Accept(p.ID, in.With, in.Mine, in.Theirs))
}

func (a *app) handleDecline(w http.ResponseWriter, r *http.Request, p store.Person) {
	var in struct {
		With int64 `json:"with"`
	}
	if !decode(w, r, &in) {
		return
	}
	a.after(w, p, a.st.Decline(p.ID, in.With))
}

func (a *app) handleSeen(w http.ResponseWriter, r *http.Request, p store.Person) {
	var in struct {
		UpTo int64 `json:"upTo"`
	}
	if !decode(w, r, &in) {
		return
	}
	a.after(w, p, a.st.Seen(p.ID, in.UpTo))
}

// after répond avec l'état à jour, ou l'erreur métier.
func (a *app) after(w http.ResponseWriter, p store.Person, err error) {
	switch {
	case errors.Is(err, store.ErrFull), errors.Is(err, store.ErrGone), errors.Is(err, store.ErrClosed):
		fail(w, 409, err.Error())
	case err != nil:
		fail(w, 500, "erreur serveur")
	default:
		a.drawState(w, p)
	}
}

func (a *app) isOrga(code string) bool {
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(strings.TrimSpace(code))), []byte(strings.ToLower(a.code))) == 1
}

// handleFigurines liste les photos pour la ronde de la page d'accueil.
func (a *app) handleFigurines(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, a.figurines())
}

func (a *app) handlePhoto(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !slices.Contains(a.figurines(), name) {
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
		err = a.st.Reveal(figs, numbers(figs))
	case "hide":
		err = a.st.Hide()
	case "close":
		err = a.st.SetClosed(true)
	case "reopen":
		err = a.st.SetClosed(false)
	case "remove":
		err = a.st.DeletePerson(in.ID)
	default:
		fail(w, 400, "action inconnue")
		return
	}
	if errors.Is(err, store.ErrTooFew) || errors.Is(err, store.ErrHidden) {
		fail(w, 409, err.Error())
		return
	}
	var tickets []store.Ticket
	var shown, closed bool
	if err == nil {
		tickets, err = a.tickets()
	}
	if err == nil {
		shown, err = a.st.Revealed()
	}
	if err == nil {
		closed, err = a.st.Closed()
	}
	if err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	writeJSON(w, 200, map[string]any{"revealed": shown, "closed": closed, "tickets": tickets, "photos": len(a.figurines()), "figurines": a.figurines(), "numbers": numbers(a.figurines())})
}
