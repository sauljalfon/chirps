package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/sauljalfon/server/internal/auth"
)

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	jwtToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}
	userUUID, err := auth.ValidateJWT(jwtToken, cfg.serverSecrets)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}

	chirpID := r.PathValue("chirpID")
	parsedID, err := uuid.Parse(chirpID)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}
	dbChirp, err := cfg.queries.GetChirp(r.Context(), parsedID)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}
	if userUUID != dbChirp.UserID {
		respondWithError(w, 403, "403")
		return
	}

	err = cfg.queries.DeleteChirp(r.Context(), dbChirp.ID)
	if err != nil {
		respondWithError(w, 404, "Chirp Not Found")
		return
	}

	w.WriteHeader(204)
}
