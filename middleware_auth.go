package main

import (
	"fmt"
	"net/http"
	"rssagg/internal/auth"
	"rssagg/internal/database"
	//"gitub.com/wagslane/rssagg/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (cfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc { // this function returns a http.HandlerFunc that takes a http.ResponseWriter and a *http.Request and returns nothing
	return func(w http.ResponseWriter, r *http.Request) { // return a function that takes a http.ResponseWriter and a *http.Request and returns nothing
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			responseWithError(w, 403, fmt.Sprintf("Auth error: %v", err))
			return
		}
		user, err := cfg.DB.GetUserByApiKey(r.Context(), apiKey)
		if err != nil {
			responseWithError(w, 400, fmt.Sprintf("Cloudn't get user: %v", err))
			return
		}
		handler(w, r, user) // pass the user to the handler function to
	}
}
