package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/sauljalfon/server/internal/auth"
	"github.com/sauljalfon/server/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	req := requestLogin{}
	err := decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		return
	}

	dbUser, err := cfg.queries.GetUser(r.Context(), req.Email)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}

	ok, err := auth.CheckPasswordHash(req.Password, dbUser.HashedPassword)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}
	if !ok {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	jwtToken, err := auth.MakeJWT(dbUser.ID, cfg.serverSecrets, time.Duration(1)*time.Hour)
	if err != nil {
		respondWithError(w, 500, "Error with the JWT")
		return
	}

	refreshToken := auth.MakeRefreshToken()
	dbRefreshToken, err := cfg.queries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    dbUser.ID,
		ExpiresAt: time.Now().Add(time.Hour * 24 * 60),
	})
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}

	respondWithJSON(w, 200, struct {
		User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}{
		User: User{
			ID:          dbUser.ID,
			CreatedAt:   dbUser.CreatedAt,
			UpdatedAt:   dbUser.UpdatedAt,
			Email:       dbUser.Email,
			IsChirpyRed: dbUser.IsChirpyRed,
		},
		Token:        jwtToken,
		RefreshToken: dbRefreshToken.Token,
	})
}
