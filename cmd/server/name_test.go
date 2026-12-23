package main

import "testing"

func TestStdName(t *testing.T) {
	for _, c := range [][3]string{
		{"éloïse-MARIE", "émile", "Éloïse-Marie É"},
		{"  jean-PIERRE ", "deleu", "Jean-Pierre D"},
		{"o'neil", "ñandú", "O'Neil Ñ"},
	} {
		got, ok := stdName(c[0], c[1])
		if !ok || got != c[2] {
			t.Errorf("stdName(%q,%q)=%q,%v want %q", c[0], c[1], got, ok, c[2])
		}
	}
}
