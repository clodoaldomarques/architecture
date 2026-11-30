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

// callPlan controla o comportamento de uma chamada fake: latency é o tempo
// até responder e err é o erro devolvido (nil significa sucesso).
type callPlan struct {
	latency time.Duration
	err     error
}

// wait simula a latência. Se o contexto for cancelado antes, a chamada é
// interrompida e devolve ctx.Err().
func (p callPlan) wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	timer := time.NewTimer(p.latency)
	defer timer.Stop()

	select {
	case <-timer.C:
		return p.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Fakes externos com latências e tipos de retorno diferentes.
func fetchUser(ctx context.Context, id int, plan callPlan) (User, error) {
	if err := plan.wait(ctx); err != nil {
		return User{}, err
	}
	return User{ID: id, Name: fmt.Sprintf("user-%d", id)}, nil
}

func fetchOrder(ctx context.Context, id int, plan callPlan) (Order, error) {
	if err := plan.wait(ctx); err != nil {
		return Order{}, err
	}
	return Order{ID: id, Total: 149.90}, nil
}

func fetchRate(ctx context.Context, from, to string, plan callPlan) (ExchangeRate, error) {
	if err := plan.wait(ctx); err != nil {
		return ExchangeRate{}, err
	}
	return ExchangeRate{From: from, To: to, Value: 5.42}, nil
}
