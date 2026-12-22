package main

import (
	"time"

	"github.com/google/uuid"
)

type UserJSONResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	ChirpyRed bool      `json:"is_chirpy_red"`
}

type LoginJSONResponse struct {
	UserJSONResponse
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type ValidChirpSavedReply struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type UserPWEmail struct {
	Password string `json:"password"`
	Email    string `json:"email"`
}
