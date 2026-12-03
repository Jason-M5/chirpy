package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Jason-M5/chirpy/internal/auth"
)

func (cfg *apiConfig) handleLogin(w http.ResponseWriter, r *http.Request) {
	var user User
	json.NewDecoder(r.Body).Decode(&user)

	userDB, err := cfg.db.GetUserByEmail(r.Context(), user.Email)
	if err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	match, err := auth.CheckPasswordHash(user.Password, userDB.HashedPassword)
	if err != nil || !match {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	const maxExpiry = time.Hour
	expirationTime := maxExpiry
	if user.ExpiresInSeconds > 0 {
		requested := time.Duration(user.ExpiresInSeconds) * time.Second
		if requested < maxExpiry {
			expirationTime = requested
		}
	}
	tokenString, err := auth.MakeJWT(userDB.ID, cfg.tokenSecret, expirationTime)
	if err != nil {
		http.Error(w, "Failed to create token", http.StatusInternalServerError)
		return
	}
	respondWithJSON(w, http.StatusOK, User{
		ID:        userDB.ID,
		CreatedAt: userDB.CreatedAt,
		UpdatedAt: userDB.UpdatedAt,
		Email:     userDB.Email,
		Token:     tokenString,
	})
}
