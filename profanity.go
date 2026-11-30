package main

import "strings"

func removeProfanity(message string) string {
	profaneWords := []string{"kerfuffle", "sharbert", "fornax"}
	receivedWords := strings.Split(message, " ")

	for i := range receivedWords {
		for j := range profaneWords {
			if strings.ToLower(receivedWords[i]) == profaneWords[j] {
				receivedWords[i] = "****"
			}
		}
	}

	cleanMessage := strings.Join(receivedWords, " ")
	return cleanMessage
}
