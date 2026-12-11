package main

import (
	"fmt"
	"testing"
	"time"
	"uuid"

	"github.com/BooperDCSS/chirpy/internal/auth"
)

func TestJWT(t *testing.T) {
	t.Run("Generate and validate JWT", func(t *testing.T) {
		submittedUUID := uuid.New()

		timeLimit := time.Second * 5
		tokenString, err := auth.MakeJWT(submittedUUID, "12345", timeLimit)

		if err != nil {
			t.Errorf("Error creating JWT: %v\n", err)
		}

		userID, err := auth.ValidateJWT(tokenString, "12345")
		if err != nil {
			t.Errorf("Error validating JWT: %v\n", err)
		}

		want := submittedUUID
		got := userID

		assertJWTWorked(t, got, want)
	})

	t.Run("Incorrect secret for JWT", func(t *testing.T) {
		submittedUUID := uuid.New()

		timeLimit := time.Second * 5
		tokenString, err := auth.MakeJWT(submittedUUID, "Iloveyou", timeLimit)

		if err != nil {
			t.Errorf("Error creating JWT: %v", err)
		}

		userID, err := auth.ValidateJWT(tokenString, "12345")
		if err == nil {
			t.Errorf("This shouldn't work: secrets do not match for %v", userID)
		}

		fmt.Printf("Anticipated error triggered: %v", err)
	})

	t.Run("JWT time has expired", func(t *testing.T) {

		submittedUUID := uuid.New()

		timeLimit := time.Second * 5
		pauseTime := time.Second * 6
		tokenString, err := auth.MakeJWT(submittedUUID, "12345", timeLimit)

		if err != nil {
			t.Errorf("Error creating JWT: %v\n", err)
		}

		time.Sleep(pauseTime)

		userID, err := auth.ValidateJWT(tokenString, "12345")
		if err == nil {
			t.Errorf("This shouldn't work. Time limit expired for %v\n", userID)
		}

		fmt.Printf("Anticipated error triggered: %v", err)

	})

}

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
		t.Errorf("Hashed pass %q is incorrect. Match is '%v'.", submitted, want)
	}
}

func assertJWTWorked(t testing.TB, got, want uuid.UUID) {
	t.Helper()
	if got != want {
		t.Errorf("JWT validation failed.\nGot: %v\nWant: %v\n", got, want)
	}
}
