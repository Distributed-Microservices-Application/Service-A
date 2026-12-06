package server

import (
	"context"

	"example.com/service-a/gen/sum"
)

// Service implements the Calculator gRPC service.
type Service struct {
	sum.UnimplementedCalculatorServer
}

// Add returns the sum of the two numbers sent by the client.
func (s *Service) Add(_ context.Context, req *sum.AddRequest) (*sum.AddResponse, error) {
	return &sum.AddResponse{Result: req.GetA() + req.GetB()}, nil
}
