package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pbMetrics "github.com/hound672/proit-fest-demo/pkg/proit-fest-service2-demo/api/metrics/v1"

	pb "github.com/hound672/proit-fest-demo/pkg/api/notes/v1"
)

type server struct {
	pb.UnimplementedNoteAPIServer

	metricsClient pbMetrics.MetricsAPIClient
}

func (s *server) GetNote(ctx context.Context, req *pb.NoteRequest) (*pb.NoteResponse, error) {
	log.Printf("Received note request for id: %s", req.Id)

	s.metricsClient.Create(ctx, &pbMetrics.CreateMetricsRequest{
		Event: "CREATE_NOTE",
		Place: "GetNote",
	})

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

	metricsClient := createMetricsClient()

	s := grpc.NewServer()
	pb.RegisterNoteAPIServer(s, &server{metricsClient: metricsClient})

	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func createMetricsClient() pbMetrics.MetricsAPIClient {
	conn, err := grpc.NewClient("127.0.0.1:5002", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	c := pbMetrics.NewMetricsAPIClient(conn)
	return c
}
