package main

import (
	"fmt"
	"net/http"

	"github.com/Bavithbabu/WebCrawler/internal/database"
	"github.com/Bavithbabu/WebCrawler/internal/database/auth"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (cfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)

		if err != nil {
			respondWithError(w, 403, fmt.Sprintf("Auth err: %v", err))
			return
		}
		user, err := cfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, 400, fmt.Sprintf("Couldn't get apikey %v", err))
			return
		}
		handler(w, r, user)
	}
}
