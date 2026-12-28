package main

import (
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	pathValue := r.PathValue("ChirpID")
	parsedPathValue, err := uuid.Parse(pathValue)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}
	dbchirp, err := cfg.queries.GetChirp(r.Context(), parsedPathValue)
	if err != nil {
		respondWithError(w, 404, err.Error())
		return
	}
	respondWithJSON(w, 200, ChirpResponse{
		ID:        dbchirp.ID.String(),
		CreatedAt: dbchirp.CreatedAt,
		UpdatedAt: dbchirp.UpdatedAt,
		Body:      dbchirp.Body,
		UserID:    dbchirp.UserID,
	})
}
