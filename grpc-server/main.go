package main

import "example.com/cmd/api/server"

func main() { 
	grpcSrv := server.NewGrpcServer("8000")
	grpcSrv.Start()
}
