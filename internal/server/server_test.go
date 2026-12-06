package server

import (
	"context"
	"testing"

	"example.com/service-a/gen/sum"
)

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

	s := &Service{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := s.Add(context.Background(), &sum.AddRequest{A: tt.a, B: tt.b})
			if err != nil {
				t.Fatalf("Add() unexpected error: %v", err)
			}
			if got := resp.GetResult(); got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
