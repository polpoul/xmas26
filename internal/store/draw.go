package store

import (
	"database/sql"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"
)

// Ticket : le numéro tiré, puis la figurine détenue une fois la révélation faite.
type Ticket struct {
	PersonID int64  `json:"id"`
	Name     string `json:"name"`
	Number   int    `json:"number"`
	Figurine string `json:"figurine,omitempty"` // nom du fichier photo
}

var (
	ErrFull     = errors.New("tous les numéros sont déjà tirés")
	ErrRevealed = errors.New("la révélation a déjà eu lieu")
	ErrGone     = errors.New("cette figurine n'est plus disponible")
	ErrClosed   = errors.New("les échanges sont clos")
	ErrHidden   = errors.New("les figurines ne sont pas encore révélées")
	ErrTooFew   = errors.New("il manque des photos pour certains numéros")
)

type querier interface{ QueryRow(string, ...any) *sql.Row }

func flag(q querier, name string) (bool, error) {
	var n int
	err := q.QueryRow(`SELECT COUNT(*) FROM flags WHERE name=?`, name).Scan(&n)
	return n > 0, err
}

func revealed(q querier) (bool, error) { return flag(q, "revealed") }

// Closed indique que l'organisateur a clos les échanges.
func (s *Store) Closed() (bool, error) { return flag(s.db, "closed") }

// SetClosed clôt ou rouvre les échanges ; les demandes en attente sont conservées.
func (s *Store) SetClosed(closed bool) error {
	if !closed {
		_, err := s.db.Exec(`DELETE FROM flags WHERE name='closed'`)
		return err
	}
	shown, err := s.Revealed()
	if err != nil {
		return err
	}
	if !shown {
		return ErrHidden
	}
	_, err = s.db.Exec(`INSERT OR IGNORE INTO flags(name) VALUES('closed')`)
	return err
}

func ensureOpen(q querier) error {
	closed, err := flag(q, "closed")
	if err == nil && closed {
		return ErrClosed
	}
	return err
}

// Round identifie la révélation en cours : une nouvelle révélation remballe les paquets.
func (s *Store) Round() (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key='round'`).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// Notice prévient quelqu'un de la réponse à sa demande : "accepted" ou "declined".
type Notice struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"`
	Other    string `json:"other"`    // qui a répondu
	Figurine string `json:"figurine"` // la figurine demandée
}

// Swap : un échange conclu, pour le fil affiché à tous.
type Swap struct {
	ID      int64  `json:"id"`
	AskerID int64  `json:"askerId"`
	Asker   string `json:"asker"`
	OwnerID int64  `json:"ownerId"`
	Owner   string `json:"owner"`
	Offered string `json:"offered"` // donnée par le demandeur
	Wanted  string `json:"wanted"`  // donnée par le propriétaire
	At      string `json:"at"`
}

// Swaps rend les échanges conclus, le plus récent d'abord.
func (s *Store) Swaps() ([]Swap, error) {
	rows, err := s.db.Query(`SELECT s.id,a.id,a.name,o.id,o.name,s.offered,s.wanted,s.at FROM swaps s
		JOIN persons a ON a.id=s.asker_id JOIN persons o ON o.id=s.owner_id ORDER BY s.id DESC LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Swap{}
	for rows.Next() {
		var x Swap
		if err := rows.Scan(&x.ID, &x.AskerID, &x.Asker, &x.OwnerID, &x.Owner, &x.Offered, &x.Wanted, &x.At); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

const addNotice = `INSERT INTO notices(person_id,kind,other,figurine) SELECT ?,?,name,? FROM persons WHERE id=?`

func (s *Store) Notices(me int64) ([]Notice, error) {
	rows, err := s.db.Query(`SELECT id,kind,other,figurine FROM notices WHERE person_id=? ORDER BY id DESC`, me)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Notice{}
	for rows.Next() {
		var n Notice
		if err := rows.Scan(&n.ID, &n.Kind, &n.Other, &n.Figurine); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// Seen efface les messages lus, jusqu'au dernier affiché.
func (s *Store) Seen(me, upTo int64) error {
	_, err := s.db.Exec(`DELETE FROM notices WHERE person_id=? AND id<=?`, me, upTo)
	return err
}

func (s *Store) Revealed() (bool, error) { return revealed(s.db) }

// Draw attribue au hasard un numéro libre de la liste ; un second appel rend le même.
// numbers[i] est le numéro de la photo figurines[i].
// Après la révélation, un retardataire reçoit directement la figurine de son numéro.
func (s *Store) Draw(personID int64, figurines []string, numbers []int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT person_id,number,figurine FROM tickets`)
	if err != nil {
		return err
	}
	taken, held := map[int]bool{}, map[string]bool{}
	mine := false
	for rows.Next() {
		var id int64
		var n int
		var f string
		if err := rows.Scan(&id, &n, &f); err != nil {
			rows.Close()
			return err
		}
		mine = mine || id == personID
		taken[n], held[f] = true, true
	}
	rows.Close()
	if mine {
		return nil
	}
	shown, err := revealed(tx)
	if err != nil {
		return err
	}
	var free []int
	for _, n := range numbers {
		if !taken[n] {
			free = append(free, n)
		}
	}
	if len(free) == 0 {
		return ErrFull
	}
	number := free[rand.IntN(len(free))]
	figurine := ""
	if shown {
		var left []string
		for _, f := range figurines {
			if !held[f] {
				left = append(left, f)
			}
		}
		if len(left) == 0 {
			return ErrFull
		}
		figurine = left[rand.IntN(len(left))]
		// la figurine de son numéro, sauf si un échange l'a déjà placée ailleurs
		if i := slices.Index(numbers, number); i < len(figurines) && !held[figurines[i]] {
			figurine = figurines[i]
		}
	}
	if _, err := tx.Exec(`INSERT INTO tickets(person_id,number,figurine) VALUES(?,?,?)`, personID, number, figurine); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Tickets() ([]Ticket, error) {
	rows, err := s.db.Query(`SELECT p.id,p.name,t.number,t.figurine FROM tickets t JOIN persons p ON p.id=t.person_id ORDER BY t.number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Ticket{}
	for rows.Next() {
		var t Ticket
		if err := rows.Scan(&t.PersonID, &t.Name, &t.Number, &t.Figurine); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Renumber reprend les tickets tirés avant que les numéros changent : chacun prend
// le numéro de sa figurine, ou à défaut un numéro libre.
func (s *Store) Renumber(figurines []string, numbers []int) error {
	tickets, err := s.Tickets()
	if err != nil {
		return err
	}
	taken := map[int]bool{}
	for _, t := range tickets {
		taken[t.Number] = true
	}
	for _, t := range tickets {
		if slices.Contains(numbers, t.Number) {
			continue
		}
		number := 0
		if i := slices.Index(figurines, t.Figurine); i >= 0 && i < len(numbers) && !taken[numbers[i]] {
			number = numbers[i]
		}
		for _, n := range numbers {
			if number == 0 && !taken[n] {
				number = n
			}
		}
		if number == 0 {
			return ErrFull
		}
		taken[number] = true
		if _, err := s.db.Exec(`UPDATE tickets SET number=? WHERE person_id=?`, number, t.PersonID); err != nil {
			return err
		}
	}
	return nil
}

// Reveal donne à chaque numéro sa photo.
func (s *Store) Reveal(figurines []string, numbers []int) error {
	done, err := s.Revealed()
	if err != nil || done {
		return err
	}
	tickets, err := s.Tickets()
	if err != nil {
		return err
	}
	for _, t := range tickets {
		if i := slices.Index(numbers, t.Number); i < 0 || i >= len(figurines) {
			return ErrTooFew
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range tickets {
		if _, err := tx.Exec(`UPDATE tickets SET figurine=? WHERE person_id=?`, figurines[slices.Index(numbers, t.Number)], t.PersonID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO flags(name) VALUES('revealed')`); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES('round',?)`, strconv.FormatInt(time.Now().UnixNano(), 36)); err != nil {
		return err
	}
	return tx.Commit()
}

// Hide annule la révélation (et les échanges) ; les numéros sont conservés.
func (s *Store) Hide() error {
	_, err := s.db.Exec(`UPDATE tickets SET figurine=''; DELETE FROM wishes; DELETE FROM notices; DELETE FROM swaps; DELETE FROM flags WHERE name IN ('revealed','closed')`)
	return err
}

// Les envies portent sur une figurine : elles la suivent si elle change de mains.

// Wish note ou retire une envie pour la figurine détenue par quelqu'un d'autre.
func (s *Store) Wish(me int64, figurine string, wanted bool) error {
	if err := ensureOpen(s.db); err != nil {
		return err
	}
	if !wanted {
		_, err := s.db.Exec(`DELETE FROM wishes WHERE person_id=? AND figurine=?`, me, figurine)
		return err
	}
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE figurine=? AND person_id<>?
		AND EXISTS(SELECT 1 FROM tickets WHERE person_id=? AND figurine<>'')`, figurine, me, me).Scan(&n)
	if err != nil {
		return err
	}
	if figurine == "" || n == 0 {
		return ErrGone
	}
	_, err = s.db.Exec(`INSERT OR IGNORE INTO wishes(person_id,figurine) VALUES(?,?)`, me, figurine)
	return err
}

// Wishes rend mes envies, et qui aimerait ma figurine.
func (s *Store) Wishes(me int64) (wishes []string, requests []int64, err error) {
	wishes, requests = []string{}, []int64{}
	rows, err := s.db.Query(`SELECT w.person_id,w.figurine,COALESCE(t.figurine,'') FROM wishes w
		LEFT JOIN tickets t ON t.person_id=? WHERE w.person_id=? OR w.figurine=t.figurine`, me, me)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var f, mine string
		if err := rows.Scan(&id, &f, &mine); err != nil {
			return nil, nil, err
		}
		if id == me {
			wishes = append(wishes, f)
		} else {
			requests = append(requests, id)
		}
	}
	return wishes, requests, rows.Err()
}

// Accept donne ma figurine à une personne qui la demandait, contre la sienne.
// mine et theirs sont celles vues à l'écran : rien ne se fait si l'une a changé de mains.
func (s *Store) Accept(me, other int64, mine, theirs string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureOpen(tx); err != nil {
		return err
	}
	var n int
	err = tx.QueryRow(`SELECT COUNT(*) FROM tickets a, tickets b, wishes w
		WHERE a.person_id=? AND b.person_id=? AND a.person_id<>b.person_id AND a.figurine=? AND b.figurine=?
		AND a.figurine<>'' AND b.figurine<>'' AND w.person_id=b.person_id AND w.figurine=a.figurine`,
		me, other, mine, theirs).Scan(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrGone
	}
	// figurine n'est pas UNIQUE (vide avant révélation) : deux UPDATE suffisent.
	for id, f := range map[int64]string{me: theirs, other: mine} {
		if _, err := tx.Exec(`UPDATE tickets SET figurine=? WHERE person_id=?`, f, id); err != nil {
			return err
		}
		// seule l'envie exaucée disparaît : les autres restent valables, et leurs
		// propriétaires voient désormais la nouvelle figurine proposée en échange
		if _, err := tx.Exec(`DELETE FROM wishes WHERE person_id=? AND figurine=?`, id, f); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(addNotice, other, "accepted", mine, me); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO swaps(asker_id,owner_id,offered,wanted,at) VALUES(?,?,?,?,?)`, other, me, theirs, mine, now()); err != nil {
		return err
	}
	return tx.Commit()
}

// Decline écarte la demande de quelqu'un pour ma figurine.
func (s *Store) Decline(me, other int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureOpen(tx); err != nil {
		return err
	}
	var figurine string
	if err := tx.QueryRow(`SELECT figurine FROM tickets WHERE person_id=?`, me).Scan(&figurine); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGone
		}
		return err
	}
	res, err := tx.Exec(`DELETE FROM wishes WHERE person_id=? AND figurine=?`, other, figurine)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if _, err := tx.Exec(addNotice, other, "declined", figurine, me); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeletePerson retire une inscription erronée et libère son numéro.
func (s *Store) DeletePerson(id int64) error {
	_, err := s.db.Exec(`DELETE FROM persons WHERE id=?`, id)
	return err
}
