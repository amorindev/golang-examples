package service

import (
	"example.com/pkg/products/domain"
	"example.com/pkg/products/repository/memory"
)

func Get(id int64) (*domain.Product, error) {
	return memory.Get(id)
}
