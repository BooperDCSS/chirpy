package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"unicode/utf8"
)

func getRequest(r *http.Request) (UserRequestData, error) {

	decoder := json.NewDecoder(r.Body)
	req := UserRequestData{}
	err := decoder.Decode(&req)
	if err != nil {
		return UserRequestData{}, errors.New("Could not decode user data from request.")
	} else if len(req.Password) < 5 {
		return UserRequestData{}, errors.New("Password is required; must be at least 5 characters long.")
	}

	return req, nil
}

func validateChirp(message string) (string, error) {

	if utf8.RuneCountInString(message) > maxChirpLength {
		return "", errors.New("Chirp too long: max")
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
		log.Printf("Error message: %q. Error: %v", msg, err)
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
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling payload: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(code)
	_, err = w.Write(data)
	if err != nil {
		log.Printf("Error writing valid JSON response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

}
