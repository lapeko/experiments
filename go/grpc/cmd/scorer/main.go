package main

import (
	"log"
	"net"
	"os"

	scorerv1 "grpc/gen/scorer/v1"
	"grpc/internal/scorer"

	"google.golang.org/grpc"
)

func main() {
	addr := os.Getenv("SCORER_ADDR")
	if addr == "" {
		addr = ":50051"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen on %s: %v", addr, err)
	}

	server := grpc.NewServer()
	scorerv1.RegisterScorerServer(server, scorer.NewServer())
	log.Printf("Scorer gRPC server listening on %s", addr)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("serve gRPC: %v", err)
	}
}
