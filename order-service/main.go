package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/yourusername/grpc-demo/order-service/pb"
	"github.com/yourusername/grpc-demo/order-service/server"
)

func main() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("order service: failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, &server.Server{})

	log.Println("Order Service running on :50053")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("order service: failed to serve: %v", err)
	}
}
