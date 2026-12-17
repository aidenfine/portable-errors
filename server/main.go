package main

import (
	"context"
	"log"
	"net"
	"time"

	pb "github.com/aidenfine/portable-errors/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// test file to test sending error over gRPC
type server struct {
	pb.UnimplementedErrorServiceServer
}

func (s *server) SendError(ctx context.Context, req *pb.SendErrorRequest) (*pb.ErrorServiceSendErrorResponse, error) {
	log.Printf("got request from %s", req.GetError())

	return &pb.ErrorServiceSendErrorResponse{
		Error:     req.GetError(),
		Timestamp: time.Now().Format(time.RFC3339),
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Failed to listen %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterErrorServiceServer(s, &server{})
	reflection.Register(s)

	log.Println("gRPC server running.")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to start server %v", err)
	}
}
