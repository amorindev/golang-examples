package service

import (
	"time"

	"example.com/pkg/products/domain"
	"example.com/pkg/products/repository/memory"
)

func Create(product *domain.Product) error {
	now := time.Now().UTC()
	product.CreatedAt = &now
	return memory.Create(product)
}
