package v1

import (
	productsPBv1 "example.com/pkg/products/api/gen/v1"
	"google.golang.org/grpc"
)

type Handler struct {
	productsPBv1.UnimplementedProductServiceServer
}

func NewProductHandler(grpc *grpc.Server) {
	h := &Handler{}

	// Register the ProductService implementation.
	productsPBv1.RegisterProductServiceServer(grpc, h)
}
