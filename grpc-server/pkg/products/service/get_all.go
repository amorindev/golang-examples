package service

import (
	"example.com/pkg/products/domain"
	"example.com/pkg/products/repository/memory"
)

func GetAll(category *string) ([]*domain.Product, error) {
	return memory.GetAll(category)
}
