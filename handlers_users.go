package main

import (
	"net/http"

	"github.com/BooperDCSS/chirpy/internal/auth"
	"github.com/BooperDCSS/chirpy/internal/database"
)

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {

	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"user token unreadable or not provided",
			err)
		return
	}

	userID, err := auth.ValidateJWT(authToken, cfg.secret)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"unauthorized user",
			err)
		return
	}

	req, err := decodeUserPWEmail(r)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"error retrieving user email/pw request.",
			err)
		return
	}

	newPW, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"could not hash provided password",
			err)
		return
	}

	updateParams := database.UpdateUserParams{
		ID:             userID,
		Email:          req.Email,
		HashedPassword: newPW,
	}

	updatedUser, err := cfg.dbQueries.UpdateUser(r.Context(), updateParams)
	if err != nil {
		respondWithError(w,
			http.StatusInternalServerError,
			"error updating user.",
			err)
		return
	}

	respondWithJSON(w, http.StatusOK, UserJSONResponse{
		ID:        updatedUser.ID,
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
		Email:     updatedUser.Email,
	})

}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {

	req, err := decodeUserPWEmail(r)
	if err != nil {
		respondWithError(w,
			http.StatusBadRequest,
			"error retrieving user/pw combination.",
			err)
		return
	}

	dbUser, err := cfg.dbQueries.RetrieveUserByEmail(r.Context(), req.Email)
	if err != nil {
		respondWithError(w,
			http.StatusUnauthorized,
			"incorrect email or password.",
			err)
		return
	}

	passMatch, err := auth.CheckPasswordHash(req.Password, dbUser.HashedPassword)
	if err != nil || passMatch == false {
		respondWithError(w,
			http.StatusUnauthorized,
			"incorrect email or password.",
			err)
		return
	}

	accessToken, refreshToken, err := cfg.generateTokens(dbUser.ID, w, r)
	if err != nil {
		return
	}

	// new in Go 1.27 - promoted fields from embedded structs! clean!
	newUserResponse := LoginJSONResponse{
		ID:           dbUser.ID,
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
		Email:        dbUser.Email,
		Token:        accessToken,
		RefreshToken: refreshToken,
	}

	respondWithJSON(w, http.StatusOK, newUserResponse)
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {

	req, err := decodeUserPWEmail(r)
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

	newUserData := UserJSONResponse{
		ID:        dbUserData.ID,
		CreatedAt: dbUserData.CreatedAt,
		UpdatedAt: dbUserData.UpdatedAt,
		Email:     dbUserData.Email,
	}

	respondWithJSON(w, http.StatusCreated, newUserData)

}
