package middleware

import (
	"context"
	"database/sql"
	"net/http"

	"forum/utils"
)

<<<<<<< HEAD
=======
// Define a custom type to avoid key collisions
>>>>>>> 6b85c40 (backend connection)
type contextKey string

const userIDKey contextKey = "userID"

// AuthMiddleware checks if a user is logged in
func AuthMiddleware(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := utils.GetUserIDFromSession(db, r)
		if err != nil || userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

<<<<<<< HEAD
=======
		// Use the custom key type
>>>>>>> 6b85c40 (backend connection)
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
<<<<<<< HEAD

// GetUserID extracts userID from request context
func GetUserID(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value(userIDKey).(int)
	return userID, ok
}
=======
>>>>>>> 6b85c40 (backend connection)
