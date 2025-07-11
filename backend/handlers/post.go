package handlers

import (
	"database/sql"
	"encoding/json"
<<<<<<< HEAD
<<<<<<< HEAD
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
<<<<<<< HEAD
=======
=======
	"fmt"
	"io"
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
<<<<<<< HEAD
>>>>>>> 6b85c40 (backend connection)
=======
	"time"
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)

=======
	"bytes"
	
>>>>>>> d673590 (fix:image upload limit)
	"forum/models"
	"forum/sqlite"
	"forum/utils"
)
const maxImageSize = 20 << 20 // 20 MB limit for images
// CreatePost creates a new post
func CreatePost(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB limit
	if err != nil {
		http.Error(w, "Could not parse form data", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	// Validate and sanitize post content
	if err := utils.ValidatePostContent(title, content); err != nil {
		utils.SendJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Sanitize title and content
	sanitizedTitle, err := utils.ValidateAndSanitizeString(title, 200, "title")
	if err != nil {
		utils.SendJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	sanitizedContent, err := utils.ValidateAndSanitizeString(content, 10000, "content")
	if err != nil {
		utils.SendJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get category names from the form
	var categoryNames []string

	// Try to get as JSON string first (from frontend)
	categoryNamesJSON := r.FormValue("category_names")
	log.Printf("DEBUG: categoryNamesJSON = '%s'", categoryNamesJSON)

	if categoryNamesJSON != "" {
		err := json.Unmarshal([]byte(categoryNamesJSON), &categoryNames)
		if err != nil {
			log.Printf("Error parsing category_names JSON: %v", err)
			// Fallback to form array
			categoryNames = r.Form["category_names[]"]
		}
	} else {
		// Fallback to form array
		categoryNames = r.Form["category_names[]"]
	}

	log.Printf("DEBUG: Final categoryNames = %v", categoryNames)

	// Validate user session
	userID, ok := RequireAuth(db, w, r)
<<<<<<< HEAD
	if !ok || userID == 0 {
=======
	// Use a temporary struct for decoding JSON
	var request struct {
		Title      string `json:"title"`
		Content    string `json:"content"`
		CategoryID *int   `json:"category_id,omitempty"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
=======
	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB limit
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	if err != nil {
		http.Error(w, "Could not parse form data", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	var categoryID *int
	if cidStr := r.FormValue("category_id"); cidStr != "" {
		cid, err := strconv.Atoi(cidStr)
		if err == nil {
			categoryID = &cid
		}
	}

	// Validate user session
<<<<<<< HEAD
	userID, err := utils.GetUserIDFromSession(db, r)
	if err != nil || userID == 0 {
>>>>>>> 6b85c40 (backend connection)
=======
	userID, ok := RequireAuth(db, w, r)
	if !ok || userID == 0 {
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
=======
	if !ok || userID == "" {
>>>>>>> 35cf88b (updating the correct data type in checks for user id)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	// Handle optional image upload
	var imageURL string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()

		// Read the entire file into a buffer for size validation and content type checking
		limitedReader := io.LimitReader(file, maxImageSize+1)
		var buf bytes.Buffer
		n, err := io.Copy(&buf, limitedReader)
		if err != nil {
			http.Error(w, "Failed to read image", http.StatusInternalServerError)
			return
		}
		if n > maxImageSize {
			http.Error(w, "Image exceeds 20MB limit", http.StatusBadRequest)
			return
		}

		// Validate image content type
		contentType := http.DetectContentType(buf.Bytes())
		if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/gif" && contentType != "image/webp" {
			http.Error(w, "Unsupported image format (use JPG, PNG, GIF, or WebP)", http.StatusBadRequest)
			return
		}

		// Create filename and path
		ext := filepath.Ext(header.Filename)
		filename := fmt.Sprintf("post_%s_%d%s", userID, time.Now().UnixNano(), ext)
		dstPath := filepath.Join("static/pictures", filename)

		// Ensure the directory exists
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			http.Error(w, "Unable to create upload directory", http.StatusInternalServerError)
			return
		}

		// Create destination file
		dst, err := os.Create(dstPath)
		if err != nil {
			http.Error(w, "Unable to save image", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		// Write the buffer content to the file (not the original file reader)
		if _, err := io.Copy(dst, &buf); err != nil {
			http.Error(w, "Failed to write image", http.StatusInternalServerError)
			return
		}

		imageURL = "/" + dstPath
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// Create post in database
	post, err := sqlite.CreatePost(db, &userID, categoryID, title, content, imageURL)
=======
	// Get category IDs by resolving category names
	categoryIDs, err := sqlite.GetOrCreateCategoryIDs(db, categoryNames)
	if err != nil {
		http.Error(w, "Failed to resolve categories", http.StatusInternalServerError)
		return
	}

	// Create the post with categories
<<<<<<< HEAD
	post, err := sqlite.CreatePost(db, userID, categoryIDs, title, content, imageURL)
>>>>>>> 85a9394 (adjust category ids in post creation and creating helper function to resolve category names to ids)
=======
	post, err := sqlite.CreatePost(db, userID, categoryIDs, sanitizedTitle, sanitizedContent, imageURL)
>>>>>>> c8b9449 (security: Implement comprehensive SQL injection prevention measures)
	if err != nil {
		log.Println("Error creating post:", err)
=======
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	// Create post in database
	post, err := sqlite.CreatePost(db, &userID, categoryID, title, content, imageURL)
	if err != nil {
<<<<<<< HEAD
		log.Println("Error creating post:", err) // Debugging
>>>>>>> 6b85c40 (backend connection)
=======
		log.Println("Error creating post:", err)
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
		utils.SendJSONError(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
=======
	// Send response
>>>>>>> 85a9394 (adjust category ids in post creation and creating helper function to resolve category names to ids)
	utils.SendJSONResponse(w, post, http.StatusCreated)
=======
	utils.SendJSONResponse(w, map[string]string{"message": "Post created successfully"}, http.StatusCreated)
>>>>>>> 6b85c40 (backend connection)
=======
	utils.SendJSONResponse(w, post, http.StatusCreated)
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
}

// GetPosts fetches posts (with optional filters)
func GetPosts(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract pagination parameters from the URL query
	page, limit := utils.GetPaginationParams(r)

	// Fetch posts with pagination
	posts, err := sqlite.GetPosts(db, page, limit)
	if err != nil {
		fmt.Println("THE ERROR IS HERE")
		utils.SendJSONError(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

	var fullPosts []models.Post

	for _, post := range posts {
		userInfo, err := sqlite.GetUserByID(db, post.UserID)
		if err != nil {
			utils.SendJSONError(w, "Failed to fetch post user information", http.StatusInternalServerError)
			return
		}
		post.ProfileAvatar = userInfo.AvatarURL
		fullPosts = append(fullPosts, post)
	}

	utils.SendJSONResponse(w, fullPosts, http.StatusOK)
}

// GetLikedPosts fetches posts liked by the current user
func GetLikedPosts(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user ID from session
	userID, err := utils.GetUserIDFromSession(db, r)
	if err != nil || userID == "" {
		utils.SendJSONError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract pagination parameters from the URL query
	page, limit := utils.GetPaginationParams(r)

	// Fetch posts liked by the user
	posts, err := sqlite.GetPostsLikedByUser(db, userID, page, limit)
	if err != nil {
		utils.SendJSONError(w, "Failed to fetch liked posts", http.StatusInternalServerError)
		return
	}

	var fullPosts []models.Post

	for _, post := range posts {
		userInfo, err := sqlite.GetUserByID(db, post.UserID)
		if err != nil {
			utils.SendJSONError(w, "Failed to fetch post user information", http.StatusInternalServerError)
			return
		}
		post.ProfileAvatar = userInfo.AvatarURL
		fullPosts = append(fullPosts, post)
	}

	utils.SendJSONResponse(w, fullPosts, http.StatusOK)
}

// UpdatePost updates an existing post
func UpdatePost(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var post models.Post
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "Invalid post data", http.StatusBadRequest)
		return
	}

	// Validate user session
	userID, err := utils.GetUserIDFromSession(db, r)
	if err != nil || userID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Ensure the post belongs to the user
	existingPostData, err := sqlite.GetPost(db, post.ID)
	if err != nil {
		utils.SendJSONError(w, "Failed to read post data", http.StatusInternalServerError)
		return
	}

	if existingPostData.UserID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = sqlite.UpdatePost(db, post.ID, post.Title, post.Content)
	if err != nil {
		utils.SendJSONError(w, "Failed to update post", http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, post, http.StatusOK)
}

func DeletePost(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		PostID int `json:"post_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request data", http.StatusBadRequest)
		return
	}

	// Validate user session
	userID, err := utils.GetUserIDFromSession(db, r)
	if err != nil || userID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Ensure the post belongs to the user
	existingPostData, err := sqlite.GetPost(db, request.PostID)
	if err != nil {
		utils.SendJSONError(w, "Failed to read post data", http.StatusInternalServerError)
		return
	}

	if existingPostData.UserID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = sqlite.DeletePost(db, request.PostID)
	if err != nil {
		utils.SendJSONError(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, map[string]string{"message": "Post deleted"}, http.StatusOK)
}

func GetPostComments(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		http.Error(w, "Missing post_id parameter", http.StatusBadRequest)
		return
	}
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post_id parameter", http.StatusBadRequest)
		return
	}
	comments, err := sqlite.GetPostComments(db, postID)
	if err != nil {
		utils.SendJSONError(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}

	// Comments already have user info populated from the SQL query
	// Just return them directly to preserve the Replies field
	fullComments := comments

	utils.SendJSONResponse(w, fullComments, http.StatusOK)
}
