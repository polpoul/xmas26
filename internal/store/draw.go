package store

import (
	"database/sql"
	"errors"
	"math/rand/v2"
	"slices"
)

// Ticket : le numéro tiré, puis la figurine détenue une fois la révélation faite.
type Ticket struct {
	PersonID int64  `json:"id"`
	Name     string `json:"name"`
	Number   int    `json:"number"`
	Figurine string `json:"figurine,omitempty"` // nom du fichier photo
	Offered  bool   `json:"offered"`
}

var (
	ErrFull     = errors.New("tous les numéros sont déjà tirés")
	ErrRevealed = errors.New("la révélation a déjà eu lieu")
	ErrGone     = errors.New("cette figurine n'est plus disponible")
	ErrTooFew   = errors.New("il manque des photos pour certains numéros")
)

func revealed(q interface{ QueryRow(string, ...any) *sql.Row }) (bool, error) {
	var n int
	err := q.QueryRow(`SELECT COUNT(*) FROM flags WHERE name='revealed'`).Scan(&n)
	return n > 0, err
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
	rows, err := s.db.Query(`SELECT p.id,p.name,t.number,t.figurine,t.offered FROM tickets t JOIN persons p ON p.id=t.person_id ORDER BY t.number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Ticket{}
	for rows.Next() {
		var t Ticket
		if err := rows.Scan(&t.PersonID, &t.Name, &t.Number, &t.Figurine, &t.Offered); err != nil {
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
	return tx.Commit()
}

// Hide annule la révélation (et les échanges) ; les numéros sont conservés.
func (s *Store) Hide() error {
	_, err := s.db.Exec(`UPDATE tickets SET figurine='', offered=0; DELETE FROM flags WHERE name='revealed'`)
	return err
}

func (s *Store) Offer(personID int64, offered bool) error {
	_, err := s.db.Exec(`UPDATE tickets SET offered=? WHERE person_id=? AND figurine<>''`, offered, personID)
	return err
}

// Swap échange ma figurine contre celle qu'une autre personne a mise à la bourse.
// want est la figurine vue à l'écran : l'échange échoue si elle a changé de mains.
func (s *Store) Swap(me, other int64, want string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var mine, theirs string
	var offered bool
	if err := tx.QueryRow(`SELECT figurine FROM tickets WHERE person_id=?`, me).Scan(&mine); err != nil {
		return ErrGone
	}
	if err := tx.QueryRow(`SELECT figurine,offered FROM tickets WHERE person_id=?`, other).Scan(&theirs, &offered); err != nil {
		return ErrGone
	}
	if me == other || mine == "" || !offered || theirs != want {
		return ErrGone
	}
	// figurine n'est pas UNIQUE (vide avant révélation) : deux UPDATE suffisent.
	for id, f := range map[int64]string{me: theirs, other: mine} {
		if _, err := tx.Exec(`UPDATE tickets SET figurine=?, offered=0 WHERE person_id=?`, f, id); err != nil {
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
