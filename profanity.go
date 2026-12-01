package main

import "strings"

func removeProfanity(message string, filter map[string]struct{}) string {
	receivedWords := strings.Split(message, " ")

	for i, word := range receivedWords {
		lowerCaseTerm := strings.ToLower(word)
		if _, ok := filter[lowerCaseTerm]; ok {
			receivedWords[i] = "****"
		}
	}

	cleanMessage := strings.Join(receivedWords, " ")
	return cleanMessage
}
