package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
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

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {

	req, err := getRequest(r)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Error retrieving user/pw combination.",
			err)
		return
	}

	dbUser, err := cfg.dbQueries.RetrieveUserByEmail(r.Context(), req.Email)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"Incorrect email or password.",
			err)
		return
	}

	passMatch, err := auth.CheckPasswordHash(req.Password, dbUser.HashedPassword)
	if err != nil || passMatch == false {
		respondWithError(w,
			http.StatusUnauthorized,
			"Incorrect email or password.",
			err)
		return
	}

	expireDuration := time.Hour
	if req.Expires > 0 && req.Expires < 3600 {
		expireDuration = time.Duration(req.Expires) * time.Second
	}

	tokenString, err := auth.MakeJWT(dbUser.ID, cfg.secret, expireDuration)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"unable to generate JWT",
			err)
	}

	newUserData := LoginJSONResponse{
		NewUserJSONResponse: NewUserJSONResponse{
			ID:        dbUser.ID,
			CreatedAt: dbUser.CreatedAt,
			UpdatedAt: dbUser.UpdatedAt,
			Email:     dbUser.Email,
		},
		Token: tokenString,
	}

	respondWithJSON(w, http.StatusOK, newUserData)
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

	savedChirps, err := cfg.dbQueries.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Unable to retrieve chirps from database; check log for err",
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

func (cfg *apiConfig) handlerSaveChirp(w http.ResponseWriter, r *http.Request) {

	req := struct {
		Body string `json:"body"`
	}{}

	userToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"user token unreadable",
			err)
	}

	userID, err := auth.ValidateJWT(userToken, cfg.secret)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"unauthorized user",
			err)
	}

	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&req)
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
		UserID: userID,
	}

	savedChirp, err := cfg.dbQueries.SaveChirp(r.Context(), saveParams)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Can't save chirp... check log",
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

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {

	req, err := getRequest(r)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"Error retrieving user/pw combination.",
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
