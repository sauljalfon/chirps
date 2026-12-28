package main

import (
	"net/http"
	"time"

	"github.com/sauljalfon/server/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}

	dbGetUser, err := cfg.queries.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}

	jwtToken, err := auth.MakeJWT(dbGetUser, cfg.serverSecrets, time.Duration(1)*time.Hour)
	if err != nil {
		respondWithError(w, 500, err.Error())
		return
	}

	respondWithJSON(w, 200, struct {
		Token string `json:"token"`
	}{
		Token: jwtToken,
	})
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, err.Error())
		return
	}

	_, err = cfg.queries.RevokeRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, 500, err.Error())
		return
	}
	w.WriteHeader(204)
}
