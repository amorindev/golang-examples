package v2

import (
	"context"

	productsPBv2 "example.com/pkg/products/api/gen/v2"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *Handler) Create(ctx context.Context, _ *emptypb.Empty) (*productsPBv2.ResponseMsg, error) {
	resp := &productsPBv2.ResponseMsg{Message: "v2 - create product"}
	return resp, nil
}
