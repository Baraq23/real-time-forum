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

=======
// ToggleLike handles liking/disliking a post or comment
>>>>>>> 4b0cf50 (update toggle likes to includetype field, add handler for fetching like numbers)
func ToggleLike(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Define the request struct
	var request struct {
		PostID    *int   `json:"post_id,omitempty"`
		CommentID *int   `json:"comment_id,omitempty"`
		Type      string `json:"type"` // like or dislike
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
<<<<<<< HEAD
	if !ok || userID == 0 {
=======
	userID, err := utils.GetUserIDFromSession(db, r)
	if err != nil || userID == 0 {
>>>>>>> 6b85c40 (backend connection)
=======
	userID, ok := RequireAuth(db, w, r)
	if !ok || userID == 0 {
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
=======
	if !ok || userID == "" {
>>>>>>> 6344e05 (updating the correct data type in checks for user id)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Ensure exactly one of PostID or CommentID is provided
	if (request.PostID != nil && request.CommentID != nil) || (request.PostID == nil && request.CommentID == nil) {
		http.Error(w, "Must provide either post_id or comment_id, but not both", http.StatusBadRequest)
		return
	}

<<<<<<< HEAD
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
=======
	// Validate type
	if request.Type != "like" && request.Type != "dislike" {
		http.Error(w, "Invalid type. Must be 'like' or 'dislike'", http.StatusBadRequest)
		return
	}

	// Validate IDs are positive integers
	if request.PostID != nil && *request.PostID <= 0 {
		http.Error(w, "Invalid post_id", http.StatusBadRequest)
		return
	}

	if request.CommentID != nil && *request.CommentID <= 0 {
		http.Error(w, "Invalid comment_id", http.StatusBadRequest)
		return
	}

	// Call the updated toggle function with type
	err := sqlite.ToggleLike(db, userID, request.PostID, request.CommentID, request.Type)
>>>>>>> 4b0cf50 (update toggle likes to includetype field, add handler for fetching like numbers)
	if err != nil {
		utils.SendJSONError(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, map[string]string{"message": "Reaction toggled successfully"}, http.StatusOK)
}

// GetReactions returns the total number of likes and dislikes for a post or comment
func GetReactions(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()
	postIDStr := query.Get("post_id")
	commentIDStr := query.Get("comment_id")

	var (
		postID    *int
		commentID *int
		err       error
	)

	if postIDStr != "" {
		id, err := utils.ValidateID(postIDStr, "post_id")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		postID = &id
	} else if commentIDStr != "" {
		id, err := utils.ValidateID(commentIDStr, "comment_id")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		commentID = &id
	} else {
		http.Error(w, "Must provide post_id or comment_id", http.StatusBadRequest)
		return
	}

	likes, dislikes, err := sqlite.CountLikesAndDislikes(db, postID, commentID)
	if err != nil {
		utils.SendJSONError(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, map[string]int{
		"likes":    likes,
		"dislikes": dislikes,
	}, http.StatusOK)
}
