package main

import (
	"log"
	"net/http"
	"time"

	"github.com/BooperDCSS/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRevokeRefresh(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"revoke request must user Bearer scheme with refresh token.",
			err)
		return
	}

	revokedTime, err := cfg.dbQueries.RevokeRefreshToken(r.Context(), bearerToken)
	if err != nil {
		respondWithError(w,
			http.StatusInternalServerError,
			"unable to set revoked time for refresh token.",
			err)
		return
	}

	log.Println("Refresh token revoked at " + revokedTime.Time.String())

	w.Header().Set("Content-Length", "0")
	w.WriteHeader(http.StatusNoContent)

}

func (cfg *apiConfig) handlerRefreshAccess(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"refresh request must use Bearer scheme with refresh token.",
			err)
	}

	userRefreshData, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), bearerToken)
	if err != nil || userRefreshData.RevokedAt.Valid {
		respondWithError(w,
			http.StatusUnauthorized,
			"unauthorized user",
			err)
		return
	}

	newAccessToken, err := auth.MakeJWT(userRefreshData.UserID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w,
			http.StatusInternalServerError,
			"could not refresh access token.",
			err)
		return
	}

	respondWithJSON(w, http.StatusOK, RefreshedAccessToken{Token: newAccessToken})

}
