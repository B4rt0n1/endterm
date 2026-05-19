package repository

import (
	"product-service/internal/model"

	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

func (r *ProductRepository) Create(product *model.Product) error {
	return r.DB.Create(product).Error
}

func (r *ProductRepository) GetAll() ([]model.Product, error) {
	var products []model.Product

	err := r.DB.Find(&products).Error

	return products, err
}

func (r *ProductRepository) GetByID(id string) (*model.Product, error) {
	var product model.Product

	err := r.DB.First(&product, "id = ?", id).Error

	return &product, err
}

func (r *ProductRepository) Update(product *model.Product) error {
	return r.DB.Save(product).Error
}

func (r *ProductRepository) Delete(id string) error {
	return r.DB.Delete(&model.Product{}, "id = ?", id).Error
}
