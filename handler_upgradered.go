package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/sauljalfon/server/internal/auth"
)

func (cfg *apiConfig) handlerUpgradeRed(w http.ResponseWriter, r *http.Request) {
	type data struct {
		UserID uuid.UUID `json:"user_id"`
	}

	type request struct {
		Event string `json:"event"`
		Data  data   `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}
	if apiKey != cfg.apiKey {
		respondWithError(w, 401, "Invalid Key")
		return
	}

	decoder := json.NewDecoder(r.Body)
	req := request{}
	err = decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		return
	}

	if req.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}

	_, err = cfg.queries.UpgradeChirpyRed(r.Context(), req.Data.UserID)
	if err != nil {
		respondWithError(w, 404, "404")
	}
	w.WriteHeader(204)
}
