package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"unicode/utf8"
)

func handlerCheckReady(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(http.StatusText(http.StatusOK)))
	if err != nil {
		log.Printf("%v\n", err)
	}
}

func handlerValidate(w http.ResponseWriter, r *http.Request) {

	type userRequest struct {
		Body string `json:"body"`
	}

	type validChripReply struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	req := userRequest{}
	err := decoder.Decode(&req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Can't decode payload", err)
		return
	}

	if utf8.RuneCountInString(req.Body) > 140 {
		respondWithError(w,
			http.StatusBadRequest,
			fmt.Sprintf("Chirp too long: %d; max 140 characters", utf8.RuneCount([]byte(req.Body))),
			nil)
		return
	}

	filter := map[string]struct{}{

		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	cleanBody := removeProfanity(req.Body, filter)

	respondWithJSON(w, http.StatusOK, validChripReply{CleanedBody: cleanBody})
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

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, _ *http.Request) {
	cfg.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("Reset request received\n"))
	if err != nil {
		log.Printf("%v\n", err)
	}
}
