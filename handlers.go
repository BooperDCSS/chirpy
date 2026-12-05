package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"unicode/utf8"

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
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	req := userRequest{}
	err := decoder.Decode(&req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Can't decode request... ", err)
		return
	}

	dbUserData, err := cfg.dbQueries.CreateUser(r.Context(), req.Email)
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
