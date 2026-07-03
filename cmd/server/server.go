package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/hound672/proit-fest-demo/pkg/api/notes/v1"
)

type server struct {
	pb.UnimplementedNoteAPIServer
}

func (s *server) GetNote(_ context.Context, req *pb.NoteRequest) (*pb.NoteResponse, error) {
	log.Printf("Received note request for id: %s", req.Id)

	return &pb.NoteResponse{
		Id:   req.Id,
		Text: "some_test",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":5001")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterNoteAPIServer(s, &server{})

	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
