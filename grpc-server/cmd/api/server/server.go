package server

import (
	"log"
	"net"

	v1 "example.com/cmd/api/server/v1"
	v2 "example.com/cmd/api/server/v2"
	"google.golang.org/grpc"
)

// GrpcServer wraps the gRPC server configuration
// and runtime settings.
type GrpcServer struct {
	server *grpc.Server
	port   string
}

// NewGrpcServer creates a new gRPC server instance
// and registers the available API versions.
func NewGrpcServer(port string) *GrpcServer {
	grpcServer := grpc.NewServer()

	// Register API versions.
	//
	// Multiple API versions can coexist (e.g. v1 and v2)
	// to preserve backward compatibility while newer clients
	// migrate to the latest version.
	//
	// Once an old version is no longer supported,
	// simply remove its registration
	// (e.g. remove v1.New(grpcServer))
	// and keep only the active version.
	v1.New(grpcServer)
	v2.New(grpcServer)

	serv := &GrpcServer{
		server: grpcServer,
		port:   port,
	}

	return serv
}

// Start launches the gRPC server and begins
// listening for incoming connections.
func (serv *GrpcServer) Start() {
	lis, err := net.Listen("tcp", ":"+serv.port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("gRPC server running http://localhost:%s\n", serv.port)
	log.Fatal(serv.server.Serve(lis))
}
