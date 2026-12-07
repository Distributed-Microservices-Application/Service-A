package server

import (
	"context"

	"example.com/service-a/gen/sum"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Adder records an amount in Service-B.
type Adder interface {
	Add(ctx context.Context, amount int64) error
}

// Service implements the Calculator gRPC service.
type Service struct {
	sum.UnimplementedCalculatorServer
	adder Adder
}

// New returns a Service that forwards every computed sum to adder.
func New(adder Adder) *Service {
	return &Service{adder: adder}
}

// Add returns the sum of the two numbers and forwards it to Service-B.
func (s *Service) Add(ctx context.Context, req *sum.AddRequest) (*sum.AddResponse, error) {
	result := req.GetA() + req.GetB()

	if err := s.adder.Add(ctx, result); err != nil {
		return nil, status.Errorf(codes.Unavailable, "failed to store sum in service-b: %v", err)
	}

	return &sum.AddResponse{Result: result}, nil
}
