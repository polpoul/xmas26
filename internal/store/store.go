// Package store gère la persistance SQLite de l'app Noël.
package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

type Person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

var ErrNotFound = errors.New("not found")

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS persons (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  name_key TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS links (
  fp TEXT NOT NULL,
  person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
  last_seen TEXT NOT NULL,
  PRIMARY KEY (fp, person_id)
);
CREATE TABLE IF NOT EXISTS tickets (
  person_id INTEGER PRIMARY KEY REFERENCES persons(id) ON DELETE CASCADE,
  number INTEGER NOT NULL UNIQUE,
  figurine TEXT NOT NULL DEFAULT '',
  offered INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS flags (name TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS wishes (
  person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
  figurine TEXT NOT NULL,
  PRIMARY KEY (person_id, figurine)
);
CREATE TABLE IF NOT EXISTS swaps (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  asker_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
  owner_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
  offered TEXT NOT NULL,
  wanted TEXT NOT NULL,
  at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS notices (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  other TEXT NOT NULL,
  figurine TEXT NOT NULL
);`)
	return err
}

// Key normalise un texte : minuscules, sans accents, espaces compactés.
func Key(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// Candidates : personnes déjà liées à cette empreinte, la plus récente d'abord.
func (s *Store) Candidates(fp string) ([]Person, error) {
	rows, err := s.db.Query(`SELECT p.id,p.name
FROM links l JOIN persons p ON p.id=l.person_id WHERE l.fp=? ORDER BY l.last_seen DESC`, fp)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPersons(rows)
}

func scanPersons(rows *sql.Rows) ([]Person, error) {
	out := []Person{}
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Person(id int64) (Person, error) {
	rows, err := s.db.Query(`SELECT id,name FROM persons WHERE id=?`, id)
	if err != nil {
		return Person{}, err
	}
	defer rows.Close()
	ps, err := scanPersons(rows)
	if err != nil {
		return Person{}, err
	}
	if len(ps) == 0 {
		return Person{}, ErrNotFound
	}
	return ps[0], nil
}

// IsLinked indique si l'empreinte est rattachée à cette personne.
func (s *Store) IsLinked(fp string, personID int64) bool {
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM links WHERE fp=? AND person_id=?`, fp, personID).Scan(&n)
	return n > 0
}

// FindByName retourne la personne portant ce nom (normalisé), ou ErrNotFound.
func (s *Store) FindByName(name string) (Person, error) {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM persons WHERE name_key=?`, Key(name)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Person{}, ErrNotFound
	}
	if err != nil {
		return Person{}, err
	}
	return s.Person(id)
}

func (s *Store) CreatePerson(name string) (Person, error) {
	res, err := s.db.Exec(`INSERT INTO persons(name,name_key,created_at) VALUES(?,?,?)`, name, Key(name), now())
	if err != nil {
		return Person{}, err
	}
	id, _ := res.LastInsertId()
	return s.Person(id)
}

// Link rattache (ou rafraîchit) l'empreinte à la personne.
func (s *Store) Link(fp string, personID int64) error {
	_, err := s.db.Exec(`INSERT INTO links(fp,person_id,last_seen) VALUES(?,?,?)
ON CONFLICT(fp,person_id) DO UPDATE SET last_seen=excluded.last_seen`, fp, personID, now())
	return err
}

func (s *Store) Unlink(fp string, personID int64) error {
	_, err := s.db.Exec(`DELETE FROM links WHERE fp=? AND person_id=?`, fp, personID)
	return err
}

