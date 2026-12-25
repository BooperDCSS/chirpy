package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const prefix = "bearer"
const issuer = "chirpy-access"

func MakeRefreshToken() string {
	token := make([]byte, 32)
	rand.Read(token)
	return hex.EncodeToString(token)
}

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("no authorization header in request")
	}

	splitAuthHeader := strings.Fields(authHeader)
	if len(splitAuthHeader) != 2 || !strings.EqualFold(splitAuthHeader[0], "apikey") {
		return "", errors.New("authorization header must use ApiKey scheme")
	}

	return splitAuthHeader[1], nil
}

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("no authorization header in request")
	}

	splitAuthHeader := strings.Fields(authHeader)
	if len(splitAuthHeader) != 2 || !strings.EqualFold(splitAuthHeader[0], prefix) {
		return "", errors.New("authorization header must use Bearer scheme")
	}

	return splitAuthHeader[1], nil
}

func MakeJWT(uuid uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	byteSecret := []byte(tokenSecret)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		Subject:   uuid.String(),
	})

	tokenString, err := token.SignedString(byteSecret)
	if err != nil {
		return "", fmt.Errorf("error signing string: %w", err)
	}
	return tokenString, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {

	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{},
		func(token *jwt.Token) (any, error) {
			return []byte(tokenSecret), nil
		})
	if err != nil {
		return uuid.Nil, fmt.Errorf("parsing provided token string: %w", err)
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok {
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			return uuid.Nil, fmt.Errorf("parsing and retrieving Subject: %w", err)
		}
		return userID, nil
	}

	return uuid.Nil, errors.New("token Claim not a 'registered claim'")
}

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}

	return match, nil
}
