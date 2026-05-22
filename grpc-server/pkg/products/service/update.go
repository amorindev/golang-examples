package service

import (
	"time"

	"example.com/pkg/products/domain"
	"example.com/pkg/products/repository/memory"
)

func Update(id int64, newProduct *domain.Product) error {
	now := time.Now().UTC()
	newProduct.UpdatedAt = &now
	return memory.Update(id, newProduct)
}
