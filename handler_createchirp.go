package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/sauljalfon/server/internal/auth"
	"github.com/sauljalfon/server/internal/database"
)

type parameters struct {
	Body string `json:"body"`
}

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting bearer token: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}
	userUUID, err := auth.ValidateJWT(token, cfg.serverSecrets)
	if err != nil {
		log.Printf("Error validating JWT: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "something went wrong")
		return
	}
	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	dbReq, err := cfg.queries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   replaceProfanity(params.Body),
		UserID: userUUID,
	})
	if err != nil {
		log.Printf("Error creating chirp: %s", err)
		respondWithError(w, 500, "Couldn't create chirp")
		return
	}

	respondWithJSON(w, 201, ChirpResponse{
		ID:        dbReq.ID.String(),
		CreatedAt: dbReq.CreatedAt,
		UpdatedAt: dbReq.UpdatedAt,
		Body:      dbReq.Body,
		UserID:    dbReq.UserID,
	})
}

func replaceProfanity(param string) string {
	words := strings.Split(param, " ")

	profaneWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	for i, word := range words {
		if _, ok := profaneWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}
