package models

type Like struct {
<<<<<<< HEAD
	ID        int  `json:"id" gorm:"primaryKey"`
	UserID    int  `json:"user_id" validate:"required" gorm:"not null"`
	PostID    int  `json:"post_id,omitempty" gorm:"not null"`
	CommentID *int `json:"comment_id,omitempty"` // Allows NULL for post likes
	IsLike    bool `json:"is_like" validate:"required" gorm:"not null"`
}
=======
    ID       int    `json:"id" validate:"required"`
    UserID   int    `json:"user_id" validate:"required"`
    PostID   int    `json:"post_id" validate:"required"`
    CommentID int    `json:"comment_id" validate:"required"`
    IsLike   bool   `json:"is_like" validate:"required"`
}
>>>>>>> 900f37a (Add backend/models/like.go)
