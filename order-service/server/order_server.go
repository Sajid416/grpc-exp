package server

import (
	"context"
	"log"

	pb "github.com/yourusername/grpc-demo/order-service/pb"
)

type Server struct {
	pb.UnimplementedOrderServiceServer
}

func (s *Server) GetLastOrder(ctx context.Context, req *pb.OrderRequest) (*pb.OrderResponse, error) {
	// Mock logic - in real world query DB
	log.Printf("Order Service: Received GetLastOrder for user_id=%s", req.UserId)
	// Example result
	return &pb.OrderResponse{
		OrderId:     "ORD123",
		ProductName: "Laptop",
	}, nil
}
