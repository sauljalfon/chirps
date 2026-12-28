package main

import (
	"log"
	"net/http"
	"sort"

	"github.com/google/uuid"
	"github.com/sauljalfon/server/internal/database"
)

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	authorID := r.URL.Query().Get("author_id")
	sortOrder := r.URL.Query().Get("sort")

	// Default to ascending; only "asc" and "desc" are accepted.
	if sortOrder == "" {
		sortOrder = "asc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		respondWithError(w, 400, "sort must be 'asc' or 'desc'")
		return
	}

	var dbChirps []database.Chirp
	var err error
	if authorID != "" {
		userUUID, parseErr := uuid.Parse(authorID)
		if parseErr != nil {
			respondWithError(w, 400, "Invalid author_id")
			return
		}
		dbChirps, err = cfg.queries.GetAllChirpsFromAuthor(r.Context(), userUUID)
	} else {
		dbChirps, err = cfg.queries.GetAllChirps(r.Context())
	}
	if err != nil {
		log.Printf("Error getting chirps: %s", err)
		respondWithError(w, 500, "Couldn't retrieve chirps")
		return
	}

	allChirps := []ChirpResponse{}
	for _, chirp := range dbChirps {
		allChirps = append(allChirps, ChirpResponse{
			ID:        chirp.ID.String(),
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}

	sort.Slice(allChirps, func(i, j int) bool {
		if sortOrder == "desc" {
			return allChirps[i].CreatedAt.After(allChirps[j].CreatedAt)
		}
		return allChirps[i].CreatedAt.Before(allChirps[j].CreatedAt)
	})

	respondWithJSON(w, 200, allChirps)
}
