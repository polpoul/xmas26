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
	figs := []string{"a.jpg", "b.jpg"}
	var ids []int64
	for _, n := range []string{"A A", "B B", "C C"} {
		p, err := s.CreatePerson(n)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	for _, id := range []int64{ids[0], ids[0], ids[1]} {
		if err := s.Draw(id, figs, 2); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Draw(ids[2], figs, 2); !errors.Is(err, ErrFull) {
		t.Fatalf("plus de numéro libre attendu : %v", err)
	}
	if err := s.Reveal(figs[:1]); !errors.Is(err, ErrTooFew) {
		t.Fatalf("photos manquantes attendues : %v", err)
	}
	if err := s.Reveal(figs); err != nil {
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
	if err := s.Swap(ids[0], ids[1], before[ids[1]]); !errors.Is(err, ErrGone) {
		t.Fatalf("échange sans offre : %v", err)
	}
	if err := s.Offer(ids[1], true); err != nil {
		t.Fatal(err)
	}
	if err := s.Swap(ids[0], ids[1], before[ids[1]]); err != nil {
		t.Fatal(err)
	}
	after := held()
	if after[ids[0]] != before[ids[1]] || after[ids[1]] != before[ids[0]] {
		t.Fatal(before, after)
	}
}
