package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"unicode/utf8"

	"github.com/BooperDCSS/chirpy/internal/auth"
	"github.com/BooperDCSS/chirpy/internal/database"
	"github.com/google/uuid"
)

func handlerCheckReady(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(http.StatusText(http.StatusOK)))
	if err != nil {
		log.Printf("%v\n", err)
	}
}

func (cfg *apiConfig) handlerGetOneChirp(w http.ResponseWriter, r *http.Request) {

	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Unable to parse chirp ID; check log",
			err)
	}

	chirp, err := cfg.dbQueries.GetOneChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w,
			http.StatusNotFound,
			"Unable to retrieve chirp based on ID; check that ID is correct",
			err)
		return
	}

	chirpInfo := validChirpSavedReply{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusOK, chirpInfo)

}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {

	savedChirps, err := cfg.dbQueries.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Unable to retrieve chirps from database; check log for err",
			err)
	}

	chirpCollection := []validChirpSavedReply{}

	for _, chirpData := range savedChirps {

		responseToUser := validChirpSavedReply{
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

func (cfg *apiConfig) handlerSaveChirp(w http.ResponseWriter, r *http.Request) {

	req := struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}{}

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Can't decode payload; check log",
			err)
		return
	}

	req.Body, err = validateChirp(req.Body)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			fmt.Sprintf("Chirp %d chars",
				utf8.RuneCountInString(req.Body)),
			err)
		return
	}

	saveParams := database.SaveChirpParams{
		Body:   req.Body,
		UserID: req.UserID,
	}

	savedChirp, err := cfg.dbQueries.SaveChirp(r.Context(), saveParams)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Can't save chirp... check log",
			err)
		return
	}

	responseToUser := validChirpSavedReply{
		ID:        savedChirp.ID,
		CreatedAt: savedChirp.CreatedAt,
		UpdatedAt: savedChirp.UpdatedAt,
		Body:      savedChirp.Body,
		UserID:    savedChirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, responseToUser)
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {

	type userRequest struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	req := userRequest{}
	err := decoder.Decode(&req)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Can't decode request... ",
			err)
		return
	} else if len(req.Password) < 5 {
		respondWithError(w,
			http.StatusBadRequest,
			"Password is required and must be at least 5 characters long",
			err)
		return
	}

	hashedPass, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Unable to hash provided password... check log",
			err)
	}

	userParams := database.CreateUserParams{
		Email:          req.Email,
		HashedPassword: hashedPass,
	}

	dbUserData, err := cfg.dbQueries.CreateUser(r.Context(), userParams)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error creating user... ", err)
	}

	newUserData := NewUserJSONResponse{
		ID:        dbUserData.ID,
		CreatedAt: dbUserData.CreatedAt,
		UpdatedAt: dbUserData.UpdatedAt,
		Email:     dbUserData.Email,
	}

	respondWithJSON(w, http.StatusCreated, newUserData)

}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	message := fmt.Sprintf(`
		<html>
  		<body>
    		<h1>Welcome, Chirpy Admin</h1>
    		<p>Chirpy has been visited %d times!</p>
  		</body>
		</html>
		`, cfg.fileserverHits.Load())

	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(message))
	if err != nil {
		log.Printf("%v\n", err)
	}
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {

	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "Access forbidden...", nil)
		return
	}

	err := cfg.dbQueries.DeleteAllUsers(r.Context())
	if err != nil {
		respondWithError(w, http.StatusBadRequest,
			"Error deleting users... ", err)
		return
	}

	cfg.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte("Request received: server hits and users reset\n"))
	if err != nil {
		log.Printf("%v\n", err)
	}
}
