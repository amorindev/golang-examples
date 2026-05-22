package v1

import (
	"context"

	productsPBv1 "example.com/pkg/products/api/gen/v1"
	"example.com/pkg/products/service"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *Handler) Delete(ctx context.Context, req *productsPBv1.DeleteReq) (*emptypb.Empty, error) {

	err := service.Delete(req.Id)
	if err != nil {
		return nil, err
	}

	return nil, nil
}
