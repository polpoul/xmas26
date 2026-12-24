package main

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/polpoul/xmas26/internal/store"
)

//go:embed web
var webFS embed.FS

type app struct {
	st *store.Store
	rl    *limiter
	photos string // dossier des photos de figurines
	code   string // code organisateur
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	st, err := store.Open(env("DB_PATH", "./xmas26.db"))
	if err != nil {
		log.Fatal(err)
	}
	code, err := orgaCode(env("ORGA_CODE_PATH", "./code-orga.txt"))
	if err != nil {
		log.Fatal(err)
	}
	// limite large : toute la famille partage souvent la même adresse IP
	a := &app{st: st, rl: newLimiter(1200, time.Minute), photos: env("FIGURINES_PATH", "./figurines"), code: code}
	if figs := a.figurines(); len(figs) > 0 {
		if err := st.Renumber(figs, numbers(figs)); err != nil {
			log.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/state", a.handleState)
	mux.HandleFunc("POST /api/identify", a.handleIdentify)
	mux.HandleFunc("POST /api/forget", a.auth(a.handleForget))
	mux.HandleFunc("GET /api/draw", a.auth(a.handleDrawState))
	mux.HandleFunc("POST /api/draw", a.auth(a.handleDraw))
	mux.HandleFunc("PUT /api/wish", a.auth(a.handleWish))
	mux.HandleFunc("POST /api/decline", a.auth(a.handleDecline))
	mux.HandleFunc("POST /api/swap", a.auth(a.handleSwap))
	mux.HandleFunc("POST /api/seen", a.auth(a.handleSeen))
	mux.HandleFunc("POST /api/orga", a.handleOrga)
	mux.HandleFunc("GET /api/figurines", a.handleFigurines)
	mux.HandleFunc("GET /figurines/{name}", a.handlePhoto)
	// aperçu du lien (WhatsApp…) : hors du dépôt, comme les photos qu'il montre
	preview := env("PREVIEW_PATH", filepath.Join(filepath.Dir(env("DB_PATH", "./xmas26.db")), "apercu.jpg"))
	mux.HandleFunc("GET /apercu.jpg", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, preview) })

	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))

	addr := env("ADDR", ":8080")
	log.Printf("xmas26 à l'écoute sur %s", addr)
	log.Fatal(http.ListenAndServe(addr, a.limit(mux)))
}

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		fail(w, 400, "requête invalide")
		return false
	}
	return true
}

func clean(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// capWords met une majuscule à chaque début de mot (espace, tiret, apostrophe), le reste en minuscules.
func capWords(s string) string {
	var b strings.Builder
	start := true
	for _, r := range strings.ToLower(s) {
		if start && unicode.IsLetter(r) {
			r = unicode.ToUpper(r)
		}
		start = r == ' ' || r == '-' || r == '\'' || r == '’'
		b.WriteRune(r)
	}
	return b.String()
}

// stdName standardise « Prénom Nom » en « Prénom N » (initiale majuscule du nom).
func stdName(first, last string) (string, bool) {
	first, last = clean(first, 40), clean(last, 40)
	var initial rune
	for _, r := range last {
		if unicode.IsLetter(r) {
			initial = unicode.ToUpper(r)
			break
		}
	}
	if initial == 0 || store.Key(first) == "" {
		return "", false
	}
	return capWords(first) + " " + string(initial), true
}

// personName lit le nom saisi : soit prénom+nom (standardisé), soit un nom brut déjà connu.
func personName(first, last, raw string) (string, bool) {
	if first != "" || last != "" {
		return stdName(first, last)
	}
	name := clean(raw, 60)
	return name, utf8.RuneCountInString(name) >= 2 && store.Key(name) != ""
}

func fingerprint(r *http.Request) string {
	fp := r.Header.Get("X-Fingerprint")
	if len(fp) < 8 || len(fp) > 128 {
		return ""
	}
	return fp
}

// auth vérifie que l'empreinte est bien rattachée à la personne déclarée (X-Person).
func (a *app) auth(h func(http.ResponseWriter, *http.Request, store.Person)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fp := fingerprint(r)
		pid, _ := strconv.ParseInt(r.Header.Get("X-Person"), 10, 64)
		if fp == "" || pid == 0 || !a.st.IsLinked(fp, pid) {
			fail(w, 401, "identité non reconnue")
			return
		}
		p, err := a.st.Person(pid)
		if err != nil {
			fail(w, 401, "identité non reconnue")
			return
		}
		_ = a.st.Link(fp, pid) // rafraîchit last_seen
		h(w, r, p)
	}
}

// ---------- handlers ----------

// handleState ne renvoie que les personnes déjà liées à cet appareil.
func (a *app) handleState(w http.ResponseWriter, r *http.Request) {
	cands := []store.Person{}
	if fp := fingerprint(r); fp != "" {
		var err error
		if cands, err = a.st.Candidates(fp); err != nil {
			fail(w, 500, "erreur serveur")
			return
		}
	}
	writeJSON(w, 200, map[string]any{"candidates": cands})
}

func (a *app) handleIdentify(w http.ResponseWriter, r *http.Request) {
	fp := fingerprint(r)
	if fp == "" {
		fail(w, 400, "empreinte manquante")
		return
	}
	var in struct {
		Name    string `json:"name"`
		First   string `json:"first"`
		Last    string `json:"last"`
		Confirm bool   `json:"confirm"`
	}
	if !decode(w, r, &in) {
		return
	}
	name, ok := personName(in.First, in.Last, in.Name)
	if !ok {
		fail(w, 400, "indiquez votre prénom et votre nom")
		return
	}
	p, err := a.st.FindByName(name)
	switch {
	case errors.Is(err, store.ErrNotFound):
		if p, err = a.st.CreatePerson(name); err != nil {
			fail(w, 500, "erreur serveur")
			return
		}
	case err != nil:
		fail(w, 500, "erreur serveur")
		return
	default:
		// Identité déjà connue : si cet appareil n'y est pas rattaché, on avertit
		// (sans interdire) tant que l'utilisateur n'a pas confirmé.
		if !a.st.IsLinked(fp, p.ID) && !in.Confirm {
			writeJSON(w, 200, map[string]any{"status": "claimed", "name": p.Name})
			return
		}
	}
	if err := a.st.Link(fp, p.ID); err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "person": p})
}

func (a *app) handleForget(w http.ResponseWriter, r *http.Request, p store.Person) {
	if err := a.st.Unlink(fingerprint(r), p.ID); err != nil {
		fail(w, 500, "erreur serveur")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// ---------- limitation de débit simple par IP ----------

type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: map[string][]time.Time{}}
}

func (l *limiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := time.Now().Add(-l.window)
	kept := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[ip] = kept
		return false
	}
	l.hits[ip] = append(kept, time.Now())
	return true
}

func (a *app) limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			ip := r.Header.Get("X-Forwarded-For")
			if i := strings.Index(ip, ","); i >= 0 {
				ip = ip[:i]
			}
			if ip == "" {
				ip = r.RemoteAddr
			}
			if !a.rl.allow(strings.TrimSpace(ip)) {
				fail(w, 429, "trop de requêtes, patientez un instant")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
