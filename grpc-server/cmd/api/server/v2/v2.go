package v2

import (
	v2 "example.com/pkg/products/api/handler/v2"
	"google.golang.org/grpc"
)

func New(server *grpc.Server){
	// Register product endpoints v2.
	v2.NewProductHandler(server)
}