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

func GetCategoryByID(id uint) (*models.Category, error) {
	return repositories.GetCategoryByID(id)
}

func UpdateCategory(id uint, namaCategory string) error {
	category, err := repositories.GetCategoryByID(id)
	if err != nil {
		return err
	}
	category.NamaCategory = namaCategory
	return repositories.UpdateCategory(category)
}

func DeleteCategory(id uint) error {
	return repositories.DeleteCategory(id)
}
