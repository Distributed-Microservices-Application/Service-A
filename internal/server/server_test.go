package server

import (
	"context"
	"errors"
	"testing"

	"example.com/service-a/gen/sum"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeAdder struct {
	amounts []int64
	err     error
}

func (f *fakeAdder) Add(_ context.Context, amount int64) error {
	if f.err != nil {
		return f.err
	}
	f.amounts = append(f.amounts, amount)
	return nil
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a, b int64
		want int64
	}{
		{name: "positive numbers", a: 5, b: 7, want: 12},
		{name: "negative numbers", a: -5, b: -7, want: -12},
		{name: "mixed signs", a: 10, b: -3, want: 7},
		{name: "zeroes", a: 0, b: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adder := &fakeAdder{}
			resp, err := New(adder).Add(context.Background(), &sum.AddRequest{A: tt.a, B: tt.b})
			if err != nil {
				t.Fatalf("Add() unexpected error: %v", err)
			}
			if got := resp.GetResult(); got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
			if len(adder.amounts) != 1 || adder.amounts[0] != tt.want {
				t.Errorf("forwarded amounts = %v, want [%d]", adder.amounts, tt.want)
			}
		})
	}
}

func TestAddReportsServiceBFailure(t *testing.T) {
	adder := &fakeAdder{err: errors.New("connection refused")}

	_, err := New(adder).Add(context.Background(), &sum.AddRequest{A: 1, B: 2})
	if err == nil {
		t.Fatal("Add() expected an error, got nil")
	}
	if got := status.Code(err); got != codes.Unavailable {
		t.Errorf("status code = %v, want %v", got, codes.Unavailable)
	}
}
