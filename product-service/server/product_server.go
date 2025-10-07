package server

import (
	"context"
	"log"

	pb "github.com/yourusername/grpc-demo/product-service/pb"
)

type Server struct {
	pb.UnimplementedProductServiceServer
}

func (s *Server) GetFavoriteProduct(ctx context.Context, req *pb.ProductRequest) (*pb.ProductResponse, error) {
	// Mock logic - in real world fetch from DB
	log.Printf("Product Service: Received GetFavoriteProduct for user_id=%s", req.UserId)
	// Example: return "Laptop" for every user. You can add mapping logic here.
	return &pb.ProductResponse{ProductName: "Laptop"}, nil
}
