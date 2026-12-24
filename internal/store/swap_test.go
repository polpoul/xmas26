package store

import (
	"errors"
	"path/filepath"
	"testing"
)

// Trois personnes, la révélation faite : ids et figurines détenues.
func threePlayers(t *testing.T) (*Store, []int64, func(int64) string) {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	figs, nums := []string{"a.jpg", "b.jpg", "c.jpg"}, []int{11, 13, 17}
	var ids []int64
	for _, n := range []string{"Jean T", "Mamie T", "Papa T"} {
		p, err := s.CreatePerson(n)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Draw(p.ID, figs, nums); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	if err := s.SetClosed(true); !errors.Is(err, ErrHidden) {
		t.Fatalf("clôture avant révélation : %v", err)
	}
	if err := s.Reveal(figs, nums); err != nil {
		t.Fatal(err)
	}
	return s, ids, func(id int64) string {
		ts, _ := s.Tickets()
		for _, tk := range ts {
			if tk.PersonID == id {
				return tk.Figurine
			}
		}
		return ""
	}
}

func TestSwapCancelsOtherWishesAndNotifies(t *testing.T) {
	s, id, has := threePlayers(t)
	jean, mamie, papa := id[0], id[1], id[2]
	fj, fm, fp := has(jean), has(mamie), has(papa)
	for _, f := range []string{fm, fp} {
		if err := s.Wish(jean, f, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Accept(mamie, jean, fm, fj); err != nil {
		t.Fatal(err)
	}
	// Papa répond trop tard : Jean garde la figurine obtenue
	if err := s.Accept(papa, jean, fp, fm); !errors.Is(err, ErrGone) {
		t.Fatalf("second accord : %v", err)
	}
	if has(jean) != fm || has(papa) != fp {
		t.Fatal("la figurine obtenue a été reprise")
	}
	n, err := s.Notices(jean)
	if err != nil || len(n) != 1 || n[0].Kind != "accepted" || n[0].Other != "Mamie T" || n[0].Figurine != fm {
		t.Fatalf("message : %+v %v", n, err)
	}
	if err := s.Seen(jean, n[0].ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.Notices(jean); len(n) != 0 {
		t.Fatal("message lu encore présent")
	}
	// refus : un seul message, même si on refuse deux fois
	if err := s.Wish(jean, fp, true); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.Decline(papa, jean); err != nil {
			t.Fatal(err)
		}
	}
	if n, _ := s.Notices(jean); len(n) != 1 || n[0].Kind != "declined" {
		t.Fatalf("refus : %+v", n)
	}
}

func TestCloseAndRound(t *testing.T) {
	s, id, has := threePlayers(t)
	fm := has(id[1])
	if err := s.Wish(id[0], fm, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetClosed(true); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{s.Wish(id[0], has(id[2]), true), s.Accept(id[1], id[0], fm, has(id[0])), s.Decline(id[1], id[0])} {
		if !errors.Is(err, ErrClosed) {
			t.Fatalf("échanges clos : %v", err)
		}
	}
	if err := s.SetClosed(false); err != nil {
		t.Fatal(err)
	}
	if err := s.Accept(id[1], id[0], fm, has(id[0])); err != nil {
		t.Fatalf("après réouverture : %v", err)
	}
	first, _ := s.Round()
	_ = s.SetClosed(true)
	if err := s.Hide(); err != nil {
		t.Fatal(err)
	}
	if err := s.Reveal([]string{"a.jpg", "b.jpg", "c.jpg"}, []int{11, 13, 17}); err != nil {
		t.Fatal(err)
	}
	second, _ := s.Round()
	closed, _ := s.Closed()
	if first == "" || first == second || closed {
		t.Fatalf("nouvelle révélation : %q %q clos=%v", first, second, closed)
	}
}
