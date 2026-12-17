package main

import (
	"time"

	"github.com/google/uuid"
)

type NewUserJSONResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type LoginJSONResponse struct {
	NewUserJSONResponse
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshedAccessToken struct {
	Token string `json:"token"`
}

type ValidChirpSavedReply struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type UserData struct {
	Password string `json:"password"`
	Email    string `json:"email"`
}
