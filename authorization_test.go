package main

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BooperDCSS/chirpy/internal/auth"
	"github.com/google/uuid"
)

func TestRefreshToken(t *testing.T) {
	t.Run("Generate a refresh token", func(t *testing.T) {
		token := auth.MakeRefreshToken()
		fmt.Println(token)
	})
}

func TestAuthHeader(t *testing.T) {
	t.Run("Return bearer token", func(t *testing.T) {
		authToken := "Bearer somemagicalkey"
		want := "somemagicalkey"

		req := httptest.NewRequest("POST", "http://localhost:8080/", nil)
		req.Header.Add("Authorization", authToken)

		bearerToken, err := auth.GetBearerToken(req.Header)
		if err != nil {
			t.Errorf("cannot retriever bearer token: %q", err)
		}

		assertCleanKey(t, bearerToken, want)
		fmt.Println("Bearer token received: " + bearerToken)

	})

	t.Run("No authorization header", func(t *testing.T) {
		req := httptest.NewRequest("POST", "http://localhost:8080", nil)
		_, err := auth.GetBearerToken(req.Header)
		if err == nil {
			t.Errorf("something's wrong: %v, no authorization header, but no error", err)
		}

		fmt.Printf("failed successfully: %v\n", err)

	})

	t.Run("Token doesn't match", func(t *testing.T) {
		authToken := "Bearer thisisthewrongkey"
		want := "oneringtorulethemall"

		req := httptest.NewRequest("POST", "http://localhost:8080", nil)
		req.Header.Add("Authorization", authToken)

		bearerToken, err := auth.GetBearerToken(req.Header)
		if err != nil {
			t.Errorf("cannot retrieve bearer token: %q", err)
		}

		if bearerToken == want {
			t.Errorf("something went wrong; bearer token = %q", bearerToken)
		}

		fmt.Println("Successfully failed: tokens do not match")
	})
}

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
		fmt.Println("Matching UUIDs; JWT generated and validated")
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

		fmt.Println("Failed successfully: incorrect JWT secret.")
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

		fmt.Println("Failed successfully: JWT time expired.")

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

func assertCleanKey(t testing.TB, received, desired string) {
	t.Helper()
	if received != desired {
		t.Errorf("received key: %q, desired key: %q - NO MATCH", received, desired)
	}
}
