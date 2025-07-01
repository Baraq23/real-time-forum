package sqlite

import (
	"database/sql"
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
=======
	"errors"
	"fmt"
	"strings"
>>>>>>> 3b14948 (fix;field for passwordHash in user, error in delete session in db during logout)
=======
	"errors"
	"strings"
>>>>>>> 6b85c40 (backend connection)
	"time"

	"forum/models"

	"github.com/google/uuid"
)

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetUserByUsername retrieves a user by username
func GetUserByUsername(db *sql.DB, username string) (models.User, error) {
	var user models.User
	err := db.QueryRow(`
<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
		SELECT id, username, email, password_hash, avatar_url, created_at, updated_at
		FROM users WHERE username = ?
	`, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
<<<<<<< HEAD
=======
		SELECT id, username, email, password_hash, created_at FROM users WHERE username = ?
	`, username).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD

=======
>>>>>>> 93b73ce (update toggle likes to use type filed to either decrement/increase or remove like/dislike)
// CreateUser inserts a new user into the database
func CreateUser(db *sql.DB, username, email, passwordHash, avatarURL string) error {
	userID := uuid.New().String()

	_, err := db.Exec(`
		INSERT INTO users (id, username, email, password_hash, avatar_url)
		VALUES (?, ?, ?, ?, ?)
	`, userID, username, email, passwordHash, avatarURL)

	return err
}

// CreatePost inserts a new post and its category associations
func CreatePost(db *sql.DB, userID string, categoryIDs []int, title, content, imageURL string) (models.Post, error) {
	var post models.Post

	// Insert into posts table
	query := `
		INSERT INTO posts (user_id, title, content, image_url)
		VALUES (?, ?, ?, ?)
		RETURNING id, user_id, title, content, image_url, created_at
	`
	err := db.QueryRow(query, userID, title, content, imageURL).Scan(
		&post.ID,
		&post.UserID,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.CreatedAt,
	)
<<<<<<< HEAD
	return post, err
=======
=======

>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
// CreateUser inserts a new user into the database
func CreateUser(db *sql.DB, username, email, passwordHash, avatarURL string) error {
	_, err := db.Exec(`
		INSERT INTO users (username, email, password_hash, avatar_url)
		VALUES (?, ?, ?, ?)
	`, username, email, passwordHash, avatarURL)
	return err
}


<<<<<<< HEAD
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		log.Println("⚠️ No rows were inserted.")
	}
	fmt.Println("\n", result)
	return nil
>>>>>>> 6b85c40 (backend connection)
=======
// CreatePost inserts a new post
func CreatePost(db *sql.DB, userID, categoryID *int, title, content, imageURL string) (models.Post, error) {
	var post models.Post
	query := `
		INSERT INTO posts (user_id, category_id, title, content, image_url)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, user_id, category_id, title, content, image_url, created_at
	`
	err := db.QueryRow(query, userID, categoryID, title, content, imageURL).Scan(
		&post.ID,
		&post.UserID,
		&post.CategoryID,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.CreatedAt,
	)
	return post, err
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
=======
	if err != nil {
		return post, err
	}

	// Insert into post_categories table
	for _, catID := range categoryIDs {
		_, err := db.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, post.ID, catID)
		if err != nil {
			return post, fmt.Errorf("failed to insert into post_categories: %w", err)
		}
	}

	post.CategoryIDs = categoryIDs
	return post, nil
>>>>>>> 3209f96 (update db insertion when creating post)
}

// GetPost retrieves a single post by ID with its category IDs
func GetPost(db *sql.DB, postID int) (models.Post, error) {
	var post models.Post

	// Fetch main post data
	err := db.QueryRow(`
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
        SELECT id, user_id, title, content, category_id, image_url, created_at, updated_at
=======
        SELECT id, user_id, title, content, image_url, created_at, updated_at
>>>>>>> e939ce6 (update: fetch post data inclusive of category ids)
        FROM posts WHERE id = ?
    `, postID).Scan(
		&post.ID,
		&post.UserID,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
<<<<<<< HEAD
	return post, err
<<<<<<< HEAD
=======
        SELECT id, user_id, title, content FROM posts WHERE id = ?
    `, postID).Scan(&post.ID, &post.UserID, &post.Title, &post.Content)
	if err != nil {
		return models.Post{}, err
	}
	return post, nil
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
=======
	if err != nil {
		return post, err
	}

	// Fetch category IDs from join table
	rows, err := db.Query(`SELECT category_id FROM post_categories WHERE post_id = ?`, postID)
	if err != nil {
		return post, err
	}
	defer rows.Close()

	for rows.Next() {
		var catID int
		if err := rows.Scan(&catID); err != nil {
			return post, err
		}
		post.CategoryIDs = append(post.CategoryIDs, catID)
	}

	// Get category names
	categoryNames, err := GetCategoryNamesByIDs(db, post.CategoryIDs)
	if err != nil {
		// Log error but don't fail the entire request
		fmt.Printf("Warning: Failed to get category names for post %d: %v\n", post.ID, err)
		categoryNames = []string{}
	}
	post.CategoryNames = categoryNames

	return post, nil
>>>>>>> e939ce6 (update: fetch post data inclusive of category ids)
}

func GetPosts(db *sql.DB, page, limit int) ([]models.Post, error) {
	offset := (page - 1) * limit

	// Query basic post data
	rows, err := db.Query(`
<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> 27c0ab7 (add:username to post struct)
		SELECT 
			posts.id, 
			posts.user_id, 
			users.username, 
			posts.title, 
			posts.content, 
<<<<<<< HEAD
			posts.category_id, 
<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> f2dd843 (update: fetch posts data inclusive of category ids)
			posts.image_url,
=======
>>>>>>> 27c0ab7 (add:username to post struct)
=======
			posts.image_url,
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
			posts.created_at, 
			posts.updated_at
		FROM posts
		JOIN users ON posts.user_id = users.id
		ORDER BY posts.created_at DESC
<<<<<<< HEAD
=======
		SELECT id, user_id, title, content, created_at FROM posts
		ORDER BY created_at DESC
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> 27c0ab7 (add:username to post struct)
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	postMap := make(map[int]*models.Post)
	var postIDs []any

	for rows.Next() {
		var post models.Post
<<<<<<< HEAD
<<<<<<< HEAD
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.Title,
			&post.Content,
			&post.ImageURL,
=======
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.Title,
			&post.Content,
			&post.CategoryID,
<<<<<<< HEAD
>>>>>>> 27c0ab7 (add:username to post struct)
=======
			&post.ImageURL,
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
<<<<<<< HEAD
<<<<<<< HEAD
=======
		if err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt); err != nil {
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> 27c0ab7 (add:username to post struct)
=======
			fmt.Println(err)
>>>>>>> c27eb8c (fix: wip: introduce backend query to get profile avatar and add it to posts to be recieved in the backend.)
			return nil, err
		}
		post.CategoryIDs = []int{}
		postMap[post.ID] = &post
<<<<<<< HEAD
		posts = append(posts, post)
	}
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
	if err := rows.Err(); err != nil {
		return nil, err
	}
=======
>>>>>>> 6b85c40 (backend connection)
=======
	if err := rows.Err(); err != nil {
		return nil, err
	}
>>>>>>> 27c0ab7 (add:username to post struct)
=======

	// Collect category IDs for all posts
	postIDs := []any{}
	for _, post := range posts {
=======
>>>>>>> e65ea49 (get category ids with posts, change deprecated interface to any data type)
		postIDs = append(postIDs, post.ID)
	}

	if len(postIDs) == 0 {
		return []models.Post{}, nil
	}

	// Build query for categories
	placeholders := make([]string, len(postIDs))
	for i := range placeholders {
		placeholders[i] = "?"
	}

	query := fmt.Sprintf(`
		SELECT post_id, category_id
		FROM post_categories
		WHERE post_id IN (%s)
	`, strings.Join(placeholders, ","))

	catRows, err := db.Query(query, postIDs...)
	if err != nil {
		return nil, err
	}
	defer catRows.Close()

	for catRows.Next() {
		var postID, categoryID int
		if err := catRows.Scan(&postID, &categoryID); err != nil {
			return nil, err
		}
		if post, ok := postMap[postID]; ok {
			post.CategoryIDs = append(post.CategoryIDs, categoryID)
		}
	}
>>>>>>> f2dd843 (update: fetch posts data inclusive of category ids)

	// Build final slice from postMap in the original order and fetch category names
	posts := make([]models.Post, 0, len(postMap))

	// Iterate through postIDs to maintain the original order from the SQL query
	for _, postIDInterface := range postIDs {
		postID := postIDInterface.(int)
		if post, ok := postMap[postID]; ok {
			// Get category names for this post
			categoryNames, err := GetCategoryNamesByIDs(db, post.CategoryIDs)
			if err != nil {
				// Log error but don't fail the entire request
				fmt.Printf("Warning: Failed to get category names for post %d: %v\n", post.ID, err)
				categoryNames = []string{}
			}
			post.CategoryNames = categoryNames
			posts = append(posts, *post)
		}
	}

	return posts, nil
}

// DeletePost removes a post by ID
func DeletePost(db *sql.DB, postID int) error {
	_, err := db.Exec(`DELETE FROM posts WHERE id = ?`, postID)
	return err
}

// GetOrCreateCategoryIDs resolves category names to IDs, creating new ones if needed.
func GetOrCreateCategoryIDs(db *sql.DB, names []string) ([]int, error) {
	var ids []int

	for _, name := range names {
		var id int
		err := db.QueryRow(`SELECT id FROM categories WHERE name = ?`, name).Scan(&id)
		if err != nil {
			if err == sql.ErrNoRows {
				// Create new category
				err = db.QueryRow(`INSERT INTO categories (name) VALUES (?) RETURNING id`, name).Scan(&id)
				if err != nil {
					return nil, fmt.Errorf("could not create category %q: %w", name, err)
				}
			} else {
				return nil, fmt.Errorf("failed to fetch category %q: %w", name, err)
			}
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ToggleLike toggles a like for a post or comment
func ToggleLike(db *sql.DB, userID string, postID *int, commentID *int, reactionType string) error {
	if reactionType != "like" && reactionType != "dislike" {
		return errors.New("invalid reaction type")
	}
	if (postID == nil && commentID == nil) || (postID != nil && commentID != nil) {
		return errors.New("must provide either postID or commentID, but not both")
	}

	var existingType string
	var query string
	var args []any

	if postID != nil {
		query = `SELECT type FROM likes WHERE user_id = ? AND post_id = ?`
		args = []any{userID, *postID}
	} else {
		query = `SELECT type FROM likes WHERE user_id = ? AND comment_id = ?`
		args = []any{userID, *commentID}
	}

	err := db.QueryRow(query, args...).Scan(&existingType)

	switch {
	case err == sql.ErrNoRows:
		// No existing reaction — insert
		if postID != nil {
			_, err = db.Exec(`INSERT INTO likes (user_id, post_id, type) VALUES (?, ?, ?)`, userID, *postID, reactionType)
		} else {
			_, err = db.Exec(`INSERT INTO likes (user_id, comment_id, type) VALUES (?, ?, ?)`, userID, *commentID, reactionType)
		}
	case err == nil && existingType == reactionType:
		// Same reaction exists — toggle off (delete)
		if postID != nil {
			_, err = db.Exec(`DELETE FROM likes WHERE user_id = ? AND post_id = ?`, userID, *postID)
		} else {
			_, err = db.Exec(`DELETE FROM likes WHERE user_id = ? AND comment_id = ?`, userID, *commentID)
		}
	case err == nil:
		// Different reaction — update
		if postID != nil {
			_, err = db.Exec(`UPDATE likes SET type = ? WHERE user_id = ? AND post_id = ?`, reactionType, userID, *postID)
		} else {
			_, err = db.Exec(`UPDATE likes SET type = ? WHERE user_id = ? AND comment_id = ?`, reactionType, userID, *commentID)
		}
	default:
		return err
	}

	return err
}

func CountLikesAndDislikes(db *sql.DB, postID *int, commentID *int) (likes int, dislikes int, err error) {
	if (postID == nil && commentID == nil) || (postID != nil && commentID != nil) {
		return 0, 0, errors.New("must provide either postID or commentID, but not both")
	}

	var rows *sql.Rows
	if postID != nil {
		rows, err = db.Query(`SELECT type, COUNT(*) FROM likes WHERE post_id = ? GROUP BY type`, *postID)
	} else {
		rows, err = db.Query(`SELECT type, COUNT(*) FROM likes WHERE comment_id = ? GROUP BY type`, *commentID)
	}
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var typ string
		var count int
		if err = rows.Scan(&typ, &count); err != nil {
			return
		}
		if typ == "like" {
			likes = count
		} else if typ == "dislike" {
			dislikes = count
		}
	}
	return
}

// GetPostsLikedByUser retrieves posts that a specific user has liked
func GetPostsLikedByUser(db *sql.DB, userID string, page, limit int) ([]models.Post, error) {
	offset := (page - 1) * limit

	// Query posts that the user has liked
	rows, err := db.Query(`
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			posts.title,
			posts.content,
			posts.image_url,
			posts.created_at,
			posts.updated_at
		FROM posts
		JOIN users ON posts.user_id = users.id
		JOIN likes ON posts.id = likes.post_id
		WHERE likes.user_id = ? AND likes.type = 'like'
		ORDER BY likes.created_at DESC
		LIMIT ? OFFSET ?
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	postMap := make(map[int]*models.Post)
	var postIDs []any

	for rows.Next() {
		var post models.Post
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		post.CategoryIDs = []int{}
		postMap[post.ID] = &post
		postIDs = append(postIDs, post.ID)
	}

	if len(postIDs) == 0 {
		return []models.Post{}, nil
	}

	// Build query for categories
	placeholders := make([]string, len(postIDs))
	for i := range placeholders {
		placeholders[i] = "?"
	}

	query := fmt.Sprintf(`
		SELECT post_id, category_id
		FROM post_categories
		WHERE post_id IN (%s)
	`, strings.Join(placeholders, ","))

	categoryRows, err := db.Query(query, postIDs...)
	if err != nil {
		return nil, err
	}
	defer categoryRows.Close()

	// Map categories to posts
	for categoryRows.Next() {
		var postID, categoryID int
		if err := categoryRows.Scan(&postID, &categoryID); err != nil {
			return nil, err
		}
		if post, exists := postMap[postID]; exists {
			post.CategoryIDs = append(post.CategoryIDs, categoryID)
		}
	}

	// Get category names for all posts
	for _, post := range postMap {
		if len(post.CategoryIDs) > 0 {
			categoryNames, err := GetCategoryNamesByIDs(db, post.CategoryIDs)
			if err != nil {
				// Log error but don't fail the entire request
				fmt.Printf("Warning: Failed to get category names for post %d: %v\n", post.ID, err)
				categoryNames = []string{}
			}
			post.CategoryNames = categoryNames
		}
	}

	// Convert map to slice, maintaining order
	var posts []models.Post
	for _, postID := range postIDs {
		if post, exists := postMap[postID.(int)]; exists {
			posts = append(posts, *post)
		}
	}

	return posts, nil
}

// CleanupSessions removes expired sessions
func CleanupSessions(db *sql.DB, expiryHours int) error {
	cutoffTime := time.Now().Add(-time.Duration(expiryHours) * time.Hour)
	_, err := db.Exec(`
	DELETE FROM sessions WHERE datetime(created_at) <= datetime(?)
`, cutoffTime.Format("2006-01-02 15:04:05"))
	return err
}

// GetUserIDFromSession retrieves a user ID from a session ID
func GetUserIDFromSession(db *sql.DB, sessionID string) (string, error) {
	var userID string
	err := db.QueryRow(`
		SELECT user_id FROM sessions WHERE id = ?
	`, sessionID).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil // No user found
		}
		return "", err
	}
	return userID, nil
}

// IsUniqueConstraintError checks if an error is due to a unique constraint violation in SQLite
func IsUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// CreateComment inserts a new comment
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
func CreateComment(db *sql.DB, userID, postID int, content string) (models.Comment, error) {
=======
func CreateComment(db *sql.DB, userID string, postID int, content string) (models.Comment, error) {
>>>>>>> 32f47ad (updating userid to string data type)
=======
func CreateComment(db *sql.DB, userID string, postID *int, parentCommentID *int, content string) (models.Comment, error) {
>>>>>>> f2fa4b8 (updating querrise and handlers to accommodate replies)
=======
func CreateComment(db *sql.DB, userID string, postID int, content string) (models.Comment, error) {
>>>>>>> 5bb93fe (create post comment)
	var comment models.Comment

	query := `
		INSERT INTO comments (user_id, post_id, content)
		VALUES (?, ?, ?)
		RETURNING id, user_id, post_id, content, created_at, updated_at
	`

	err := db.QueryRow(query, userID, postID, content).Scan(
		&comment.ID,
		&comment.UserID,
		&comment.PostID,
		&comment.Content,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)
	if err != nil {
		return comment, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, err
=======
func CreateComment(db *sql.DB, userID, postID int, content string) error {
	_, err := db.Exec(`
		INSERT INTO comments (user_id, post_id, content)
		VALUES (?, ?, ?)
	`, userID, postID, content)
	return err
>>>>>>> 6b85c40 (backend connection)
=======
func CreateComment(db *sql.DB, userID, postID int, content string) (models.Comment, error) {
	var comment models.Comment
	query := `
		INSERT INTO comments (user_id, post_id, content)
		VALUES (?, ?, ?)
		RETURNING id, user_id, post_id, content, created_at
	`
	err := db.QueryRow(query, userID, postID, content).Scan(
		&comment.ID,
		&comment.UserID,
		&comment.PostID,
		&comment.Content,
		&comment.CreatedAt,
	)
	return comment, err
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
}

func CreateReplyComment(db *sql.DB, userID string, parentCommentID int, content string) (models.ReplyComment, error) {
	var reply models.ReplyComment

	query := `
		INSERT INTO replycomments (user_id, parent_comment_id, content)
		VALUES (?, ?, ?)
		RETURNING id, user_id, parent_comment_id, content, created_at, updated_at
	`

	err := db.QueryRow(query, userID, parentCommentID, content).Scan(
		&reply.ID,
		&reply.UserID,
		&reply.ParentCommentID,
		&reply.Content,
		&reply.CreatedAt,
		&reply.UpdatedAt,
	)

	return reply, err
}

// GetPostComments retrieves comments for a specific post
func GetPostComments(db *sql.DB, postID int) ([]models.Comment, error) {
	// Step 1: Fetch top-level comments
	commentRows, err := db.Query(`
		SELECT
			c.id, c.user_id, c.post_id, c.content,
			c.created_at, c.updated_at, u.username, u.avatar_url
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer commentRows.Close()

	commentsMap := make(map[int]int) // Map comment ID to index in slice
	var comments []models.Comment

	for commentRows.Next() {
		var c models.Comment
		err := commentRows.Scan(
			&c.ID,
			&c.UserID,
			&c.PostID,
			&c.Content,
			&c.CreatedAt,
			&c.UpdatedAt,
			&c.UserName,
			&c.ProfileAvatar,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
		commentsMap[c.ID] = len(comments) - 1 // store index instead of pointer
	}

	// Step 2: Fetch replies
	replyRows, err := db.Query(`
		SELECT
			r.id, r.user_id, r.parent_comment_id, r.content,
			r.created_at, r.updated_at, u.username, u.avatar_url
		FROM replycomments r
		JOIN users u ON u.id = r.user_id
		WHERE r.parent_comment_id IN (
			SELECT id FROM comments WHERE post_id = ?
		)
		ORDER BY r.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer replyRows.Close()

	for replyRows.Next() {
		var r models.ReplyComment
		err := replyRows.Scan(
			&r.ID,
			&r.UserID,
			&r.ParentCommentID,
			&r.Content,
			&r.CreatedAt,
			&r.UpdatedAt,
			&r.UserName,
			&r.ProfileAvatar,
		)
		if err != nil {
			return nil, err
		}

		if parentIndex, ok := commentsMap[r.ParentCommentID]; ok {
			comments[parentIndex].Replies = append(comments[parentIndex].Replies, r)
		}
	}

	return comments, nil
}

// CreateCategory inserts a new category
func CreateCategory(db *sql.DB, name string) error {
	_, err := db.Exec(`
		INSERT INTO categories (name)
		VALUES (?)
	`, name)
	return err
}

// GetCategories retrieves all categories
<<<<<<< HEAD
<<<<<<< HEAD
=======
// GetCategories retrieves all categories
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
func GetCategories(db *sql.DB) ([]models.Category, error) {
	rows, err := db.Query(`SELECT id, name FROM categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
// trending

func FetchTrendingPosts(db *sql.DB) ([]models.Post, error) {
	var posts []models.Post

	query := `
		SELECT p.id, p.title, p.content, COUNT(l.id) AS like_count, COUNT(c.id) AS comment_count
		FROM posts p
		LEFT JOIN likes l ON p.id = l.post_id
		LEFT JOIN comments c ON p.id = c.post_id
		WHERE p.created_at >= datetime('now', '-7 days')
		GROUP BY p.id
		ORDER BY (COUNT(l.id) + COUNT(c.id)) DESC
		LIMIT 10;
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, 0, 0); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

// Define the Trend struct to match your database structure
type Trend struct {
	Tag   string `json:"tag"`
	Posts int    `json:"posts"`
}
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)

// GetCategoryNamesByIDs retrieves category names for given category IDs
func GetCategoryNamesByIDs(db *sql.DB, categoryIDs []int) ([]string, error) {
	if len(categoryIDs) == 0 {
		return []string{}, nil
	}

	// Build query with placeholders
	placeholders := make([]string, len(categoryIDs))
	args := make([]interface{}, len(categoryIDs))
	for i, id := range categoryIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`SELECT name FROM categories WHERE id IN (%s) ORDER BY name`, strings.Join(placeholders, ","))

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}

// UpdatePost updates an existing post's title and content
func UpdatePost(db *sql.DB, postID int, title, content string) error {
	_, err := db.Exec(`
		UPDATE posts 
		SET title = ?, content = ?
		WHERE id = ?
	`, title, content, postID)
	return err
}

// DeleteComment removes a comment from the database by its ID
func DeleteComment(db *sql.DB, commentID int) error {
	_, err := db.Exec(`
		DELETE FROM comments WHERE id = ?
	`, commentID)
	return err
}

// GetUserByEmail retrieves a user by email
func GetUserByEmail(db *sql.DB, email string) (models.User, error) {
	var user models.User
	err := db.QueryRow(`
<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
		SELECT id, username, email, password_hash, avatar_url, created_at, updated_at
		FROM users
		WHERE email = ?
	`, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
<<<<<<< HEAD
=======
		SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?
	`, email).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

// CreateSession creates a new session for a user and returns the session ID
func CreateSession(db *sql.DB, userID string) (string, error) {
	sessionID := uuid.New().String()
	_, err := db.Exec(`
		INSERT INTO sessions (id, user_id, created_at) VALUES (?, ?, ?)
	`, sessionID, userID, time.Now())
	if err != nil {
		return "", err
	}
	return sessionID, nil
}

// DeleteSession removes a session from the database
func DeleteSession(db *sql.DB, sessionID string) error {
	_, err := db.Exec(`
		DELETE FROM sessions WHERE id = ?
	`, sessionID)
	return err
<<<<<<< HEAD
=======
	"errors"
	"time"
)

// User-related queries
func CreateUser(username, email, passwordHash string) (int64, error) {
	result, err := DB.Exec(`
		INSERT INTO users (username, email, password_hash)
		VALUES (?, ?, ?)
	`, username, email, passwordHash)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUserByUsername(username string) (*sql.Row, error) {
	return DB.QueryRow(`
		SELECT id, username, email, password_hash, created_at
		FROM users
		WHERE username = ?
	`, username), nil
}

// Category-related queries
func CreateCategory(name, description string) (int64, error) {
	result, err := DB.Exec(`
		INSERT INTO categories (name, description)
		VALUES (?, ?)
	`, name, description)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetCategories() (*sql.Rows, error) {
	return DB.Query(`
		SELECT id, name, description, created_at
		FROM categories
		ORDER BY name
	`)
}

// Post-related queries
func CreatePost(title, content string, userID, categoryID int64) (int64, error) {
	result, err := DB.Exec(`
		INSERT INTO posts (title, content, user_id, category_id)
		VALUES (?, ?, ?, ?)
	`, title, content, userID, categoryID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetPost(postID int64) (*sql.Row, error) {
	return DB.QueryRow(`
		SELECT p.id, p.title, p.content, p.created_at, p.updated_at,
			   u.username, c.name as category_name
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN categories c ON p.category_id = c.id
		WHERE p.id = ?
	`, postID), nil
}

func GetPosts(page, pageSize int) (*sql.Rows, error) {
	offset := (page - 1) * pageSize
	return DB.Query(`
		SELECT p.id, p.title, p.content, p.created_at,
			   u.username, c.name as category_name,
			   (SELECT COUNT(*) FROM comments WHERE post_id = p.id) as comment_count,
			   (SELECT COUNT(*) FROM likes WHERE post_id = p.id AND is_like = true) as like_count
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN categories c ON p.category_id = c.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`, pageSize, offset)
}

// Comment-related queries
func CreateComment(content string, userID, postID int64, parentID *int64) (int64, error) {
	result, err := DB.Exec(`
		INSERT INTO comments (content, user_id, post_id, parent_id)
		VALUES (?, ?, ?, ?)
	`, content, userID, postID, parentID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetPostComments(postID int64) (*sql.Rows, error) {
	return DB.Query(`
		SELECT c.id, c.content, c.created_at, c.parent_id,
			   u.username,
			   (SELECT COUNT(*) FROM likes WHERE comment_id = c.id AND is_like = true) as like_count
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at
	`, postID)
}

// Like-related queries
func ToggleLike(userID, postID, commentID int64, isLike bool) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Check if a like/dislike already exists
	var existingID int64
	var existingIsLike bool
	err = tx.QueryRow(`
		SELECT id, is_like FROM likes
		WHERE user_id = ? AND post_id = ? AND comment_id = ?
	`, userID, postID, commentID).Scan(&existingID, &existingIsLike)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Create new like/dislike
			_, err = tx.Exec(`
				INSERT INTO likes (user_id, post_id, comment_id, is_like)
				VALUES (?, ?, ?, ?)
			`, userID, postID, commentID, isLike)
		}
		return err
	}

	// Update existing like/dislike
	if existingIsLike != isLike {
		_, err = tx.Exec(`
			UPDATE likes
			SET is_like = ?, updated_at = ?
			WHERE id = ?
		`, isLike, time.Now(), existingID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
>>>>>>> c089525 (feat(sqlite): Implement database queries for users, posts, comments, and likes)
}

// DeleteAllUserSessions removes all sessions for a specific user
// This enforces single session policy - only the most recent login persists
func DeleteAllUserSessions(db *sql.DB, userID string) error {
	_, err := db.Exec(`
		DELETE FROM sessions WHERE user_id = ?
	`, userID)
	return err
}

func GetUserByID(db *sql.DB, userID string) (*models.User, error) {
	var user models.User

	query := `
		SELECT id, username, email, password_hash, avatar_url, created_at, updated_at
		FROM users
		WHERE id = ?
	`
	err := db.QueryRow(query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
=======
}

func GetUserByID(db *sql.DB, userID int) (*models.User, error) {
	var user models.User

	query := `
		SELECT id, username, email, password_hash, avatar_url, created_at, updated_at
		FROM users
		WHERE id = ?
	`
	err := db.QueryRow(query, userID).Scan(
<<<<<<< HEAD
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
>>>>>>> 6b85c40 (backend connection)
=======
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
