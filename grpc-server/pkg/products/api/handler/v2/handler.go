package v2

import (
	productsPBv2 "example.com/pkg/products/api/gen/v2"
	"google.golang.org/grpc"
)

type Handler struct {
	productsPBv2.UnimplementedProductServiceServer
}

func NewProductHandler(grpc *grpc.Server) {
	h := &Handler{}

	productsPBv2.RegisterProductServiceServer(grpc, h)
}
