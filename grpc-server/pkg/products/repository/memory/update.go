package memory

import (
	"errors"

	"example.com/pkg/products/domain"
)

func Update(id int64, newProduct *domain.Product) error {
	for i, product := range products {
		if product.ID == id {
			newProduct.ID = id
			newProduct.CreatedAt = products[i].CreatedAt
			products[i] = newProduct
			return nil
		}
	}
	return errors.New("product not found")
}
