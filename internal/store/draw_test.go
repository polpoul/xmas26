package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestDrawRevealSwap(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	figs, nums := []string{"a.jpg", "b.jpg"}, []int{11, 13}
	var ids []int64
	for _, n := range []string{"A A", "B B", "C C"} {
		p, err := s.CreatePerson(n)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	for _, id := range []int64{ids[0], ids[0], ids[1]} {
		if err := s.Draw(id, figs, nums); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Draw(ids[2], figs, nums); !errors.Is(err, ErrFull) {
		t.Fatalf("plus de numéro libre attendu : %v", err)
	}
	if err := s.Reveal(figs[:1], nums); !errors.Is(err, ErrTooFew) {
		t.Fatalf("photos manquantes attendues : %v", err)
	}
	if err := s.Reveal(figs, nums); err != nil {
		t.Fatal(err)
	}
	held := func() map[int64]string {
		ts, _ := s.Tickets()
		m := map[int64]string{}
		for _, x := range ts {
			m[x.PersonID] = x.Figurine
		}
		return m
	}
	before := held()
	ts, _ := s.Tickets()
	if ts[0].Number != 11 || ts[0].Figurine != "a.jpg" || ts[1].Figurine != "b.jpg" {
		t.Fatal("chaque numéro doit donner sa photo", ts)
	}
	// anciens numéros 1 et 2 : repris d'après la figurine détenue
	if _, err := s.db.Exec(`UPDATE tickets SET number=number-10 WHERE number=11; UPDATE tickets SET number=2 WHERE number=13`); err != nil {
		t.Fatal(err)
	}
	if err := s.Renumber(figs, nums); err != nil {
		t.Fatal(err)
	}
	if ts, _ = s.Tickets(); ts[0].Number != 11 || ts[0].Figurine != "a.jpg" || ts[1].Number != 13 {
		t.Fatal("renumérotation", ts)
	}
	a, b := before[ids[0]], before[ids[1]]
	if err := s.Accept(ids[0], ids[1], a, b); !errors.Is(err, ErrGone) {
		t.Fatalf("échange sans envie : %v", err)
	}
	if err := s.Wish(ids[1], b, true); !errors.Is(err, ErrGone) {
		t.Fatalf("envie pour sa propre figurine : %v", err)
	}
	if err := s.Wish(ids[1], a, true); err != nil {
		t.Fatal(err)
	}
	if _, req, err := s.Wishes(ids[0]); err != nil || len(req) != 1 || req[0] != ids[1] {
		t.Fatal("demande non vue", req, err)
	}
	if err := s.Decline(ids[0], ids[1]); err != nil {
		t.Fatal(err)
	}
	if w, req, _ := s.Wishes(ids[1]); len(w) != 0 || len(req) != 0 {
		t.Fatal("refus non pris en compte", w, req)
	}
	if err := s.Wish(ids[1], a, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Accept(ids[0], ids[1], a, b); err != nil {
		t.Fatal(err)
	}
	after := held()
	if after[ids[0]] != b || after[ids[1]] != a {
		t.Fatal(before, after)
	}
	if w, _, _ := s.Wishes(ids[1]); len(w) != 0 {
		t.Fatal("envie exaucée encore là", w)
	}
}
