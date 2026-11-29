package main

import (
	"context"
	"fmt"
	"time"
)

type User struct {
	ID   int
	Name string
}

type Order struct {
	ID    int
	Total float64
}

type ExchangeRate struct {
	From  string
	To    string
	Value float64
}

// Fake external calls with different latencies and different return types.
func fetchUser(ctx context.Context, id int) (User, error) {
	select {
	case <-time.After(120 * time.Millisecond):
		return User{ID: id, Name: fmt.Sprintf("user-%d", id)}, nil
	case <-ctx.Done():
		return User{}, ctx.Err()
	}
}

func fetchOrder(ctx context.Context, id int) (Order, error) {
	select {
	case <-time.After(200 * time.Millisecond):
		return Order{ID: id, Total: 149.90}, nil
	case <-ctx.Done():
		return Order{}, ctx.Err()
	}
}

func fetchRate(ctx context.Context, from, to string) (ExchangeRate, error) {
	select {
	case <-time.After(80 * time.Millisecond):
		return ExchangeRate{From: from, To: to, Value: 5.42}, nil
	case <-ctx.Done():
		return ExchangeRate{}, ctx.Err()
	}
}
