package main

import (
	"fmt"
	"testing"
)

func TestRemoveProfanity(t *testing.T) {
	t.Run("No profane terms", func(t *testing.T) {
		got := removeProfanity("There is nothing to see here.")
		want := "There is nothing to see here."
		fmt.Println("Got: " + got)

		assertCorrectMessage(t, got, want)
	})

	t.Run("Removing kerfuffle", func(t *testing.T) {
		got := removeProfanity("Kerfuffle this obsession with Final Fantasy!")
		want := "**** this obsession with Final Fantasy!"
		fmt.Println("Got: " + got)

		assertCorrectMessage(t, got, want)
	})

	t.Run("Removing shaRBert and FORNAx", func(t *testing.T) {
		got := removeProfanity("FORNAx wasting time; I have shaRBert to do.")
		want := "**** wasting time; I have **** to do."
		fmt.Println("Got: " + got)

		assertCorrectMessage(t, got, want)
	})

	t.Run("Checking kerfuffle!", func(t *testing.T) {
		got := removeProfanity("I dislike how you kerfuffle!")
		want := "I dislike how you kerfuffle!"
		fmt.Println("Got :" + got)

		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("Want %q, but got %q", want, got)
	}
}
