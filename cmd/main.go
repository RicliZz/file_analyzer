package main

import (
	"log"
	"net"

	pb "github.com/RicliZz/file_analyzer/internal/gen"
	"github.com/RicliZz/file_analyzer/internal/server"
	_ "github.com/RicliZz/file_analyzer/internal/rules"
	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterValidatorServiceServer(s, &server.Server{})

	log.Println("file_analyzer gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
