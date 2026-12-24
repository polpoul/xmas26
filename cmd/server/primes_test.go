package main

import (
	"slices"
	"testing"
)

func TestPrimes(t *testing.T) {
	want := []int{11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79}
	if got := primes(18); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

// Les numéros sont inscrits au dos des figurines : ajouter ou retirer une photo ne doit rien décaler.
func TestNumbersFixed(t *testing.T) {
	got := numbers([]string{"Abeille.jpg", "Ourson lilas.jpg", "Panda gris.jpg", "Zèbre.jpg", "Âne gris.jpg"})
	if want := []int{83, 53, 59, 89, 79}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}
