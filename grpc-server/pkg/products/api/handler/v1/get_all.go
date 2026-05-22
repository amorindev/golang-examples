package v1

import (
	"context"

	productsPBv1 "example.com/pkg/products/api/gen/v1"
	"example.com/pkg/products/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) GetAll(ctx context.Context, req *productsPBv1.GetAllReq) (*productsPBv1.GetAllResp, error) {
	products, err := service.GetAll(req.Category)
	if err != nil {
		return nil, err
	}

	productsPB := make([]*productsPBv1.Product, 0, len(products))
	for _, p := range products {
		productPB := &productsPBv1.Product{
			Id:           p.ID,
			Name:         p.Name,
			Desc:         p.Desc,
			Price:        p.Price,
			Stock:        p.Stock,
			CategoryName: p.CategoryName,
			CreatedAt:    timestamppb.New(*p.CreatedAt),
		}
		if p.UpdatedAt != nil {
			productPB.UpdatedAt = timestamppb.New(*p.UpdatedAt)
		}
		productsPB = append(productsPB, productPB)
	}

	resp := &productsPBv1.GetAllResp{
		Products: productsPB,
	}

	return resp, nil
}
