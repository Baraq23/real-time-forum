package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

<<<<<<< HEAD
<<<<<<< HEAD
=======
	"forum/models"
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	"forum/sqlite"
	"forum/utils"
)

<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
// // LikePost handles liking/disliking a post
// func LikePost(db *sql.DB, w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
<<<<<<< HEAD

// 	var like models.Like
// 	err := json.NewDecoder(r.Body).Decode(&like)
// 	if err != nil {
// 		http.Error(w, "Invalid request body", http.StatusBadRequest)
// 		return
// 	}

// 	// Validate user session
// 	userID, err := utils.GetUserIDFromSession(db, r)
// 	if err != nil || userID == 0 {
// 		http.Error(w, "Unauthorized", http.StatusUnauthorized)
// 		return
// 	}

// 	like.UserID = userID

// 	err = sqlite.ToggleLike(db, like.UserID, like.PostID, like.CommentID)
// 	if err != nil {
// 		utils.SendJSONError(w, "Failed to toggle like", http.StatusInternalServerError)
// 		return
// 	}

// 	utils.SendJSONResponse(w, like, http.StatusCreated)
// }
=======
// LikePost handles liking/disliking a post
func LikePost(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)

// 	var like models.Like
// 	err := json.NewDecoder(r.Body).Decode(&like)
// 	if err != nil {
// 		http.Error(w, "Invalid request body", http.StatusBadRequest)
// 		return
// 	}

// 	// Validate user session
// 	userID, err := utils.GetUserIDFromSession(db, r)
// 	if err != nil || userID == 0 {
// 		http.Error(w, "Unauthorized", http.StatusUnauthorized)
// 		return
// 	}

// 	like.UserID = userID

// 	err = sqlite.ToggleLike(db, like.UserID, like.PostID, like.CommentID)
// 	if err != nil {
// 		utils.SendJSONError(w, "Failed to toggle like", http.StatusInternalServerError)
// 		return
// 	}

<<<<<<< HEAD
	utils.SendJSONResponse(w, like, http.StatusCreated)
}
>>>>>>> 6b85c40 (backend connection)
=======
// 	utils.SendJSONResponse(w, like, http.StatusCreated)
// }
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)

func ToggleLike(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Define the request struct
	var request struct {
		PostID    *int `json:"post_id,omitempty"`
		CommentID *int `json:"comment_id,omitempty"`
	}

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request data", http.StatusBadRequest)
		return
	}

	// Validate user session
<<<<<<< HEAD
<<<<<<< HEAD
	userID, ok := RequireAuth(db, w, r)
	if !ok || userID == 0 {
=======
	userID, err := utils.GetUserIDFromSession(db, r)
	if err != nil || userID == 0 {
>>>>>>> 6b85c40 (backend connection)
=======
	userID, ok := RequireAuth(db, w, r)
	if !ok || userID == 0 {
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Ensure exactly one of PostID or CommentID is provided
	if (request.PostID != nil && request.CommentID != nil) || (request.PostID == nil && request.CommentID == nil) {
		http.Error(w, "Must provide either post_id or comment_id, but not both", http.StatusBadRequest)
		return
	}

	// Call the database function to toggle like
<<<<<<< HEAD
<<<<<<< HEAD
	err := sqlite.ToggleLike(db, userID, request.PostID, request.CommentID)
=======
	err = sqlite.ToggleLike(db, userID, request.PostID, request.CommentID)
>>>>>>> 6b85c40 (backend connection)
=======
	err := sqlite.ToggleLike(db, userID, request.PostID, request.CommentID)
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	if err != nil {
		utils.SendJSONError(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, map[string]string{"message": "Like toggled successfully"}, http.StatusOK)
}
