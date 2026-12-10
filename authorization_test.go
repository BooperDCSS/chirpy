package main

import (
	"fmt"
	"testing"

	"github.com/BooperDCSS/chirpy/internal/auth"
)

func TestHashing(t *testing.T) {
	t.Run("Standard tests", func(t *testing.T) {
		submitted := "12345"
		hashedPass, err := auth.HashPassword(submitted)
		if err != nil {
			fmt.Printf("Error encountered hashing pass: %v", err)
		}

		match, err := auth.CheckPasswordHash(submitted, hashedPass)
		want := true
		fmt.Printf("Match: %v, Want: %v\n", match, want)
		assertMatchingPass(t, match, want, submitted)

	})

	t.Run("Five spaces", func(t *testing.T) {
		submitted := "     "
		hashedPass, err := auth.HashPassword(submitted)

		if err != nil {
			fmt.Printf("Error encountered hashing pass: %v", err)
		}

		match, err := auth.CheckPasswordHash(submitted, hashedPass)
		want := true
		fmt.Printf("Match: %v, Want: %v\n", match, want)
		assertMatchingPass(t, match, want, submitted)
	})

	t.Run("No password", func(t *testing.T) {

		submitted := ""
		hashedPass, err := auth.HashPassword(submitted)

		if err != nil {
			fmt.Printf("Error encountered hashing pass: %v", err)
		}

		match, err := auth.CheckPasswordHash(submitted, hashedPass)
		want := true
		fmt.Printf("Match: %v, Want: %v\n", match, want)
		assertMatchingPass(t, match, want, submitted)
	})

	t.Run("Wrong password", func(t *testing.T) {

		submitted := "Ilikebadpasswords"
		hashedPass, err := auth.HashPassword(submitted)

		if err != nil {
			fmt.Printf("Error encountered hashing pass: %v", err)
		}

		match, err := auth.CheckPasswordHash("suitcase", hashedPass)
		want := false
		fmt.Printf("Match: %v, Want: %v\n", match, want)
		assertMatchingPass(t, match, want, submitted)
	})

}

func assertMatchingPass(t testing.TB, match, want bool, submitted string) {
	t.Helper()
	if match != want {
		t.Errorf("Hashed pass %q opposite desired outcome '%v'.", submitted, want)
	}
}
