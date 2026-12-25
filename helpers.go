package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/BooperDCSS/chirpy/internal/auth"
	"github.com/BooperDCSS/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) getAuthorsChirps(w http.ResponseWriter, r *http.Request, authorID string) {

	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"cannot parse user id",
			err)
	}

	savedChirps, err := cfg.dbQueries.GetChirpsByAuthor(r.Context(), authorUUID)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"no chirps with that id",
			err)
	}

	chirpCollection := []ValidChirpSavedReply{}

	for _, chirpData := range savedChirps {
		responseToUser := ValidChirpSavedReply{
			ID:        chirpData.ID,
			CreatedAt: chirpData.CreatedAt,
			UpdatedAt: chirpData.UpdatedAt,
			Body:      chirpData.Body,
			UserID:    chirpData.UserID,
		}
		chirpCollection = append(chirpCollection, responseToUser)
	}
	respondWithJSON(w, http.StatusOK, chirpCollection)
}

func (cfg *apiConfig) authorizeUser(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {

	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"user token unreadable or not provided",
			err)
		return uuid.Nil, false
	}

	userID, err := auth.ValidateJWT(authToken, cfg.secret)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"unauthorized user",
			err)
		return uuid.Nil, false
	}

	return userID, true
}

func (cfg *apiConfig) generateTokens(
	userID uuid.UUID,
	w http.ResponseWriter,
	r *http.Request) (string, string, error) {

	accessToken, err := auth.MakeJWT(userID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"unable to generate JWT",
			err)
		return "", "", err
	}

	refreshTokenString := auth.MakeRefreshToken()
	refreshExpireTime := time.Now().AddDate(0, 0, 60)
	refreshParams := database.StoreRefreshTokenParams{
		Token:     refreshTokenString,
		UserID:    userID,
		ExpiresAt: refreshExpireTime,
		RevokedAt: sql.NullTime{Valid: false},
	}

	refreshTokenData, err := cfg.dbQueries.StoreRefreshToken(r.Context(), refreshParams)
	if err != nil {
		respondWithError(w,
			http.StatusInternalServerError,
			"error storing refresh token data",
			err)
		return "", "", err
	}

	return accessToken, refreshTokenData.Token, nil
}

func decodeUserPWEmail(r *http.Request) (UserPWEmail, error) {

	decoder := json.NewDecoder(r.Body)
	req := UserPWEmail{}
	err := decoder.Decode(&req)
	if err != nil {
		return UserPWEmail{}, errors.New("could not decode user data from request.")
	} else if len(req.Password) < 5 {
		return UserPWEmail{}, errors.New("password is required; must be at least 5 characters long.")
	}

	return req, nil
}

func validateChirp(message string) (string, error) {

	if utf8.RuneCountInString(message) > maxChirpLength {
		return "", errors.New("chirp too long: max 140 chars")
	}

	filter := map[string]struct{}{

		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	return removeProfanity(message, filter), nil

}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {

	if err != nil {
		log.Printf("%q: error: %v", msg, err)
	}

	if code > 499 {
		log.Printf("sending 5XX code: %d", code)
	}

	type errorResponse struct {
		Error string `json:"error"`
	}

	respondWithJSON(w, code, errorResponse{Error: msg})

}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshaling payload: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(code)
	_, err = w.Write(data)
	if err != nil {
		log.Printf("error writing valid JSON response: %v", err)
		return
	}

}
