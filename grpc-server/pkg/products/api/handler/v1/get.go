package v1

import (
	"context"

	productsPBv1 "example.com/pkg/products/api/gen/v1"
	"example.com/pkg/products/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) Get(ctx context.Context, req *productsPBv1.GetReq) (*productsPBv1.Product, error) {

	product, err := service.Get(req.Id)
	if err != nil {
		return nil, err
	}

	resp := &productsPBv1.Product{
		Id:           product.ID,
		Name:         product.Name,
		Desc:         product.Desc,
		Price:        product.Price,
		Stock:        product.Stock,
		CategoryName: product.CategoryName,
		CreatedAt:    timestamppb.New(*product.CreatedAt),
	}

	if product.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*product.UpdatedAt)
	}

	return resp, nil
}
