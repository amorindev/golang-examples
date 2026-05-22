package service

import "example.com/pkg/products/repository/memory"

func Delete(id int64) error {
	return memory.Delete(id)
}