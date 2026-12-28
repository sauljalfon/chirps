package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/sauljalfon/server/internal/auth"
	"github.com/sauljalfon/server/internal/database"
)

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	req := requestLogin{}
	err := decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}

	dbRespond, err := cfg.queries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          req.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		return
	}

	user := User{
		ID:          uuid.UUID(dbRespond.ID),
		CreatedAt:   dbRespond.CreatedAt,
		UpdatedAt:   dbRespond.UpdatedAt,
		Email:       dbRespond.Email,
		IsChirpyRed: dbRespond.IsChirpyRed,
	}

	respondWithJSON(w, 201, user)
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, 403, "403 Forbidden")
	}
	err := cfg.queries.ResetUsers(r.Context())
	if err != nil {
		log.Printf("Error: %s", err)
	}
}
