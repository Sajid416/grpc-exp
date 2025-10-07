package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/yourusername/grpc-demo/product-service/pb"
	"github.com/yourusername/grpc-demo/product-service/server"
)

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("product service: failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, &server.Server{})

	log.Println("Product Service running on :50052")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("product service: failed to serve: %v", err)
	}
}
