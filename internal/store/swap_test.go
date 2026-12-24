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

func TestSwapKeepsOtherWishesAndNotifies(t *testing.T) {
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
	// la demande faite à Papa tient toujours, l'exaucée a disparu
	if w, _, _ := s.Wishes(jean); len(w) != 1 || w[0] != fp {
		t.Fatalf("demandes restantes : %v", w)
	}
	// Papa accepte d'après l'ancien écran (l'ancienne figurine de Jean) : refusé
	if err := s.Accept(papa, jean, fp, fj); !errors.Is(err, ErrGone) {
		t.Fatalf("proposition périmée : %v", err)
	}
	if has(jean) != fm || has(papa) != fp {
		t.Fatal("une proposition périmée a été échangée")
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
	for range 2 {
		if err := s.Decline(papa, jean); err != nil {
			t.Fatal(err)
		}
	}
	if n, _ := s.Notices(jean); len(n) != 1 || n[0].Kind != "declined" {
		t.Fatalf("refus : %+v", n)
	}
	// nouvelle demande, acceptée avec la proposition à jour
	if err := s.Wish(jean, fp, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Accept(papa, jean, fp, fm); err != nil || has(jean) != fp || has(papa) != fm {
		t.Fatalf("proposition à jour : %v", err)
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
	sw, err := s.Swaps()
	if err != nil || len(sw) != 1 || sw[0].Asker != "Jean T" || sw[0].Owner != "Mamie T" || sw[0].Wanted != fm || sw[0].Offered != has(id[1]) {
		t.Fatalf("fil des échanges : %+v %v", sw, err)
	}
	first, _ := s.Round()
	_ = s.SetClosed(true)
	if err := s.Hide(); err != nil {
		t.Fatal(err)
	}
	if err := s.Reveal([]string{"a.jpg", "b.jpg", "c.jpg"}, []int{11, 13, 17}); err != nil {
		t.Fatal(err)
	}
	if sw, _ := s.Swaps(); len(sw) != 0 {
		t.Fatal("le fil doit repartir de zéro")
	}
	second, _ := s.Round()
	closed, _ := s.Closed()
	if first == "" || first == second || closed {
		t.Fatalf("nouvelle révélation : %q %q clos=%v", first, second, closed)
	}
}
