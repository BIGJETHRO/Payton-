package middleware

import (
	"app/controller/auth"
	"app/db"
	structs "app/struct"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Missing authorization header"))
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid authorization header"))
			return

		}

		tokenString := tokenParts[1]

		username, err := auth.VerifyTokenAndGetUsername(tokenString)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Unauthorized: %s", err.Error())))
			return

		}

		userId, err := strconv.Atoi(username)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID"))
			return
		}

		_, err = db.GetUserbyId(userId)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
			return
		}
		ctx := context.WithValue(r.Context(), "username", username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AdminAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Missing authorization header"))
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid authorization header"))
			return

		}

		tokenString := tokenParts[1]

		username, err := auth.VerifyTokenAndGetUsername(tokenString)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Unauthorized: %s", err.Error())))
			return

		}

		userId, err := strconv.Atoi(username)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID"))
			return
		}

		_, err = db.GetAdminById(userId)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
			return
		}
		ctx := context.WithValue(r.Context(), "username", username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
