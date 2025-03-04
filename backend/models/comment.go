package models

<<<<<<< HEAD
import "time"

type Comment struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	UserID    int       `json:"user_id" validate:"required" gorm:"not null"`
	PostID    int       `json:"post_id" validate:"required" gorm:"not null"`
	Content   string    `json:"content" validate:"required" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
=======
type Comment struct {
    ID       int    `json:"id"`
    Content  string `json:"content"`
    PostID   int    `json:"post_id"`
    UserID   int    `json:"user_id"`
}
>>>>>>> 887cfac (models to backend(fs))
