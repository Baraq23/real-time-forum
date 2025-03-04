package models

type Category struct {
<<<<<<< HEAD
	ID   int    `json:"id" gorm:"primaryKey"`
	Name string `json:"name" validate:"required" gorm:"unique;not null"`
}
=======
    ID       int    `json:"id"`
    Name     string `json:"name"`
}
>>>>>>> 887cfac (models to backend(fs))
