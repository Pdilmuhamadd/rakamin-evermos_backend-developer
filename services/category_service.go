package services

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func TambahCategory(category *models.Category) error {
	return repositories.CreateCategory(category)
}

func GetSemuaCategory() ([]models.Category, error) {
	return repositories.GetAllCategories()
}
