package handlers

import (
	"database/sql"
	"encoding/json"
<<<<<<< HEAD
<<<<<<< HEAD
=======
	"log"
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
	"net/http"

	"forum/models"
	"forum/sqlite"
	"forum/utils"
)

func CreateCategory(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var category models.Category
	err := json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		http.Error(w, "Invalid category data", http.StatusBadRequest)
		return
	}

	// Validate and sanitize category name
	sanitizedName, err := utils.ValidateAndSanitizeString(category.Name, 50, "category name")
	if err != nil {
		utils.SendJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = sqlite.CreateCategory(db, sanitizedName)
	if err != nil {
		utils.SendJSONError(w, "Failed to create category", http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, category, http.StatusCreated)
}

func GetCategories(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	categories, err := sqlite.GetCategories(db)
	if err != nil {
<<<<<<< HEAD
<<<<<<< HEAD
=======
		log.Printf("Error fetching categories: %v", err) // Log the error
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
		utils.SendJSONError(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
<<<<<<< HEAD
	utils.SendJSONResponse(w, categories, http.StatusOK)
}
=======
	if len(categories) == 0 {
		utils.SendJSONResponse(w, []models.Category{}, http.StatusOK) // Return an empty array if no categories
		return
	}

	utils.SendJSONResponse(w, categories, http.StatusOK)
}
>>>>>>> 6b85c40 (backend connection)
=======
	utils.SendJSONResponse(w, categories, http.StatusOK)
}
>>>>>>> ae144ab (chore: transact dummy data to the likes table on post_id raw for likes functionality development.)
