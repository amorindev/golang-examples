package domain

import "time"

type Product struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Desc         string     `json:"desc"`
	Price        float64    `json:"price"`
	Stock        int32      `json:"stock"`
	CategoryName string     `json:"category_name"`
	CreatedAt    *time.Time `json:"create_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}
