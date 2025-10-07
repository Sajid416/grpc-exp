package main

import (
	"context"
	"log"
	"time"

	orderpb "grpc-exp/order-service/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to order service: %v", err)
	}
	defer conn.Close()

	client := orderpb.NewOrderServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	resp, err := client.GetOrder(ctx, &orderpb.GetOrderRequest{
		OrderId: "O1001",
	})
	if err != nil {
		log.Fatalf("error calling GetOrder: %v", err)
	}

	log.Println("Aggregated Result:")
	log.Printf("OrderId: %s", resp.OrderId)
	log.Printf("UserId: %s", resp.UserId)
	log.Printf("ProductId: %s", resp.ProductId)
	log.Printf("Status: %s", resp.Status)
}
