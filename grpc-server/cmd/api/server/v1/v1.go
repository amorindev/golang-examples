package v1

import (
	v1 "example.com/pkg/products/api/handler/v1"
	"google.golang.org/grpc"
)

func New(server *grpc.Server) {
	// Database connections and dependency injection
	// should be initialized here.

	// Register product endpoints.
	v1.NewProductHandler(server)
}
