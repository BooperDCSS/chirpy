package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {

	if err != nil {
		log.Printf("Error encountered: %v", err)
	}

	if code > 499 {
		log.Printf("Sending 5XX code: %d. Message: %s", code, msg)
	}

	type errorResponse struct {
		Error string `json:"error"`
	}

	respondWithJSON(w, code, errorResponse{Error: msg})

}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	type confirmJSON struct {
		Valid bool `json:"valid"`
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling payload: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, err = w.Write(data)
	if err != nil {
		log.Printf("Error writing valid JSON response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

}
