package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sauljalfon/server/internal/auth"
	"github.com/sauljalfon/server/internal/database"
)

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	req := requestLogin{}
	err := decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		return
	}

	jwtToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}

	userUUID, err := auth.ValidateJWT(jwtToken, cfg.serverSecrets)
	if err != nil {
		respondWithError(w, 401, err.Error())
	}

	hashPass, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, 500, err.Error())
		return
	}

	dbNewUser, err := cfg.queries.UpdateUser(r.Context(), database.UpdateUserParams{
		Email:          req.Email,
		HashedPassword: hashPass,
		ID:             userUUID,
	})
	if err != nil {
		respondWithError(w, 500, err.Error())
	}

	respondWithJSON(w, 200, User{
		ID:          dbNewUser.ID,
		CreatedAt:   dbNewUser.CreatedAt,
		UpdatedAt:   dbNewUser.UpdatedAt,
		Email:       dbNewUser.Email,
		IsChirpyRed: dbNewUser.IsChirpyRed,
	})
}
