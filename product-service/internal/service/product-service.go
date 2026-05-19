package service

import (
	"product-service/internal/model"
	"product-service/internal/repository"

	"github.com/google/uuid"
)

type ProductService struct {
	Repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{Repo: repo}
}

func (s *ProductService) Create(product *model.Product) error {
	product.ID = uuid.New().String()

	return s.Repo.Create(product)
}

func (s *ProductService) GetAll() ([]model.Product, error) {
	return s.Repo.GetAll()
}

func (s *ProductService) GetByID(id string) (*model.Product, error) {
	return s.Repo.GetByID(id)
}

func (s *ProductService) Update(id string, updated *model.Product) error {
	product, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	product.Name = updated.Name
	product.Description = updated.Description
	product.Price = updated.Price
	product.Stock = updated.Stock
	product.Category = updated.Category

	return s.Repo.Update(product)
}

func (s *ProductService) Delete(id string) error {
	return s.Repo.Delete(id)
}
