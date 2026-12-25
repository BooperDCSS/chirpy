package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"unicode/utf8"

	"github.com/BooperDCSS/chirpy/internal/auth"
	"github.com/BooperDCSS/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerDeleteOneChirp(w http.ResponseWriter, r *http.Request) {
	userID, ok := cfg.authorizeUser(w, r)
	if !ok {
		return
	}

	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"couldn't parse chirp ID in URL",
			err)
		return
	}

	chirp, err := cfg.dbQueries.GetOneChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w,
			http.StatusNotFound,
			"chirp not found",
			err)
		return
	}

	if chirp.UserID != userID {
		respondWithError(w,
			http.StatusForbidden,
			"user forbidden from deleting at this endpoint",
			err)
		return
	}

	if err = cfg.dbQueries.DeleteChirpByID(r.Context(), chirpID); err != nil {
		respondWithError(w,
			http.StatusInternalServerError,
			"deleting chirp",
			err)
		return
	} else {
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusNoContent)
	}

}

func (cfg *apiConfig) handlerGetOneChirp(w http.ResponseWriter, r *http.Request) {

	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"unable to parse chirp ID; check log",
			err)
	}

	chirp, err := cfg.dbQueries.GetOneChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w,
			http.StatusNotFound,
			"unable to retrieve chirp based on ID; check that ID is correct",
			err)
		return
	}

	chirpInfo := ValidChirpSavedReply{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusOK, chirpInfo)

}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {

	if authorID := r.URL.Query().Get("author_id"); authorID != "" {
		cfg.getAuthorsChirps(w, r, authorID)
		return
	}

	savedChirps, err := cfg.dbQueries.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"bad request: unable to retrieve chirps from database",
			err)
		return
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

	if sortRequest := r.URL.Query().Get("sort"); sortRequest == "desc" {
		sort.Slice(chirpCollection, func(i, j int) bool {
			return chirpCollection[i].CreatedAt.After(chirpCollection[j].CreatedAt)
		})
		respondWithJSON(w, http.StatusOK, chirpCollection)
		return
	}

	respondWithJSON(w, http.StatusOK, chirpCollection)
}

func (cfg *apiConfig) handlerSaveChirp(w http.ResponseWriter, r *http.Request) {

	req := struct {
		Body string `json:"body"`
	}{}

	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"user token unreadable",
			err)
	}

	userID, err := auth.ValidateJWT(authToken, cfg.secret)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"unauthorized user",
			err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&req)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"bad request: can't decode payload",
			err)
		return
	}

	req.Body, err = validateChirp(req.Body)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			fmt.Sprintf("chirp %d chars... ",
				utf8.RuneCountInString(req.Body)),
			err)
		return
	}

	saveParams := database.SaveChirpParams{
		Body:   req.Body,
		UserID: userID,
	}

	savedChirp, err := cfg.dbQueries.SaveChirp(r.Context(), saveParams)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"bad request: can't save chirp",
			err)
		return
	}

	responseToUser := ValidChirpSavedReply{
		ID:        savedChirp.ID,
		CreatedAt: savedChirp.CreatedAt,
		UpdatedAt: savedChirp.UpdatedAt,
		Body:      savedChirp.Body,
		UserID:    savedChirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, responseToUser)
}
