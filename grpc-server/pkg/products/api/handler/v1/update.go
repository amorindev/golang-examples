package v1

import (
	"context"

	productsPBv1 "example.com/pkg/products/api/gen/v1"
	"example.com/pkg/products/domain"
	"example.com/pkg/products/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) Update(ctx context.Context, req *productsPBv1.UpdateReq) (*productsPBv1.Product, error) {
	product := &domain.Product{
		Name:         req.Product.Name,
		Desc:         req.Product.Desc,
		Price:        req.Product.Price,
		Stock:        req.Product.Stock,
		CategoryName: req.Product.CategoryName,
	}

	err := service.Update(req.Id, product)
	if err != nil {
		return nil, err
	}

	// service.Update guarantees that UpdatedAt is set,
	// so we do not check for nil here.
	resp := &productsPBv1.Product{
		Id:           product.ID,
		Name:         product.Name,
		Desc:         product.Desc,
		Price:        product.Price,
		Stock:        product.Stock,
		CategoryName: product.CategoryName,
		CreatedAt:    timestamppb.New(*product.CreatedAt),
		UpdatedAt:    timestamppb.New(*product.UpdatedAt),
	}

	return resp, nil
}
